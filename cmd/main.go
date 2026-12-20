/*
Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package main

import (
	"crypto/tls"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	// Import all Kubernetes client auth plugins (e.g. Azure, GCP, OIDC, etc.)
	// to ensure that exec-entrypoint and run can make use of them.
	_ "k8s.io/client-go/plugin/pkg/client/auth"

	"k8s.io/apimachinery/pkg/runtime"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/healthz"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"
	"sigs.k8s.io/controller-runtime/pkg/metrics/filters"
	metricsserver "sigs.k8s.io/controller-runtime/pkg/metrics/server"
	"sigs.k8s.io/controller-runtime/pkg/webhook"

	finopsv1alpha1 "github.com/defilantech/infercost/api/v1alpha1"
	internalapi "github.com/defilantech/infercost/internal/api"
	"github.com/defilantech/infercost/internal/calculator"
	"github.com/defilantech/infercost/internal/controller"
	_ "github.com/defilantech/infercost/internal/metrics" // Register custom Prometheus metrics
	"github.com/defilantech/infercost/internal/scraper"
	"github.com/defilantech/infercost/internal/utilization"
	// +kubebuilder:scaffold:imports
)

var (
	scheme   = runtime.NewScheme()
	setupLog = ctrl.Log.WithName("setup")
)

func init() {
	utilruntime.Must(clientgoscheme.AddToScheme(scheme))

	utilruntime.Must(finopsv1alpha1.AddToScheme(scheme))
	// +kubebuilder:scaffold:scheme
}

// nolint:gocyclo
func main() {
	var metricsAddr string
	var metricsCertPath, metricsCertName, metricsCertKey string
	var webhookCertPath, webhookCertName, webhookCertKey string
	var enableLeaderElection bool
	var probeAddr string
	var secureMetrics bool
	var enableHTTP2 bool
	var dcgmEndpoint string
	var metalEndpoint string
	var nodePowerEndpoint string
	var nodePowerMetricName string
	var apiAddr string
	var pricingFile string
	var dataDir string
	var sampleRetention time.Duration
	var tlsOpts []func(*tls.Config)
	flag.StringVar(&apiAddr, "api-bind-address", "",
		"Address for the InferCost REST API (e.g. :8092). If empty, API server is disabled.")
	flag.StringVar(&dataDir, "data-dir", "",
		"Directory for the persistent power-sample store (bbolt). If empty, power samples are kept in memory only (48h). "+
			"When set, samples are persisted so history survives restarts and monthly reports are exact.")
	flag.DurationVar(&sampleRetention, "sample-retention", 0,
		"How long to retain power samples. When --data-dir is set, defaults to 45 days; "+
			"otherwise it is capped at the 48h in-memory window.")
	flag.StringVar(&dcgmEndpoint, "dcgm-endpoint", "",
		"DCGM exporter metrics endpoint URL (e.g. http://nvidia-dcgm-exporter.gpu-operator-resources.svc:9400/metrics). "+
			"If empty, falls back to TDP-based power estimation from CostProfile spec.")
	flag.StringVar(&metalEndpoint, "metal-endpoint", "",
		"LLMKube Metal Agent /metrics endpoint URL for Apple Silicon power data "+
			"(e.g. http://my-mac.local:9090/metrics). Required for real-time $/MTok on M-series Macs; "+
			"NVIDIA hosts continue to use --dcgm-endpoint. If both are set, CostProfiles "+
			"with Apple gpuModel use Metal and others use DCGM.")
	flag.StringVar(&nodePowerEndpoint, "node-power-endpoint", "",
		"default node-level power exporter endpoint (empty disables)")
	flag.StringVar(&nodePowerMetricName, "node-power-metric-name", "",
		"node power metric name (defaults to scraper.DefaultNodePowerMetric)")
	flag.StringVar(&pricingFile, "pricing-file", "",
		"Path to a cloud-pricing.yaml override (same schema as config/pricing/cloud-pricing.yaml). "+
			"If empty, the embedded default pricing catalog is used. Typical Helm value: mount a "+
			"ConfigMap at /etc/infercost/pricing.yaml and set this flag.")
	flag.StringVar(&metricsAddr, "metrics-bind-address", "0", "The address the metrics endpoint binds to. "+
		"Use :8443 for HTTPS or :8080 for HTTP, or leave as 0 to disable the metrics service.")
	flag.StringVar(&probeAddr, "health-probe-bind-address", ":8081", "The address the probe endpoint binds to.")
	flag.BoolVar(&enableLeaderElection, "leader-elect", false,
		"Enable leader election for controller manager. "+
			"Enabling this will ensure there is only one active controller manager.")
	flag.BoolVar(&secureMetrics, "metrics-secure", true,
		"If set, the metrics endpoint is served securely via HTTPS. Use --metrics-secure=false to use HTTP instead.")
	flag.StringVar(&webhookCertPath, "webhook-cert-path", "", "The directory that contains the webhook certificate.")
	flag.StringVar(&webhookCertName, "webhook-cert-name", "tls.crt", "The name of the webhook certificate file.")
	flag.StringVar(&webhookCertKey, "webhook-cert-key", "tls.key", "The name of the webhook key file.")
	flag.StringVar(&metricsCertPath, "metrics-cert-path", "",
		"The directory that contains the metrics server certificate.")
	flag.StringVar(&metricsCertName, "metrics-cert-name", "tls.crt", "The name of the metrics server certificate file.")
	flag.StringVar(&metricsCertKey, "metrics-cert-key", "tls.key", "The name of the metrics server key file.")
	flag.BoolVar(&enableHTTP2, "enable-http2", false,
		"If set, HTTP/2 will be enabled for the metrics and webhook servers")
	opts := zap.Options{
		Development: true,
	}
	opts.BindFlags(flag.CommandLine)
	flag.Parse()

	ctrl.SetLogger(zap.New(zap.UseFlagOptions(&opts)))

	// Install the cloud-pricing override before any controller starts, so the
	// first reconcile already sees user-supplied numbers instead of the embedded
	// defaults. A bad file fails loud — we don't want to silently fall back to
	// list pricing when an operator has explicitly configured custom rates.
	if pricingFile != "" {
		catalog, err := calculator.LoadCloudPricingFile(pricingFile)
		if err != nil {
			setupLog.Error(err, "Failed to load pricing file", "path", pricingFile)
			os.Exit(1)
		}
		calculator.SetOverrideCloudPricing(&catalog)
		setupLog.Info("loaded pricing override",
			"path", pricingFile,
			"lastVerified", catalog.LastVerified,
			"providers", len(catalog.Providers),
		)
	} else if cat, err := calculator.DefaultCloudPricingCatalog(); err == nil {
		setupLog.Info("using embedded pricing catalog",
			"lastVerified", cat.LastVerified,
			"providers", len(cat.Providers),
		)
	}

	// if the enable-http2 flag is false (the default), http/2 should be disabled
	// due to its vulnerabilities. More specifically, disabling http/2 will
	// prevent from being vulnerable to the HTTP/2 Stream Cancellation and
	// Rapid Reset CVEs. For more information see:
	// - https://github.com/advisories/GHSA-qppj-fm5r-hxr3
	// - https://github.com/advisories/GHSA-4374-p667-p6c8
	disableHTTP2 := func(c *tls.Config) {
		setupLog.Info("Disabling HTTP/2")
		c.NextProtos = []string{"http/1.1"}
	}

	if !enableHTTP2 {
		tlsOpts = append(tlsOpts, disableHTTP2)
	}

	// Initial webhook TLS options
	webhookTLSOpts := tlsOpts
	webhookServerOptions := webhook.Options{
		TLSOpts: webhookTLSOpts,
	}

	if len(webhookCertPath) > 0 {
		setupLog.Info("Initializing webhook certificate watcher using provided certificates",
			"webhook-cert-path", webhookCertPath, "webhook-cert-name", webhookCertName, "webhook-cert-key", webhookCertKey)

		webhookServerOptions.CertDir = webhookCertPath
		webhookServerOptions.CertName = webhookCertName
		webhookServerOptions.KeyName = webhookCertKey
	}

	webhookServer := webhook.NewServer(webhookServerOptions)

	// Metrics endpoint is enabled in 'config/default/kustomization.yaml'. The Metrics options configure the server.
	// More info:
	// - https://pkg.go.dev/sigs.k8s.io/controller-runtime@v0.23.1/pkg/metrics/server
	// - https://book.kubebuilder.io/reference/metrics.html
	metricsServerOptions := metricsserver.Options{
		BindAddress:   metricsAddr,
		SecureServing: secureMetrics,
		TLSOpts:       tlsOpts,
	}

	if secureMetrics {
		// FilterProvider is used to protect the metrics endpoint with authn/authz.
		// These configurations ensure that only authorized users and service accounts
		// can access the metrics endpoint. The RBAC are configured in 'config/rbac/kustomization.yaml'. More info:
		// https://pkg.go.dev/sigs.k8s.io/controller-runtime@v0.23.1/pkg/metrics/filters#WithAuthenticationAndAuthorization
		metricsServerOptions.FilterProvider = filters.WithAuthenticationAndAuthorization
	}

	// If the certificate is not specified, controller-runtime will automatically
	// generate self-signed certificates for the metrics server. While convenient for development and testing,
	// this setup is not recommended for production.
	//
	// TODO(user): If you enable certManager, uncomment the following lines:
	// - [METRICS-WITH-CERTS] at config/default/kustomization.yaml to generate and use certificates
	// managed by cert-manager for the metrics server.
	// - [PROMETHEUS-WITH-CERTS] at config/prometheus/kustomization.yaml for TLS certification.
	if len(metricsCertPath) > 0 {
		setupLog.Info("Initializing metrics certificate watcher using provided certificates",
			"metrics-cert-path", metricsCertPath, "metrics-cert-name", metricsCertName, "metrics-cert-key", metricsCertKey)

		metricsServerOptions.CertDir = metricsCertPath
		metricsServerOptions.CertName = metricsCertName
		metricsServerOptions.KeyName = metricsCertKey
	}

	mgr, err := ctrl.NewManager(ctrl.GetConfigOrDie(), ctrl.Options{
		Scheme:                 scheme,
		Metrics:                metricsServerOptions,
		WebhookServer:          webhookServer,
		HealthProbeBindAddress: probeAddr,
		LeaderElection:         enableLeaderElection,
		LeaderElectionID:       "f02aaa31.infercost.ai",
		// LeaderElectionReleaseOnCancel defines if the leader should step down voluntarily
		// when the Manager ends. This requires the binary to immediately end when the
		// Manager is stopped, otherwise, this setting is unsafe. Setting this significantly
		// speeds up voluntary leader transitions as the new leader don't have to wait
		// LeaseDuration time first.
		//
		// In the default scaffold provided, the program ends immediately after
		// the manager stops, so would be fine to enable this option. However,
		// if you are doing or is intended to do any operation such as perform cleanups
		// after the manager stops then its usage might be unsafe.
		// LeaderElectionReleaseOnCancel: true,
	})
	if err != nil {
		setupLog.Error(err, "Failed to start manager")
		os.Exit(1)
	}

	scrapeClient := scraper.NewClient(10 * time.Second)
	apiStore := internalapi.NewStore()
	// Shared utilization sampler: CostProfile writes per-tick power samples;
	// UsageReport reads accumulated active/idle hours for its period. A
	// single process-wide instance is sufficient (single-manager deployment).
	//
	// When --data-dir is set, the sampler is backed by a bbolt store so power
	// history survives restarts and monthly reports are exact. Otherwise it
	// keeps an in-memory window (48h) as before.
	powerSampler, featureErr := newPowerSampler(dataDir, sampleRetention)
	if featureErr != nil {
		setupLog.Error(featureErr, "Failed to configure power sample store")
		os.Exit(1)
	}
	defer func() {
		if err := powerSampler.Close(); err != nil {
			setupLog.Error(err, "Failed to close power sample store")
		}
	}()

	if err := (&controller.CostProfileReconciler{
		Client:              mgr.GetClient(),
		Scheme:              mgr.GetScheme(),
		ScrapeClient:        scrapeClient,
		DCGMEndpoint:        dcgmEndpoint,
		MetalEndpoint:       metalEndpoint,
		NodePowerEndpoint:   nodePowerEndpoint,
		NodePowerMetricName: nodePowerMetricName,
		APIStore:            apiStore,
		Sampler:             powerSampler,
	}).SetupWithManager(mgr); err != nil {
		setupLog.Error(err, "Failed to create controller", "controller", "CostProfile")
		os.Exit(1)
	}
	if err := (&controller.UsageReportReconciler{
		Client:        mgr.GetClient(),
		Scheme:        mgr.GetScheme(),
		ScrapeClient:  scrapeClient,
		DCGMEndpoint:  dcgmEndpoint,
		MetalEndpoint: metalEndpoint,
		APIStore:      apiStore,
		Sampler:       powerSampler,
	}).SetupWithManager(mgr); err != nil {
		setupLog.Error(err, "Failed to create controller", "controller", "UsageReport")
		os.Exit(1)
	}
	if err := (&controller.TokenBudgetReconciler{
		Client:   mgr.GetClient(),
		Scheme:   mgr.GetScheme(),
		APIStore: apiStore,
	}).SetupWithManager(mgr); err != nil {
		setupLog.Error(err, "Failed to create controller", "controller", "TokenBudget")
		os.Exit(1)
	}
	// +kubebuilder:scaffold:builder

	if err := mgr.AddHealthzCheck("healthz", healthz.Ping); err != nil {
		setupLog.Error(err, "Failed to set up health check")
		os.Exit(1)
	}
	if err := mgr.AddReadyzCheck("readyz", healthz.Ping); err != nil {
		setupLog.Error(err, "Failed to set up ready check")
		os.Exit(1)
	}

	ctx := ctrl.SetupSignalHandler()

	// Start the REST API server if enabled.
	if apiAddr != "" {
		apiServer := internalapi.NewServer(apiAddr, apiStore)
		go func() {
			if err := apiServer.Start(ctx); err != nil {
				setupLog.Error(err, "Failed to run API server")
			}
		}()
	}

	setupLog.Info("Starting manager")
	if err := mgr.Start(ctx); err != nil {
		setupLog.Error(err, "Failed to run manager")
		os.Exit(1)
	}
}

// newPowerSampler constructs the shared utilization sampler. When dataDir is
// set it opens a bbolt-backed store so power samples persist across restarts
// and monthly reports are exact; otherwise it keeps the in-memory 48h window.
// The returned sampler owns the store (if any) and must be Close()d.
func newPowerSampler(dataDir string, retention time.Duration) (*utilization.Sampler, error) {
	if dataDir == "" {
		setupLog.Info("no --data-dir set; power samples kept in memory only (48h)")
		return utilization.NewSampler(), nil
	}

	storeDir, err := filepath.Abs(dataDir)
	if err != nil {
		return nil, fmt.Errorf("resolving data dir: %w", err)
	}
	store, err := utilization.OpenStore(filepath.Join(storeDir, "samples.db"))
	if err != nil {
		return nil, err
	}

	effectiveRetention := utilization.DefaultStoreRetention
	if retention > 0 {
		effectiveRetention = retention
	}
	sampler, err := utilization.NewSamplerWithStore(effectiveRetention, store)
	if err != nil {
		_ = store.Close()
		return nil, fmt.Errorf("hydrating sample store: %w", err)
	}
	setupLog.Info("power sample persistence enabled",
		"dir", storeDir,
		"retention", effectiveRetention.String(),
	)
	return sampler, nil
}

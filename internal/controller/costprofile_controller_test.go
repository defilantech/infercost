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

package controller

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/prometheus/client_golang/prometheus/testutil"
	"k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	finopsv1alpha1 "github.com/defilantech/infercost/api/v1alpha1"
	infercostmetrics "github.com/defilantech/infercost/internal/metrics"
	"github.com/defilantech/infercost/internal/scraper"
)

// ---------------------------------------------------------------------------
// Node power headroom (issue #109 story 4)
// ---------------------------------------------------------------------------

// nodePowerMetrics serves a Prometheus text exposition with the default node
// power metric at the given watts.
func nodePowerMetrics(watts float64) string {
	return "# HELP node_power_watts Whole-node power draw in watts.\n" +
		"# TYPE node_power_watts gauge\n" +
		fmt.Sprintf("node_power_watts %g\n", watts)
}

func newNodePowerServer(watts float64) *httptest.Server {
	body := nodePowerMetrics(watts)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(body))
	}))
	return server
}

func headroomProfile(nodeSource *finopsv1alpha1.NodePowerSource) *finopsv1alpha1.CostProfile {
	tdp := int32(150)
	committedKW := 10.0
	return &finopsv1alpha1.CostProfile{
		ObjectMeta: metav1.ObjectMeta{Name: "headroom-profile", Namespace: "default"},
		Spec: finopsv1alpha1.CostProfileSpec{
			Hardware: finopsv1alpha1.HardwareSpec{
				GPUModel:          "NVIDIA GeForce RTX 5060 Ti",
				GPUCount:          2,
				PurchasePriceUSD:  960,
				AmortizationYears: 3,
				TDPWatts:          &tdp,
			},
			Electricity: finopsv1alpha1.ElectricitySpec{RatePerKWh: 0.08, PUEFactor: 1.0},
			NodeSelector: map[string]string{
				"kubernetes.io/hostname": "headroom-node",
			},
			Facility: &finopsv1alpha1.FacilitySpec{
				Recurring:       []finopsv1alpha1.RecurringCost{{Name: "space", MonthlyUSD: 100}},
				CommittedKW:     &committedKW,
				NodePowerSource: nodeSource,
			},
		},
	}
}

func findCondition(conditions []metav1.Condition, condType string) *metav1.Condition {
	for i := range conditions {
		if conditions[i].Type == condType {
			return &conditions[i]
		}
	}
	return nil
}

func TestReadNodePower_EndpointNotConfigured(t *testing.T) {
	// Neither the profile nor the operator configured a node power source:
	// readNodePower must report "not configured" (ok=false) with no
	// condition, so Reconcile leaves PowerHeadroomKW nil.
	r := &CostProfileReconciler{NodePowerEndpoint: ""}
	profile := headroomProfile(nil)

	watts, ok, cond := r.readNodePower(context.Background(), profile)

	if ok {
		t.Errorf("ok = true, want false when no node power source is configured")
	}
	if watts != 0 {
		t.Errorf("watts = %v, want 0", watts)
	}
	if cond != nil {
		t.Errorf("condition = %+v, want nil", cond)
	}
}

func TestReadNodePower_ProfileEndpointOverridesOperatorDefault(t *testing.T) {
	// The profile's Facility.NodePowerSource wins over the operator's
	// --node-power-endpoint default. The operator default points at a dead
	// port; if the profile endpoint weren't honored, the scrape would fail.
	server := newNodePowerServer(4200)
	defer server.Close()
	profile := headroomProfile(&finopsv1alpha1.NodePowerSource{Endpoint: server.URL})
	r := &CostProfileReconciler{NodePowerEndpoint: "http://127.0.0.1:1/metrics"}

	watts, ok, cond := r.readNodePower(context.Background(), profile)

	if !ok {
		t.Fatalf("ok = false, want true (profile endpoint configured)")
	}
	if watts != 4200 {
		t.Errorf("watts = %v, want 4200 (profile endpoint, not operator default)", watts)
	}
	if cond == nil || cond.Status != metav1.ConditionTrue || cond.Reason != "NodePowerOK" {
		t.Errorf("condition = %+v, want True/NodePowerOK", cond)
	}
}

func TestReadNodePower_HealthyReadings(t *testing.T) {
	server := newNodePowerServer(8500)
	defer server.Close()
	profile := headroomProfile(&finopsv1alpha1.NodePowerSource{Endpoint: server.URL})
	r := &CostProfileReconciler{}

	watts, ok, cond := r.readNodePower(context.Background(), profile)

	if !ok {
		t.Fatalf("ok = false, want true")
	}
	if watts != 8500 {
		t.Errorf("watts = %v, want 8500 (summed gauge samples)", watts)
	}
	if cond == nil {
		t.Fatalf("condition = nil, want a NodePowerOK condition")
	}
	if cond.Type != ConditionPowerHeadroomLow {
		t.Errorf("condition type = %q, want %q", cond.Type, ConditionPowerHeadroomLow)
	}
	if cond.Status != metav1.ConditionTrue || cond.Reason != "NodePowerOK" {
		t.Errorf("condition = %s/%s, want True/NodePowerOK", cond.Status, cond.Reason)
	}
	if !strings.Contains(cond.Message, "8500") || !strings.Contains(cond.Message, server.URL) {
		t.Errorf("message missing draw or endpoint: %q", cond.Message)
	}
}

var _ = It("TestReconcile_PowerHeadroomComputed", func() {

	// The reconcile-level tests drive the envtest API server, which only
	// exists once the Ginkgo suite's BeforeSuite has run. Register them as
	// Ginkgo specs (executed by TestControllers) so k8sClient is live.
	server := newNodePowerServer(8500)
	DeferCleanup(server.Close)
	profile := headroomProfile(&finopsv1alpha1.NodePowerSource{Endpoint: server.URL})
	Expect(k8sClient.Create(ctx, profile)).To(Succeed())
	DeferCleanup(func() { Expect(k8sClient.Delete(ctx, profile)).To(Succeed()) })

	r := &CostProfileReconciler{
		Client:       k8sClient,
		Scheme:       k8sClient.Scheme(),
		ScrapeClient: scraper.NewClient(5 * time.Second),
	}
	_, err := r.Reconcile(ctx, reconcile.Request{NamespacedName: types.NamespacedName{Name: profile.Name, Namespace: "default"}})
	Expect(err).NotTo(HaveOccurred())

	updated := &finopsv1alpha1.CostProfile{}
	Expect(k8sClient.Get(ctx, types.NamespacedName{Name: profile.Name, Namespace: "default"}, updated)).To(Succeed())

	Expect(updated.Status.NodePowerDrawWatts).To(BeNumerically("==", 8500))
	Expect(updated.Status.PowerHeadroomKW).NotTo(BeNil())
	Expect(*updated.Status.PowerHeadroomKW).To(BeNumerically("~", 1.5, 1e-9)) // 10 kW - 8.5 kW
	Expect(updated.Status.CommittedKW).NotTo(BeNil())
	Expect(*updated.Status.CommittedKW).To(BeNumerically("==", 10))

	cond := findCondition(updated.Status.Conditions, ConditionPowerHeadroomLow)
	Expect(cond).NotTo(BeNil())
	Expect(cond.Status).To(Equal(metav1.ConditionTrue))
	Expect(cond.Reason).To(Equal("HeadroomLow"))

	node := "headroom-node"
	Expect(testutil.ToFloat64(infercostmetrics.NodePowerDrawWatts.WithLabelValues(profile.Name, node))).To(BeNumerically("==", 8500))
	Expect(testutil.ToFloat64(infercostmetrics.PowerHeadroomKW.WithLabelValues(profile.Name, node))).To(BeNumerically("~", 1.5, 1e-9))
})

var _ = It("TestReconcile_PowerHeadroomNilWithoutNodeSource", func() {

	// CommittedKW is set but no node power source is configured: the
	// reconciler must NOT guess headroom from GPU-only numbers —
	// PowerHeadroomKW stays nil and no headroom condition is emitted.
	profile := headroomProfile(nil)
	Expect(k8sClient.Create(ctx, profile)).To(Succeed())
	DeferCleanup(func() { Expect(k8sClient.Delete(ctx, profile)).To(Succeed()) })

	r := &CostProfileReconciler{
		Client:       k8sClient,
		Scheme:       k8sClient.Scheme(),
		ScrapeClient: scraper.NewClient(5 * time.Second),
	}
	_, err := r.Reconcile(ctx, reconcile.Request{NamespacedName: types.NamespacedName{Name: profile.Name, Namespace: "default"}})
	Expect(err).NotTo(HaveOccurred())

	updated := &finopsv1alpha1.CostProfile{}
	Expect(k8sClient.Get(ctx, types.NamespacedName{Name: profile.Name, Namespace: "default"}, updated)).To(Succeed())

	Expect(updated.Status.PowerHeadroomKW).To(BeNil())
	Expect(updated.Status.NodePowerDrawWatts).To(BeZero())
	Expect(findCondition(updated.Status.Conditions, ConditionPowerHeadroomLow)).To(BeNil())
})

var _ = It("TestReconcile_PowerHeadroomLowClearedBelowThreshold", func() {

	// Draw of 5000 W against 10 kW committed is below the default 80%
	// threshold: the headroom condition must be False/HeadroomOK.
	server := newNodePowerServer(5000)
	DeferCleanup(server.Close)
	profile := headroomProfile(&finopsv1alpha1.NodePowerSource{Endpoint: server.URL})
	Expect(k8sClient.Create(ctx, profile)).To(Succeed())
	DeferCleanup(func() { Expect(k8sClient.Delete(ctx, profile)).To(Succeed()) })

	r := &CostProfileReconciler{
		Client:       k8sClient,
		Scheme:       k8sClient.Scheme(),
		ScrapeClient: scraper.NewClient(5 * time.Second),
	}
	_, err := r.Reconcile(ctx, reconcile.Request{NamespacedName: types.NamespacedName{Name: profile.Name, Namespace: "default"}})
	Expect(err).NotTo(HaveOccurred())

	updated := &finopsv1alpha1.CostProfile{}
	Expect(k8sClient.Get(ctx, types.NamespacedName{Name: profile.Name, Namespace: "default"}, updated)).To(Succeed())

	Expect(updated.Status.PowerHeadroomKW).NotTo(BeNil())
	Expect(*updated.Status.PowerHeadroomKW).To(BeNumerically("~", 5, 1e-9)) // 10 kW - 5 kW

	cond := findCondition(updated.Status.Conditions, ConditionPowerHeadroomLow)
	Expect(cond).NotTo(BeNil())
	Expect(cond.Status).To(Equal(metav1.ConditionFalse))
	Expect(cond.Reason).To(Equal("HeadroomOK"))
})

var _ = It("TestReconcile_PowerHeadroomCustomThreshold", func() {

	// Draw of 8500 W against 10 kW committed is above the default 80%
	// threshold, but the profile overrides HeadroomThresholdPercent to 0.95:
	// the headroom condition must be False/HeadroomOK because the custom
	// threshold wins over the default.
	server := newNodePowerServer(8500)
	DeferCleanup(server.Close)
	profile := headroomProfile(&finopsv1alpha1.NodePowerSource{Endpoint: server.URL})
	customThreshold := 0.95
	profile.Spec.Facility.HeadroomThresholdPercent = &customThreshold
	Expect(k8sClient.Create(ctx, profile)).To(Succeed())
	DeferCleanup(func() { Expect(k8sClient.Delete(ctx, profile)).To(Succeed()) })

	r := &CostProfileReconciler{
		Client:       k8sClient,
		Scheme:       k8sClient.Scheme(),
		ScrapeClient: scraper.NewClient(5 * time.Second),
	}
	_, err := r.Reconcile(ctx, reconcile.Request{NamespacedName: types.NamespacedName{Name: profile.Name, Namespace: "default"}})
	Expect(err).NotTo(HaveOccurred())

	updated := &finopsv1alpha1.CostProfile{}
	Expect(k8sClient.Get(ctx, types.NamespacedName{Name: profile.Name, Namespace: "default"}, updated)).To(Succeed())

	cond := findCondition(updated.Status.Conditions, ConditionPowerHeadroomLow)
	Expect(cond).NotTo(BeNil())
	Expect(cond.Status).To(Equal(metav1.ConditionFalse))
	Expect(cond.Reason).To(Equal("HeadroomOK"))
	Expect(cond.Message).To(ContainSubstring("95%"))
})

var _ = Describe("CostProfile Controller", func() {
	Context("When reconciling a resource", func() {
		const resourceName = "test-costprofile"
		const conditionTypeReady = "Ready"

		ctx := context.Background()

		typeNamespacedName := types.NamespacedName{
			Name:      resourceName,
			Namespace: "default",
		}
		costprofile := &finopsv1alpha1.CostProfile{}

		BeforeEach(func() {
			By("creating the custom resource for the Kind CostProfile")
			err := k8sClient.Get(ctx, typeNamespacedName, costprofile)
			if err != nil && errors.IsNotFound(err) {
				tdp := int32(150)
				resource := &finopsv1alpha1.CostProfile{
					ObjectMeta: metav1.ObjectMeta{
						Name:      resourceName,
						Namespace: "default",
					},
					Spec: finopsv1alpha1.CostProfileSpec{
						Hardware: finopsv1alpha1.HardwareSpec{
							GPUModel:                  "NVIDIA GeForce RTX 5060 Ti",
							GPUCount:                  2,
							PurchasePriceUSD:          960,
							AmortizationYears:         3,
							MaintenancePercentPerYear: 0.05,
							TDPWatts:                  &tdp,
						},
						Electricity: finopsv1alpha1.ElectricitySpec{
							RatePerKWh: 0.08,
							PUEFactor:  1.0,
						},
						NodeSelector: map[string]string{
							"kubernetes.io/hostname": "test-node",
						},
					},
				}
				Expect(k8sClient.Create(ctx, resource)).To(Succeed())
			}
		})

		AfterEach(func() {
			resource := &finopsv1alpha1.CostProfile{}
			err := k8sClient.Get(ctx, typeNamespacedName, resource)
			Expect(err).NotTo(HaveOccurred())

			By("Cleanup the specific resource instance CostProfile")
			Expect(k8sClient.Delete(ctx, resource)).To(Succeed())
		})

		It("should successfully reconcile and compute costs using TDP fallback", func() {
			By("Reconciling the created resource")
			controllerReconciler := &CostProfileReconciler{
				Client:       k8sClient,
				Scheme:       k8sClient.Scheme(),
				ScrapeClient: scraper.NewClient(5 * time.Second),
				DCGMEndpoint: "", // No DCGM — should fall back to TDP
			}

			result, err := controllerReconciler.Reconcile(ctx, reconcile.Request{
				NamespacedName: typeNamespacedName,
			})
			Expect(err).NotTo(HaveOccurred())
			Expect(result.RequeueAfter).To(Equal(30 * time.Second))

			By("Verifying the status was updated")
			updated := &finopsv1alpha1.CostProfile{}
			Expect(k8sClient.Get(ctx, typeNamespacedName, updated)).To(Succeed())
			Expect(updated.Status.HourlyCostUSD).To(BeNumerically(">", 0))
			Expect(updated.Status.AmortizationRatePerHour).To(BeNumerically(">", 0))
			Expect(updated.Status.ElectricityCostPerHour).To(BeNumerically(">", 0))
			Expect(updated.Status.CurrentPowerDrawWatts).To(BeNumerically("==", 300)) // 2 GPUs * 150W TDP
			Expect(updated.Status.LastUpdated).NotTo(BeNil())

			By("Verifying the Ready condition is set")
			Expect(updated.Status.Conditions).NotTo(BeEmpty())
			var readyCondition *metav1.Condition
			for i := range updated.Status.Conditions {
				if updated.Status.Conditions[i].Type == conditionTypeReady {
					readyCondition = &updated.Status.Conditions[i]
					break
				}
			}
			Expect(readyCondition).NotTo(BeNil())
			Expect(readyCondition.Status).To(Equal(metav1.ConditionTrue))
			Expect(readyCondition.Reason).To(Equal("CostComputed"))
		})

		It("should handle not-found gracefully", func() {
			controllerReconciler := &CostProfileReconciler{
				Client:       k8sClient,
				Scheme:       k8sClient.Scheme(),
				ScrapeClient: scraper.NewClient(5 * time.Second),
			}

			_, err := controllerReconciler.Reconcile(ctx, reconcile.Request{
				NamespacedName: types.NamespacedName{
					Name:      "nonexistent",
					Namespace: "default",
				},
			})
			Expect(err).NotTo(HaveOccurred())
		})
	})
})

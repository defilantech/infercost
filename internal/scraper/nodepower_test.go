package scraper

import (
	"context"
	"math"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestScrapeNodePower(t *testing.T) {
	metricsText := `# HELP node_power_watts Node power draw (in W).
# TYPE node_power_watts gauge
node_power_watts{sensor="psu1"} 120.5
node_power_watts{sensor="psu2"} 79.5
node_power_watts{sensor="cpu"} 50.0
`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(metricsText))
	}))
	defer server.Close()

	client := NewClient(5 * time.Second)
	watts, err := ScrapeNodePower(context.Background(), client, server.URL, "")
	if err != nil {
		t.Fatalf("ScrapeNodePower returned error: %v", err)
	}

	want := 120.5 + 79.5 + 50.0
	if math.Abs(watts-want) > 1e-9 {
		t.Errorf("ScrapeNodePower = %v, want %v", watts, want)
	}
}

func TestScrapeNodePower_CustomMetricName(t *testing.T) {
	metricsText := `# HELP node_power_watts Node power draw (in W).
# TYPE node_power_watts gauge
node_power_watts{sensor="psu1"} 120.5
# HELP bmc_power_total BMC-reported total power draw (in W).
# TYPE bmc_power_total gauge
bmc_power_total 300.25
bmc_power_total{domain="chassis"} 45.75
`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(metricsText))
	}))
	defer server.Close()

	client := NewClient(5 * time.Second)
	watts, err := ScrapeNodePower(context.Background(), client, server.URL, "bmc_power_total")
	if err != nil {
		t.Fatalf("ScrapeNodePower returned error: %v", err)
	}

	want := 300.25 + 45.75
	if math.Abs(watts-want) > 1e-9 {
		t.Errorf("ScrapeNodePower = %v, want %v (only bmc_power_total samples)", watts, want)
	}
}

func TestScrapeNodePower_NoMatchingSamples(t *testing.T) {
	metricsText := `# HELP node_cpu_seconds_total Seconds the CPUs spent in each mode.
# TYPE node_cpu_seconds_total counter
node_cpu_seconds_total{cpu="0",mode="idle"} 12345.67
`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(metricsText))
	}))
	defer server.Close()

	client := NewClient(5 * time.Second)
	watts, err := ScrapeNodePower(context.Background(), client, server.URL, "")
	if err == nil {
		t.Fatal("expected error when no samples match the target metric")
	}
	if math.Abs(watts) > 1e-9 {
		t.Errorf("ScrapeNodePower = %v, want 0 on error", watts)
	}
}

func TestScrapeNodePower_HTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()

	client := NewClient(5 * time.Second)
	_, err := ScrapeNodePower(context.Background(), client, server.URL, "")
	if err == nil {
		t.Fatal("expected error for HTTP 503 response")
	}
}

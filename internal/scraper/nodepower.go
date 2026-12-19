package scraper

import (
	"context"
	"fmt"
)

const (
	// DefaultNodePowerMetric is the default node-level power metric in watts
	// (e.g. exposed by node power exporters such as IPMI/BMC exporters).
	DefaultNodePowerMetric = "node_power_watts"
)

// ScrapeNodePower fetches node-level power draw in watts from a metrics
// endpoint and returns the sum across all matching samples (whole-node watts).
// When metricName is empty, DefaultNodePowerMetric is used.
func ScrapeNodePower(ctx context.Context, client *Client, endpoint, metricName string) (float64, error) {
	effectiveMetricName := metricName
	if effectiveMetricName == "" {
		effectiveMetricName = DefaultNodePowerMetric
	}

	samples, err := client.Scrape(ctx, endpoint)
	if err != nil {
		return 0, fmt.Errorf("scraping node power: %w", err)
	}

	powerSamples := FilterByName(samples, effectiveMetricName)
	if len(powerSamples) == 0 {
		return 0, fmt.Errorf("no samples for metric %q at endpoint %s", effectiveMetricName, endpoint)
	}

	var total float64
	for _, s := range powerSamples {
		total += s.Value
	}
	return total, nil
}

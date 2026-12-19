package metrics

import (
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus/testutil"
	"sigs.k8s.io/controller-runtime/pkg/metrics"
)

// TestNodePowerGaugesRegisteredAndSet verifies that the node-level power
// gauges are registered with the default prometheus registry under their
// fully-qualified names and that setting values produces the expected
// label/value output.
func TestNodePowerGaugesRegisteredAndSet(t *testing.T) {
	// Set values so the gauge families emit samples.
	NodePowerDrawWatts.WithLabelValues("default", "node-a").Set(350.5)
	PowerHeadroomKW.WithLabelValues("default", "node-a").Set(1.25)

	// Gather the registry and confirm both metric families are present.
	families, err := metrics.Registry.Gather()
	if err != nil {
		t.Fatalf("gather controller-runtime metrics registry: %v", err)
	}
	present := map[string]bool{}
	for _, f := range families {
		present[f.GetName()] = true
	}
	for _, name := range []string{
		"infercost_node_power_draw_watts",
		"infercost_power_headroom_kw",
	} {
		if !present[name] {
			t.Errorf("metric family %q not registered in controller-runtime metrics registry", name)
		}
	}

	const expectedPower = `# HELP infercost_node_power_draw_watts Whole-node power draw in watts from the configured node-level power source.
# TYPE infercost_node_power_draw_watts gauge
infercost_node_power_draw_watts{cost_profile="default",node="node-a"} 350.5
`
	const expectedHeadroom = `# HELP infercost_power_headroom_kw Remaining power headroom in kW against the facility committed allocation.
# TYPE infercost_power_headroom_kw gauge
infercost_power_headroom_kw{cost_profile="default",node="node-a"} 1.25
`
	if err := testutil.CollectAndCompare(NodePowerDrawWatts, strings.NewReader(expectedPower)); err != nil {
		t.Errorf("unexpected node power draw output:\n%v", err)
	}
	if err := testutil.CollectAndCompare(PowerHeadroomKW, strings.NewReader(expectedHeadroom)); err != nil {
		t.Errorf("unexpected power headroom output:\n%v", err)
	}
}

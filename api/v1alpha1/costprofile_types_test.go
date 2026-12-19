package v1alpha1

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestFacilitySpecDeepCopyRoundTrip(t *testing.T) {
	committedKW := 100.5
	threshold := 0.75
	original := FacilitySpec{
		Recurring:                []RecurringCost{{Name: "colo", MonthlyUSD: 2000}},
		CommittedKW:              &committedKW,
		HeadroomThresholdPercent: &threshold,
		NodePowerSource: &NodePowerSource{
			Endpoint:   "http://bmc:9100",
			MetricName: "redfish_power_watts",
		},
	}

	copied := original.DeepCopy()

	if copied.CommittedKW == nil || *copied.CommittedKW != 100.5 {
		t.Errorf("CommittedKW = %v, want 100.5", copied.CommittedKW)
	}
	if copied.HeadroomThresholdPercent == nil || *copied.HeadroomThresholdPercent != 0.75 {
		t.Errorf("HeadroomThresholdPercent = %v, want 0.75", copied.HeadroomThresholdPercent)
	}
	if copied.NodePowerSource == nil {
		t.Fatalf("NodePowerSource = nil, want non-nil")
	}
	if copied.NodePowerSource.Endpoint != "http://bmc:9100" {
		t.Errorf("NodePowerSource.Endpoint = %q, want %q", copied.NodePowerSource.Endpoint, "http://bmc:9100")
	}
	if copied.NodePowerSource.MetricName != "redfish_power_watts" {
		t.Errorf("NodePowerSource.MetricName = %q, want %q", copied.NodePowerSource.MetricName, "redfish_power_watts")
	}

	// Pointers must be distinct: mutating the original's pointed-to values
	// must not change the copy.
	if copied.CommittedKW == original.CommittedKW {
		t.Errorf("CommittedKW pointer is shared between original and copy")
	}
	if copied.HeadroomThresholdPercent == original.HeadroomThresholdPercent {
		t.Errorf("HeadroomThresholdPercent pointer is shared between original and copy")
	}
	if copied.NodePowerSource == original.NodePowerSource {
		t.Errorf("NodePowerSource pointer is shared between original and copy")
	}

	newCommitted := 999.0
	newThreshold := 0.10
	*original.CommittedKW = newCommitted
	*original.HeadroomThresholdPercent = newThreshold
	original.NodePowerSource.Endpoint = "http://mutated:9100"

	if *copied.CommittedKW != 100.5 {
		t.Errorf("copy CommittedKW mutated to %v via original", *copied.CommittedKW)
	}
	if *copied.HeadroomThresholdPercent != 0.75 {
		t.Errorf("copy HeadroomThresholdPercent mutated to %v via original", *copied.HeadroomThresholdPercent)
	}
	if copied.NodePowerSource.Endpoint != "http://bmc:9100" {
		t.Errorf("copy NodePowerSource.Endpoint mutated to %q via original", copied.NodePowerSource.Endpoint)
	}
}

func TestFacilitySpecJSONRoundTrip(t *testing.T) {
	committedKW := 100.5
	threshold := 0.75
	original := FacilitySpec{
		CommittedKW:              &committedKW,
		HeadroomThresholdPercent: &threshold,
		NodePowerSource: &NodePowerSource{
			Endpoint:   "http://bmc:9100",
			MetricName: "redfish_power_watts",
		},
	}

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	for _, key := range []string{"committedKW", "headroomThresholdPercent", "nodePowerSource"} {
		if !strings.Contains(string(data), `"`+key+`"`) {
			t.Errorf("marshaled JSON missing key %q: %s", key, data)
		}
	}

	var decoded FacilitySpec
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if decoded.CommittedKW == nil || *decoded.CommittedKW != 100.5 {
		t.Errorf("round-tripped CommittedKW = %v, want 100.5", decoded.CommittedKW)
	}
	if decoded.HeadroomThresholdPercent == nil || *decoded.HeadroomThresholdPercent != 0.75 {
		t.Errorf("round-tripped HeadroomThresholdPercent = %v, want 0.75", decoded.HeadroomThresholdPercent)
	}
	if decoded.NodePowerSource == nil || decoded.NodePowerSource.Endpoint != "http://bmc:9100" {
		t.Errorf("round-tripped NodePowerSource = %+v, want Endpoint http://bmc:9100", decoded.NodePowerSource)
	}

	// Zero-value FacilitySpec must omit the optional keys via omitempty.
	zeroData, err := json.Marshal(FacilitySpec{})
	if err != nil {
		t.Fatalf("marshal zero value: %v", err)
	}
	for _, key := range []string{"committedKW", "headroomThresholdPercent", "nodePowerSource"} {
		if strings.Contains(string(zeroData), `"`+key+`"`) {
			t.Errorf("zero-value JSON unexpectedly contains key %q: %s", key, zeroData)
		}
	}
}

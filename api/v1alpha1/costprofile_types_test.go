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

package v1alpha1

import (
	"encoding/json"
	"strings"
	"testing"
)

const (
	testRedfishEndpoint = "http://bmc:9100"
	testRedfishMetric   = "redfish_power_watts"
)

func TestFacilitySpecDeepCopyRoundTrip(t *testing.T) {
	committedKW := 100.5
	threshold := 0.75
	original := FacilitySpec{
		Recurring:                []RecurringCost{{Name: "colo", MonthlyUSD: 2000}},
		CommittedKW:              &committedKW,
		HeadroomThresholdPercent: &threshold,
		NodePowerSource: &NodePowerSource{
			Endpoint:   testRedfishEndpoint,
			MetricName: testRedfishMetric,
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
	if copied.NodePowerSource.Endpoint != testRedfishEndpoint {
		t.Errorf("NodePowerSource.Endpoint = %q, want %q", copied.NodePowerSource.Endpoint, testRedfishEndpoint)
	}
	if copied.NodePowerSource.MetricName != testRedfishMetric {
		t.Errorf("NodePowerSource.MetricName = %q, want %q", copied.NodePowerSource.MetricName, testRedfishMetric)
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
	if copied.NodePowerSource.Endpoint != testRedfishEndpoint {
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
			Endpoint:   testRedfishEndpoint,
			MetricName: testRedfishMetric,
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
	if decoded.NodePowerSource == nil || decoded.NodePowerSource.Endpoint != testRedfishEndpoint {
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

func TestCostProfileStatusDeepCopyRoundTrip(t *testing.T) {
	headroom := 12.5
	committed := 50.0
	original := CostProfileStatus{
		NodePowerDrawWatts: 37500,
		PowerHeadroomKW:    &headroom,
		CommittedKW:        &committed,
	}

	copied := original.DeepCopy()
	if copied.NodePowerDrawWatts != 37500 {
		t.Errorf("NodePowerDrawWatts = %v, want 37500", copied.NodePowerDrawWatts)
	}
	if copied.PowerHeadroomKW == nil || *copied.PowerHeadroomKW != 12.5 {
		t.Errorf("PowerHeadroomKW = %v, want 12.5", copied.PowerHeadroomKW)
	}
	if copied.CommittedKW == nil || *copied.CommittedKW != 50.0 {
		t.Errorf("CommittedKW = %v, want 50.0", copied.CommittedKW)
	}
	if copied.PowerHeadroomKW == original.PowerHeadroomKW {
		t.Errorf("PowerHeadroomKW pointer is shared between original and copy")
	}
	if copied.CommittedKW == original.CommittedKW {
		t.Errorf("CommittedKW pointer is shared between original and copy")
	}

	*original.PowerHeadroomKW = 0
	*original.CommittedKW = 1
	if *copied.PowerHeadroomKW != 12.5 {
		t.Errorf("copy PowerHeadroomKW mutated to %v via original", *copied.PowerHeadroomKW)
	}
	if *copied.CommittedKW != 50.0 {
		t.Errorf("copy CommittedKW mutated to %v via original", *copied.CommittedKW)
	}
}

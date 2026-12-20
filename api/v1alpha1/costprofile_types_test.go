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

func TestLiteLLMScraperSpecJSONRoundTrip(t *testing.T) {
	bearerRef := "litellm-bearer-token"
	original := CostProfileSpec{
		Hardware: HardwareSpec{
			GPUModel:          "NVIDIA GeForce RTX 5060 Ti",
			GPUCount:          2,
			PurchasePriceUSD:  1000,
			AmortizationYears: 3,
		},
		Electricity: ElectricitySpec{RatePerKWh: 0.12},
		LiteLLM: &LiteLLMScraperSpec{
			Enabled:              true,
			Endpoint:             "http://litellm:4000",
			BearerTokenSecretRef: &bearerRef,
		},
	}

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	for _, key := range []string{"litellm", "enabled", "endpoint", "bearerTokenSecretRef"} {
		if !strings.Contains(string(data), `"`+key+`"`) {
			t.Errorf("marshaled JSON missing key %q: %s", key, data)
		}
	}

	var decoded CostProfileSpec
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if decoded.LiteLLM == nil {
		t.Fatalf("round-tripped LiteLLM = nil, want non-nil")
	}
	if !decoded.LiteLLM.Enabled {
		t.Errorf("round-tripped LiteLLM.Enabled = false, want true")
	}
	if decoded.LiteLLM.Endpoint != "http://litellm:4000" {
		t.Errorf("round-tripped LiteLLM.Endpoint = %q, want %q", decoded.LiteLLM.Endpoint, "http://litellm:4000")
	}
	if decoded.LiteLLM.BearerTokenSecretRef == nil || *decoded.LiteLLM.BearerTokenSecretRef != bearerRef {
		t.Errorf("round-tripped LiteLLM.BearerTokenSecretRef = %v, want %q", decoded.LiteLLM.BearerTokenSecretRef, bearerRef)
	}

	// Nil LiteLLM (the zero-credential default) must omit the "litellm"
	// key entirely via omitempty.
	nilSpec := CostProfileSpec{
		Hardware:    original.Hardware,
		Electricity: original.Electricity,
	}
	nilData, err := json.Marshal(nilSpec)
	if err != nil {
		t.Fatalf("marshal nil LiteLLM: %v", err)
	}
	if strings.Contains(string(nilData), `"litellm"`) {
		t.Errorf("nil-LiteLLM JSON unexpectedly contains key %q: %s", "litellm", nilData)
	}
}

func TestLiteLLMScraperSpecDeepCopyRoundTrip(t *testing.T) {
	bearerRef := "litellm-bearer-token"
	original := CostProfileSpec{
		Hardware: HardwareSpec{
			GPUModel:          "NVIDIA GeForce RTX 5060 Ti",
			GPUCount:          2,
			PurchasePriceUSD:  1000,
			AmortizationYears: 3,
		},
		Electricity: ElectricitySpec{RatePerKWh: 0.12},
		LiteLLM: &LiteLLMScraperSpec{
			Enabled:              true,
			Endpoint:             "http://litellm:4000",
			BearerTokenSecretRef: &bearerRef,
		},
	}

	copied := original.DeepCopy()

	if copied.LiteLLM == nil {
		t.Fatalf("copied LiteLLM = nil, want non-nil")
	}
	if !copied.LiteLLM.Enabled {
		t.Errorf("copied LiteLLM.Enabled = false, want true")
	}
	if copied.LiteLLM.Endpoint != "http://litellm:4000" {
		t.Errorf("copied LiteLLM.Endpoint = %q, want %q", copied.LiteLLM.Endpoint, "http://litellm:4000")
	}
	if copied.LiteLLM.BearerTokenSecretRef == nil || *copied.LiteLLM.BearerTokenSecretRef != bearerRef {
		t.Fatalf("copied LiteLLM.BearerTokenSecretRef = %v, want %q", copied.LiteLLM.BearerTokenSecretRef, bearerRef)
	}
	if copied.LiteLLM == original.LiteLLM {
		t.Errorf("LiteLLM pointer is shared between original and copy")
	}
	if copied.LiteLLM.BearerTokenSecretRef == original.LiteLLM.BearerTokenSecretRef {
		t.Errorf("BearerTokenSecretRef pointer is shared between original and copy")
	}

	// Mutating the original's pointed-to values must not change the copy.
	*original.LiteLLM.BearerTokenSecretRef = "mutated"
	original.LiteLLM.Endpoint = "http://mutated:4000"
	original.LiteLLM.Enabled = false

	if *copied.LiteLLM.BearerTokenSecretRef != "litellm-bearer-token" {
		t.Errorf("copy BearerTokenSecretRef mutated to %q via original", *copied.LiteLLM.BearerTokenSecretRef)
	}
	if copied.LiteLLM.Endpoint != "http://litellm:4000" {
		t.Errorf("copy LiteLLM.Endpoint mutated to %q via original", copied.LiteLLM.Endpoint)
	}
	if !copied.LiteLLM.Enabled {
		t.Errorf("copy LiteLLM.Enabled mutated to false via original")
	}

	// A nil LiteLLM (zero-credential default) must stay nil through DeepCopy.
	nilSpec := CostProfileSpec{
		Hardware:    original.Hardware,
		Electricity: original.Electricity,
	}
	if nilSpec.DeepCopy().LiteLLM != nil {
		t.Errorf("nil-LiteLLM spec deep-copied to non-nil LiteLLM")
	}
}

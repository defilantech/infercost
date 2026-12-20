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
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const (
	// ConditionPowerHeadroomLow is set when whole-node power draw reaches or
	// exceeds the configured fraction of the facility's committed power
	// allocation.
	ConditionPowerHeadroomLow = "PowerHeadroomLow"
)

// HardwareSpec declares the GPU hardware economics for a node or pool.
type HardwareSpec struct {
	// gpuModel is the GPU model name (e.g. "NVIDIA GeForce RTX 5060 Ti", "NVIDIA H100 SXM5").
	// +kubebuilder:validation:MinLength=1
	GPUModel string `json:"gpuModel"`

	// gpuCount is the number of GPUs covered by this cost profile.
	// +kubebuilder:validation:Minimum=1
	GPUCount int32 `json:"gpuCount"`

	// purchasePriceUSD is the total purchase price of the GPU hardware in USD.
	PurchasePriceUSD float64 `json:"purchasePriceUSD"`

	// amortizationYears is the useful life over which the hardware cost is amortized.
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:default=3
	AmortizationYears int32 `json:"amortizationYears"`

	// maintenancePercentPerYear is the annual maintenance cost as a percentage of purchase price (0.0-1.0).
	// +optional
	MaintenancePercentPerYear float64 `json:"maintenancePercentPerYear,omitempty"`

	// tdpWatts is the thermal design power per GPU in watts. Used as fallback when DCGM
	// power metrics are unavailable. If omitted, real-time DCGM metrics are required.
	// +optional
	TDPWatts *int32 `json:"tdpWatts,omitempty"`
}

// ElectricitySpec declares electricity cost parameters.
type ElectricitySpec struct {
	// ratePerKWh is the electricity cost in USD per kilowatt-hour.
	RatePerKWh float64 `json:"ratePerKWh"`

	// pueFactor is the Power Usage Effectiveness factor. 1.0 means no overhead (typical for
	// homelabs), 1.2-1.6 for data centers. Defaults to 1.0.
	// +optional
	PUEFactor float64 `json:"pueFactor,omitempty"`

	// idleWattsThreshold is the total GPU power (in watts across all GPUs
	// covered by this profile) above which a sample is considered "active"
	// for utilization accounting. Samples at or below this threshold are
	// treated as idle: the hardware still costs money (amortization + idle
	// electricity), but those intervals don't inflate $/token dashboards.
	// When omitted, InferCost defaults to 20% of (TDPWatts × GPUCount),
	// or 30 W × GPUCount when TDP isn't declared.
	// +kubebuilder:validation:Minimum=0
	// +optional
	IdleWattsThreshold *float64 `json:"idleWattsThreshold,omitempty"`
}

// FacilitySpec declares recurring facility costs that do not depend on power
// draw: a colocation cage or rack, a flat-rate power allocation (a committed
// number of kW billed the same whatever is drawn), network connectivity. They
// are spread evenly over the hours of the month and added to the hourly cost
// like hardware amortization. Power billed this way belongs here, with
// electricity.ratePerKWh set to 0, rather than as an effective per-kWh rate:
// a flat fee costs the same at any draw, so the marginal energy cost of a
// token under it is zero.
type FacilitySpec struct {
	// recurring lists the facility's fixed monthly charges.
	// +kubebuilder:validation:MinItems=1
	// +listType=map
	// +listMapKey=name
	// +required
	Recurring []RecurringCost `json:"recurring"`

	// share is the fraction of these charges this profile carries, for when
	// several profiles share one contract. Defaults to 1 (the whole contract).
	// +kubebuilder:validation:ExclusiveMinimum=true
	// +kubebuilder:validation:Minimum=0
	// +kubebuilder:validation:Maximum=1
	// +optional
	Share *float64 `json:"share,omitempty"`

	// committedKW is the committed power allocation for this facility, in
	// kilowatts. Nil means "no committed allocation" and suppresses headroom
	// reporting.
	// +kubebuilder:validation:Minimum=0
	// +kubebuilder:validation:ExclusiveMinimum=true
	// +optional
	CommittedKW *float64 `json:"committedKW,omitempty"`

	// nodePowerSource configures where whole-node power draw is scraped from
	// (e.g. a BMC exporter). Nil means node power is not configured.
	// +optional
	NodePowerSource *NodePowerSource `json:"nodePowerSource,omitempty"`

	// headroomThresholdPercent is the fraction of committedKW (0-1) at or above
	// which whole-node power draw raises the PowerHeadroomLow condition
	// (e.g. 0.8 warns once draw reaches 80% of the committed allocation).
	// +kubebuilder:validation:Minimum=0
	// +kubebuilder:validation:Maximum=1
	// +optional
	HeadroomThresholdPercent *float64 `json:"headroomThresholdPercent,omitempty"`
}

// NodePowerSource configures scraping of whole-node power draw, used to
// compute power headroom against the facility's committed allocation.
type NodePowerSource struct {
	// endpoint is the URL to scrape node power from (e.g. "http://bmc:9100").
	// Empty string means not configured.
	// +optional
	Endpoint string `json:"endpoint,omitempty"`

	// metricName is the Prometheus metric name for node power draw. Empty
	// means use the package default (DefaultNodePowerMetricName).
	// +optional
	MetricName string `json:"metricName,omitempty"`
}

// DefaultNodePowerMetricName is the default Prometheus metric name used for
// whole-node power draw when NodePowerSource.MetricName is unset.
const DefaultNodePowerMetricName = "node_power_watts"

// MonthlyUSD is the facility charges this profile carries per month: the
// recurring charges summed, times share (1 when unset). A nil facility is 0.
func (f *FacilitySpec) MonthlyUSD() float64 {
	if f == nil {
		return 0
	}
	var sum float64
	for _, c := range f.Recurring {
		sum += c.MonthlyUSD
	}
	if f.Share != nil {
		sum *= *f.Share
	}
	return sum
}

// RecurringCost is one fixed monthly charge.
type RecurringCost struct {
	// name identifies the charge, for example "space", "power" or "network".
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=63
	// +required
	Name string `json:"name"`

	// monthlyUSD is the charge per month in USD.
	// +kubebuilder:validation:Minimum=0
	// +required
	MonthlyUSD float64 `json:"monthlyUSD"`
}

// CloudTarget names a specific cloud provider + model to compute break-even
// against. Both must match an entry in the bundled cloud pricing catalog
// (case-insensitive); unknown targets are skipped and surfaced via a status
// condition rather than silently ignored.
type CloudTarget struct {
	// provider is the cloud provider name (e.g. "anthropic", "openai", "google").
	// +kubebuilder:validation:MinLength=1
	Provider string `json:"provider"`

	// model is the cloud model id (e.g. "claude-sonnet-4-6", "gpt-5.4-nano").
	// +kubebuilder:validation:MinLength=1
	Model string `json:"model"`
}

// CloudComparisonSpec selects which cloud models the break-even analysis is
// computed against for workloads covered by this profile.
type CloudComparisonSpec struct {
	// targets is the list of cloud provider+model pairs to compare against.
	// Choose models comparable to what you self-host (a small coder model
	// breaks even against a budget cloud model, not a flagship). When omitted,
	// InferCost defaults to one mid-tier model per provider.
	// +optional
	Targets []CloudTarget `json:"targets,omitempty"`
}

// LiteLLMScraperSpec configures scraping of inference metrics from a
// LiteLLM proxy endpoint. Zero-credential default: when LiteLLM is nil on
// CostProfileSpec, the LiteLLM scraper is disabled and no credentials are
// required.
type LiteLLMScraperSpec struct {
	// enabled turns on LiteLLM metric scraping for workloads covered by
	// this cost profile.
	// +optional
	Enabled bool `json:"enabled,omitempty"`

	// endpoint is the base URL of the LiteLLM proxy to scrape (e.g.
	// "http://litellm:4000").
	// +optional
	Endpoint string `json:"endpoint,omitempty"`

	// bearerTokenSecretRef is the name of a Secret containing the bearer
	// token used to authenticate against the LiteLLM proxy. Nil means no
	// authentication.
	// +optional
	BearerTokenSecretRef *string `json:"bearerTokenSecretRef,omitempty"`
}

// CostProfileSpec defines the hardware economics for computing inference costs.
type CostProfileSpec struct {
	// hardware declares GPU hardware cost parameters.
	// +required
	Hardware HardwareSpec `json:"hardware"`

	// electricity declares electricity cost parameters.
	// +required
	Electricity ElectricitySpec `json:"electricity"`

	// nodeSelector matches nodes whose inference workloads are covered by this cost profile.
	// Uses standard Kubernetes label selectors.
	// +optional
	NodeSelector map[string]string `json:"nodeSelector,omitempty"`

	// namespaceSelector limits cost attribution to pods in matching namespaces.
	// If omitted, all namespaces on matching nodes are included.
	// +optional
	NamespaceSelector map[string]string `json:"namespaceSelector,omitempty"`

	// cloudComparison selects which cloud models the break-even analysis compares
	// against. When omitted, a sensible mid-tier default per provider is used.
	// +optional
	CloudComparison *CloudComparisonSpec `json:"cloudComparison,omitempty"`

	// facility declares fixed recurring facility costs (colocation space,
	// flat-rate power, connectivity) that do not depend on power draw.
	// +optional
	Facility *FacilitySpec `json:"facility,omitempty"`

	// litellm configures scraping of inference metrics from a LiteLLM
	// proxy. Nil means the LiteLLM scraper is disabled and no credentials
	// are required (zero-credential default).
	// +optional
	LiteLLM *LiteLLMScraperSpec `json:"litellm,omitempty"`
}

// CostProfileStatus defines the computed state of a CostProfile.
type CostProfileStatus struct {
	// hourlyCostUSD is the total computed hourly cost: amortization, electricity
	// and facility.
	// +optional
	HourlyCostUSD float64 `json:"hourlyCostUSD,omitempty"`

	// amortizationRatePerHour is the hardware amortization component of hourly cost.
	// +optional
	AmortizationRatePerHour float64 `json:"amortizationRatePerHour,omitempty"`

	// electricityCostPerHour is the electricity component of hourly cost at current power draw.
	// +optional
	ElectricityCostPerHour float64 `json:"electricityCostPerHour,omitempty"`

	// facilityCostPerHour is the facility component of hourly cost: the
	// recurring monthly charges times share, spread over the hours of a month.
	// +optional
	FacilityCostPerHour float64 `json:"facilityCostPerHour,omitempty"`

	// currentPowerDrawWatts is the real-time total GPU power draw from DCGM.
	// +optional
	CurrentPowerDrawWatts float64 `json:"currentPowerDrawWatts,omitempty"`

	// nodePowerDrawWatts is the real-time whole-node power draw from the
	// configured node power source.
	// +optional
	NodePowerDrawWatts float64 `json:"nodePowerDrawWatts,omitempty"`

	// powerHeadroomKW is the remaining power headroom against the committed
	// allocation, in kilowatts. Nil means "no headroom reported" (no
	// committed allocation or no node power source), distinct from 0.
	// +optional
	PowerHeadroomKW *float64 `json:"powerHeadroomKW,omitempty"`

	// committedKW echoes the facility's committed power allocation, in
	// kilowatts, that headroom is computed against.
	// +optional
	CommittedKW *float64 `json:"committedKW,omitempty"`

	// lastUpdated is the timestamp of the last cost computation.
	// +optional
	LastUpdated *metav1.Time `json:"lastUpdated,omitempty"`

	// conditions represent the current state of the CostProfile.
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="GPU Model",type=string,JSONPath=`.spec.hardware.gpuModel`
// +kubebuilder:printcolumn:name="GPUs",type=integer,JSONPath=`.spec.hardware.gpuCount`
// +kubebuilder:printcolumn:name="$/hr",type=number,JSONPath=`.status.hourlyCostUSD`,format=float
// +kubebuilder:printcolumn:name="Power (W)",type=number,JSONPath=`.status.currentPowerDrawWatts`,format=float
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`

// CostProfile declares the hardware economics for a node or pool of GPUs.
// InferCost uses this to compute the true cost of inference workloads running
// on the matched nodes.
type CostProfile struct {
	metav1.TypeMeta `json:",inline"`

	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// +required
	Spec CostProfileSpec `json:"spec"`

	// +optional
	Status CostProfileStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// CostProfileList contains a list of CostProfile
type CostProfileList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []CostProfile `json:"items"`
}

func init() {
	SchemeBuilder.Register(&CostProfile{}, &CostProfileList{})
}

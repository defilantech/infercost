<p align="center">
  <img src="docs/images/logo.svg" alt="InferCost" width="64" height="64">
</p>

<h1 align="center">InferCost</h1>

<p align="center"><strong>True cost intelligence for on-premises AI inference.</strong></p>

[![Tests](https://github.com/defilantech/infercost/actions/workflows/test.yml/badge.svg)](https://github.com/defilantech/infercost/actions/workflows/test.yml)
[![Lint](https://github.com/defilantech/infercost/actions/workflows/lint.yml/badge.svg)](https://github.com/defilantech/infercost/actions/workflows/lint.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/defilantech/infercost?v=1)](https://goreportcard.com/report/github.com/defilantech/infercost)
[![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](LICENSE)

InferCost is a Kubernetes-native platform that makes on-premises AI inference costs fully attributable, from GPU hardware amortization through electricity to per-request token economics. It bridges the gap between infrastructure cost tools and AI observability platforms, combining hardware economics with token-level attribution in a way that neither category covers alone.

**Website**: [infercost.ai](https://infercost.ai) | **License**: Apache 2.0

## The Problem

The AI inference ecosystem has two categories of cost tools, and a gap between them:

- **Infrastructure cost tools** track GPU-hours and resource allocation, but don't understand tokens, models, or inference workloads
- **AI observability platforms** track tokens and requests, but treat on-prem infrastructure as free ($0 cost)

Neither category answers the question enterprises actually need answered: *"What does it truly cost to run inference on our own hardware, and how does that compare to cloud APIs?"*

InferCost sits at the intersection, combining hardware economics with token-level attribution to compute true cost-per-token for on-prem inference.

## What InferCost Does

One controller pod. No external database to host. Ships with an embedded read-only web dashboard and plugs into infrastructure you already run.

```
token_cost = (GPU_amortization + facility + electricity x power_draw x PUE) / tokens_per_hour
  -> attributed per team (namespace) and per model
    -> compared against what OpenAI, Anthropic, or Google would charge
```

**Install**: `helm install infercost infercost/infercost` + apply one CostProfile describing your hardware.
**Time to value**: First cost data in under 5 minutes.

## Features

- **True cost-per-token**: Computed from hardware amortization, real-time GPU power draw (DCGM), and electricity rates
- **Cloud comparison**: Shows what the same tokens would cost on OpenAI, Anthropic, or Google, with verified pricing and honest results (including when cloud is cheaper)
- **Per-team attribution**: Costs broken down by Kubernetes namespace with zero configuration
- **Prometheus metrics**: 12 gauges scrapeable by any monitoring tool, not locked to Grafana
- **Built-in web dashboard**: Embedded read-only UI served at `/` on the API port (`8092`) with zero external dependencies
- **REST API**: Programmatic access to cost data for custom dashboards, bots, and integrations
- **CLI**: `infercost status`, `infercost compare`, `infercost budget`, `infercost export focus` for terminal analysis, budget monitoring, and FOCUS-compatible CSV export
- **FOCUS-compatible export**: Drop InferCost data into Kubecost, Cloudability, or any FOCUS-aware BI pipeline. See [docs/focus-export.md](docs/focus-export.md).
- **Pre-built Grafana dashboard**: Ships as JSON, auto-provisionable via sidecar
- **Durable sample history**: Optional local bbolt-backed store (`--data-dir`)
  keeps power samples across restarts and makes monthly reports exact rather
  than extrapolated; retention is configurable. See [docs/cost-model.md](docs/cost-model.md).
- **Multi-backend**: Scrapes llama.cpp and vLLM out of the box, selected per-pod via annotation

## Quick Start

### Prerequisites

- Kubernetes cluster with GPU workloads
- [DCGM Exporter](https://github.com/NVIDIA/dcgm-exporter) running (for GPU power metrics)
- Inference pods exposing Prometheus metrics (llama.cpp `--metrics`, vLLM `/metrics`)

### Install CRDs and Controller

```bash
# Install via Helm (recommended — installs CRDs and controller)
helm repo add infercost https://defilantech.github.io/infercost
helm install infercost infercost/infercost --namespace infercost-system --create-namespace

# Or install CRDs standalone
kubectl apply -f https://raw.githubusercontent.com/defilantech/infercost/main/config/crd/bases/finops.infercost.ai_costprofiles.yaml
kubectl apply -f https://raw.githubusercontent.com/defilantech/infercost/main/config/crd/bases/finops.infercost.ai_usagereports.yaml
kubectl apply -f https://raw.githubusercontent.com/defilantech/infercost/main/config/crd/bases/finops.infercost.ai_tokenbudgets.yaml
```

### Declare Your Hardware Economics

```yaml
# costprofile.yaml
apiVersion: finops.infercost.ai/v1alpha1
kind: CostProfile
metadata:
  name: my-gpu-cluster
spec:
  hardware:
    gpuModel: "NVIDIA H100 SXM5"
    gpuCount: 8
    purchasePriceUSD: 280000
    amortizationYears: 3
    maintenancePercentPerYear: 0.10
  electricity:
    ratePerKWh: 0.12
    pueFactor: 1.4
  nodeSelector:
    kubernetes.io/hostname: gpu-node-01
```

```bash
kubectl apply -f costprofile.yaml
```

> Don't want to write one from scratch? [`config/samples/costprofiles/`](config/samples/costprofiles/) ships ready-to-use manifests for H100, A100 80GB/40GB, L40S, A6000, RTX 4090/5090/5060 Ti, and Apple M2 Ultra — with pricing and amortization assumptions documented inline.

### See Your Costs

```bash
$ kubectl get costprofiles
NAME             GPU MODEL           GPUs   $/HR    POWER (W)   AGE
my-gpu-cluster   NVIDIA H100 SXM5    8      $1.24   2400W       5m
```

### CLI

```bash
$ infercost status

INFRASTRUCTURE COSTS
====================
PROFILE         GPU MODEL         GPUs  $/HOUR   AMORT    ELEC     POWER    AGE
my-gpu-cluster  NVIDIA H100 SXM5  8     $1.2400  $1.0700  $0.1700  2400W    5m

  my-gpu-cluster projected: $905/month, $10,862/year

INFERENCE MODELS
================
MODEL        NAMESPACE    INPUT TOKENS  OUTPUT TOKENS  TOKENS/SEC  STATUS
llama-70b    production   45.2M         12.8M          42.5        Active (3 req)

QUICK COMPARISON
================
  PROVIDER    MODEL              CLOUD COST   SAVINGS
  Anthropic   claude-opus-4-6    $832.00      $794 (95%)
  OpenAI      gpt-5.4            $523.00      $485 (93%)
  Google      gemini-2.5-pro     $312.00      $274 (88%)
```

### REST API

```bash
$ curl http://localhost:8092/api/v1/costs/current
{
  "profileName": "my-gpu-cluster",
  "gpuModel": "NVIDIA H100 SXM5",
  "hourlyCostUSD": 1.24,
  "powerDrawWatts": 2400,
  "monthlyProjectedUSD": 905.20
}

$ curl http://localhost:8092/api/v1/compare
{
  "comparisons": [...],
  "pricingSources": {
    "OpenAI": "https://developers.openai.com/api/docs/pricing",
    "Anthropic": "https://platform.claude.com/docs/en/about-claude/pricing"
  },
  "disclaimer": "Cloud pricing shown is list price..."
}
```

### Grafana Dashboard

Import the pre-built dashboard from `config/grafana/infercost-dashboard.json` or auto-provision via Grafana sidecar:

```bash
kubectl create configmap infercost-dashboard \
  --from-file=config/grafana/infercost-dashboard.json \
  -n monitoring
kubectl label configmap infercost-dashboard grafana_dashboard=1 -n monitoring
```

## Facility power headroom

CostProfiles can track how much of a facility's committed power allocation is still free. Set `spec.facility.committedKW` (optional, kilowatts) to declare the committed allocation; when it is omitted or nil there is no committed allocation and headroom reporting is suppressed entirely.

```yaml
spec:
  facility:
    committedKW: 30
    nodePowerSource:
      endpoint: "http://bmc-exporter.monitoring:9100"
      metricName: "redfish_node_power_watts"  # any single power metric works
    headroomThresholdPercent: 0.8
```

- `nodePowerSource.endpoint` is where whole-node power draw is scraped from; `metricName` is optional and defaults to `node_power_watts`. Example metric names across BMC/IPMI/Redfish/PDU exporters: `dcgm_power_usage_watts`, `ipmi_sensor_power_watts`, `redfish_node_power_watts`, `pdu_outlet_power_watts`.
- `headroomThresholdPercent` (0–1) defaults to `0.8` when `committedKW` is set but the threshold is unset. Once whole-node draw reaches `threshold × committedKW`, the `PowerHeadroomLow` condition is raised on the CostProfile (and clears when draw falls back below it).
- With no `nodePowerSource` configured, no headroom is reported: `status.powerHeadroomKW` stays null.

## Architecture

InferCost runs as a single controller pod. It reads from data sources you already have, computes costs, and writes results to multiple output channels.

**Data Sources** (inputs):

| Source | What it provides |
|--------|-----------------|
| DCGM Exporter | GPU power draw in watts (real-time) |
| llama.cpp / vLLM | Token counts per inference pod |
| CostProfile CRD | Hardware purchase price, amortization, facility charges, electricity rate |

**Per-pod backend selection**: InferCost looks at annotations on each inference pod to decide which /metrics parser to use. Default is llama.cpp for backwards compatibility.

| Annotation (or label) | Values | Default |
|----------------------|--------|---------|
| `infercost.ai/backend` | `llamacpp`, `vllm` | `llamacpp` |
| `infercost.ai/metrics-port` | any valid port | `8080` (llamacpp), `8000` (vllm) |

Example vLLM pod:

```yaml
metadata:
  annotations:
    infercost.ai/backend: vllm
  labels:
    inference.llmkube.dev/model: qwen3-coder-30b
```

**Controller Pipeline**: GPU Power Scraper → Token Counter → Cost Calculator → Attribution Engine → Cloud Comparator → Report Writer

**Outputs**:

| Output | Use case |
|--------|---------|
| Prometheus metrics | Any monitoring tool (Grafana, Datadog, New Relic, etc.) |
| REST API | Custom dashboards, bots, programmatic access |
| Grafana dashboard | Pre-built JSON, ships with the project |
| UsageReport CRDs | kubectl access, GitOps workflows |

## CRDs

| CRD | Purpose |
|-----|---------|
| **CostProfile** | Declares hardware economics for a node or pool: GPU model, purchase price, amortization period, electricity rate, PUE factor |
| **UsageReport** | Auto-populated cost reports with per-model and per-namespace breakdowns, plus cloud comparison data |
| **TokenBudget** | Per-namespace spend limits with alert thresholds and PrometheusRule generation |

## Roadmap

| Phase | Status | Capabilities |
|-------|--------|-------------|
| **Observe** | Live | Cost-per-token, GPU power tracking, efficiency metrics |
| **Report** | Live | Per-team/model attribution, cloud comparison, UsageReport CRDs |
| **Alert** | Live | Per-namespace budget thresholds and PrometheusRule alerts via TokenBudget |
| **Enforce** | Planned | Rate-limit over-budget teams, graceful model degradation |
| **Optimize** | Planned | Model switching recommendations, scale-down scheduling |
| **Comply** | Partial | FOCUS-compatible CSV export (live); audit log export for EU AI Act / SOC 2 (planned) |

## Cloud Pricing

InferCost ships with verified list prices for 9 models across OpenAI, Anthropic, and Google (last verified: 2026-12-17). Prices are configurable via `config/pricing/cloud-pricing.yaml`.

Cloud comparison is honest. When cloud is cheaper than on-prem, InferCost shows negative savings. This helps you make informed decisions about which workloads belong on-prem vs. cloud.

Sources: [openai.com/pricing](https://developers.openai.com/api/docs/pricing) | [platform.claude.com/pricing](https://platform.claude.com/docs/en/about-claude/pricing) | [ai.google.dev/pricing](https://ai.google.dev/gemini-api/docs/pricing)

## Standards Alignment

- **OpenTelemetry GenAI**: Metric naming follows `gen_ai.usage.*` semantic conventions
- **FOCUS Spec**: Compatible export format with `x-Infer*` extension columns for on-prem dimensions
- **OpenCost**: Designed to complement [OpenCost](https://www.opencost.io/) (infrastructure cost allocation + InferCost inference economics = full picture)
- **Kubernetes-native**: CRDs, controller-runtime, Kubebuilder scaffolding

## Development

```bash
make manifests       # Generate CRDs, RBAC
make generate        # Generate DeepCopy methods
make build           # Build controller + CLI
make test            # Unit tests (envtest)
make lint            # golangci-lint
```

See [CONTRIBUTING.md](CONTRIBUTING.md) for development setup, coding standards, and PR process.

## Companion Project

InferCost works with any Kubernetes inference stack. It has first-class integration with [LLMKube](https://github.com/defilantech/llmkube), a Kubernetes operator for deploying and managing local LLM inference with llama.cpp.

## License

Apache License 2.0. See [LICENSE](LICENSE).

## Contributing

Contributions are welcome. Please read [CONTRIBUTING.md](CONTRIBUTING.md) and sign off your commits (`git commit -s`) per the [Developer Certificate of Origin](https://developercertificate.org/).

# Changelog

## [0.8.0](https://github.com/defilantech/infercost/compare/v0.7.0...v0.8.0) (2026-12-20)


### Features

* **api:** add power headroom types to CostProfile API ([#127](https://github.com/defilantech/infercost/issues/127)) ([aa03117](https://github.com/defilantech/infercost/commit/aa03117ef3502f31173d9c68fa8872813b192cab))
* **controller:** compute node power headroom against facility committed kW ([#131](https://github.com/defilantech/infercost/issues/131)) ([d40fcd3](https://github.com/defilantech/infercost/commit/d40fcd34afc4e320ba2facd0386ec03fc8004a04))
* **metrics:** add node power draw and headroom gauges ([#129](https://github.com/defilantech/infercost/issues/129)) ([e61f446](https://github.com/defilantech/infercost/commit/e61f44627372be9c007cd63afedabcafa24e4deb))
* **scraper:** add node-level power scraper ([#128](https://github.com/defilantech/infercost/issues/128)) ([56a3daa](https://github.com/defilantech/infercost/commit/56a3daa2b61bacc6cbe217f8f592368d86a77ee1))


### Bug Fixes

* **controller:** drop constant condType param from findCondition test helper ([#134](https://github.com/defilantech/infercost/issues/134)) ([51056aa](https://github.com/defilantech/infercost/commit/51056aa64e00c0b84dd7032f59ac506c39c807ea))


### Documentation

* **readme:** document facility power headroom ([#133](https://github.com/defilantech/infercost/issues/133)) ([e460043](https://github.com/defilantech/infercost/commit/e4600436c43e70c75af38ec482c07c0fa81ff4db))
* **repo:** add AGENTS.md and PR conventions check workflow ([#132](https://github.com/defilantech/infercost/issues/132)) ([8e00e0e](https://github.com/defilantech/infercost/commit/8e00e0ea11a96a43bfd409c6f0718c22357e3122))

## [0.7.0](https://github.com/defilantech/infercost/compare/v0.6.0...v0.7.0) (2026-12-17)


### Features

* **ci:** add cloud-pricing freshness validation and refresh catalog ([#123](https://github.com/defilantech/infercost/issues/123)) ([c2d0c74](https://github.com/defilantech/infercost/commit/c2d0c7459af06d71247362226c384dcc00caf212)), refs [#84](https://github.com/defilantech/infercost/issues/84)
* model fixed facility costs in CostProfile ([#107](https://github.com/defilantech/infercost/issues/107)) ([f9d5d40](https://github.com/defilantech/infercost/commit/f9d5d401f377327d5a33fb83459d9a0b08445f48))
* **ui:** embed read-only web dashboard as default surface ([#124](https://github.com/defilantech/infercost/issues/124)) ([9627941](https://github.com/defilantech/infercost/commit/9627941ff45ba32e8366fb1b172ecc12e6432eb9)), refs [#82](https://github.com/defilantech/infercost/issues/82)


### Bug Fixes

* **chart:** complete the controller RBAC (tokenbudgets, leader-election Role) ([#117](https://github.com/defilantech/infercost/issues/117)) ([b8dd219](https://github.com/defilantech/infercost/commit/b8dd21967a0167841b7ec4b6c7bee78153088aca))
* **chart:** make a persistent sampleStore usable (fsGroup + Recreate strategy) ([#118](https://github.com/defilantech/infercost/issues/118)) ([ca454b2](https://github.com/defilantech/infercost/commit/ca454b281a19e8d6ecd90ff47bcb70f2e994694f))
* project a month at 8760/12 hours so facility charges round-trip ([#111](https://github.com/defilantech/infercost/issues/111)) ([9152e36](https://github.com/defilantech/infercost/commit/9152e36b920af29cf071e0e2b89775a4df433bf9)), refs [#110](https://github.com/defilantech/infercost/issues/110)


### Documentation

* align README roadmap/quickstart and harden .gitignore ([#122](https://github.com/defilantech/infercost/issues/122)) ([bd54794](https://github.com/defilantech/infercost/commit/bd5479462c970dbef6f33735f129a297a63c1d53)), refs [#83](https://github.com/defilantech/infercost/issues/83)

## [0.6.0](https://github.com/defilantech/infercost/compare/v0.5.0...v0.6.0) (2026-10-02)


### Features

* persist power samples to a bbolt-backed store for durable history ([#86](https://github.com/defilantech/infercost/issues/86)) ([db901cd](https://github.com/defilantech/infercost/commit/db901cdad2b3cd5e7156ba0d48243f04aaf5c232))


### Bug Fixes

* make durable sample tests deterministic ([#88](https://github.com/defilantech/infercost/issues/88)) ([61553d6](https://github.com/defilantech/infercost/commit/61553d66f0c455f8c6ecdb7c976f52ce76f9365b))

## [0.5.0](https://github.com/defilantech/infercost/compare/v0.4.0...v0.5.0) (2026-06-04)


### Features

* **cost-model:** break-even tokens-per-day per cloud provider (closes [#39](https://github.com/defilantech/infercost/issues/39)) ([#67](https://github.com/defilantech/infercost/issues/67)) ([578d563](https://github.com/defilantech/infercost/commit/578d563a14206fe3f702a1cc7447fae38c1bf7b9))
* **usagereport:** utilization-aware status message framing (closes [#41](https://github.com/defilantech/infercost/issues/41)) ([#68](https://github.com/defilantech/infercost/issues/68)) ([6e89290](https://github.com/defilantech/infercost/commit/6e8929058b20f57945441864fc9f8c9da249b308))

## [0.4.0](https://github.com/defilantech/infercost/compare/v0.3.0...v0.4.0) (2026-05-09)


### Features

* **samples:** add NVIDIA B200 HGX CostProfile (datacenter Blackwell) ([#55](https://github.com/defilantech/infercost/issues/55)) ([be3c6a0](https://github.com/defilantech/infercost/commit/be3c6a02163962ba77ec48509a1622299547b148))


### Bug Fixes

* **chart:** bundle TokenBudget CRD + sync stale chart CRDs to source (closes [#36](https://github.com/defilantech/infercost/issues/36)) ([#54](https://github.com/defilantech/infercost/issues/54)) ([1a7afd8](https://github.com/defilantech/infercost/commit/1a7afd8acd106744a2bd6c3bb9697bb32faa8e0d))
* **scraper:** infer backend from inference.llmkube.dev/runtime label as fallback (closes [#45](https://github.com/defilantech/infercost/issues/45)) ([#56](https://github.com/defilantech/infercost/issues/56)) ([6bc8906](https://github.com/defilantech/infercost/commit/6bc890650fbccdc7c3ce85598013002213fb97bc))

## [0.3.0](https://github.com/defilantech/infercost/compare/v0.2.1...v0.3.0) (2026-04-26)


### Features

* add Apple Silicon (Metal) power collector for $/MTok on M-series Macs ([#47](https://github.com/defilantech/infercost/issues/47)) ([422a4f0](https://github.com/defilantech/infercost/commit/422a4f092f9b3ccb0f80c987535ca2d3bd928ea5))
* expose utilizationPercent + active/total hours on UsageReport ([#40](https://github.com/defilantech/infercost/issues/40)) ([#42](https://github.com/defilantech/infercost/issues/42)) ([852a926](https://github.com/defilantech/infercost/commit/852a9261f43543b210cba85d1eafd3d8af20bc20))
* marginalCostPerMillionTokens from DCGM-sampled energy ([#38](https://github.com/defilantech/infercost/issues/38)) ([#43](https://github.com/defilantech/infercost/issues/43)) ([f7e6236](https://github.com/defilantech/infercost/commit/f7e62363697eb389c0c6c782f4116b39ca662749))

## [0.2.1](https://github.com/defilantech/infercost/compare/v0.2.0...v0.2.1) (2026-04-21)


### Bug Fixes

* bump Chart.yaml to 0.2.0 and wire release-please to maintain it ([#34](https://github.com/defilantech/infercost/issues/34)) ([59e9de0](https://github.com/defilantech/infercost/commit/59e9de091ab718ea7e2e3decb424726f7c0a6a3e))

## [0.2.0](https://github.com/defilantech/infercost/compare/v0.1.0...v0.2.0) (2026-04-21)


### Features

* add team attribution, budget tracking, and alerting (M2) ([#17](https://github.com/defilantech/infercost/issues/17)) ([c475fa9](https://github.com/defilantech/infercost/commit/c475fa970d1b3a9fe65e8ab898a97e63100f9263))
* add vLLM scraper with per-pod backend selection ([#26](https://github.com/defilantech/infercost/issues/26)) ([30be439](https://github.com/defilantech/infercost/commit/30be439e144ae9038373bd4a10f9592a08d04902))
* FOCUS-compatible CSV export for UsageReport data ([#31](https://github.com/defilantech/infercost/issues/31)) ([277423c](https://github.com/defilantech/infercost/commit/277423c922964c425cb1ddce75d32d9a60fa241a))
* ship PodMonitor template for automatic Prometheus discovery ([#24](https://github.com/defilantech/infercost/issues/24)) ([57e8eb8](https://github.com/defilantech/infercost/commit/57e8eb8733dd494549820ce2c1d1582fef46746f)), closes [#18](https://github.com/defilantech/infercost/issues/18)
* surface DCGMReachable status condition on CostProfile ([#28](https://github.com/defilantech/infercost/issues/28)) ([f44b538](https://github.com/defilantech/infercost/commit/f44b5388cd1a4c2a202d6c1052b09d7ce2fcdaf1))
* unify cloud pricing on canonical YAML with refresh workflow ([#29](https://github.com/defilantech/infercost/issues/29)) ([aed344a](https://github.com/defilantech/infercost/commit/aed344afa083fcb9462f385c1b5d683b28353910))


### Bug Fixes

* bust Go Report Card badge cache ([38ee787](https://github.com/defilantech/infercost/commit/38ee7873ec0679910f71fd199964e08e86256a45))
* stop UsageReport reconcile hot-loop on status updates ([#25](https://github.com/defilantech/infercost/issues/25)) ([98ee49e](https://github.com/defilantech/infercost/commit/98ee49e9b21f14d359308913d1671194d57a79d8))


### Documentation

* add CostProfile sample library for common GPUs ([#27](https://github.com/defilantech/infercost/issues/27)) ([8d9418d](https://github.com/defilantech/infercost/commit/8d9418de456696df488740d5545171e3107ad788))
* batch-fill missing godoc comments ([#32](https://github.com/defilantech/infercost/issues/32)) ([b92b57b](https://github.com/defilantech/infercost/commit/b92b57bf5dc51dc8a49a7ff0f0e7e52cf720948c))
* write launch runbooks (CNCF, OpenCost, HN/Reddit, FinOps) — not executed yet ([#30](https://github.com/defilantech/infercost/issues/30)) ([4525822](https://github.com/defilantech/infercost/commit/45258220db37449baaf7962da581f4c80466c2c5))

## [0.1.0](https://github.com/defilantech/infercost/compare/v0.0.1...v0.1.0) (2026-03-22)


### Features

* add Helm chart for InferCost deployment ([3502b88](https://github.com/defilantech/infercost/commit/3502b8807d28c8b72f7b55e611522a7df6d790c4))


### Bug Fixes

* add OCI labels to Dockerfiles for GHCR repo linking ([e78f18d](https://github.com/defilantech/infercost/commit/e78f18d4a106053485794614f009f6d15d10f123))


### Documentation

* add logo to README ([b9b40a8](https://github.com/defilantech/infercost/commit/b9b40a89d7e563a5b301df4fd26c0b92278de1ed))

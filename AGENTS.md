# AGENTS.md

InferCost is a Kubernetes operator and CLI for tracking, attributing, and
optimizing on-premises AI inference costs. Go 1.26, built with
controller-runtime / Kubebuilder.

This file is the source of truth for the engineering and PR conventions that
agents and contributors share. See [CONTRIBUTING.md](CONTRIBUTING.md) for full
onboarding details.

## Commands

| Task | Command |
|---|---|
| Build manager and CLI | `make build` |
| Unit tests (envtest) | `make test` |
| Format | `make fmt` |
| Vet | `make vet` |
| Lint (`golangci-lint` + `logcheck`) | `make lint` |
| Verify linter config | `make lint-config` |
| Regenerate CRDs / RBAC / webhooks | `make manifests` |
| Regenerate DeepCopy methods | `make generate` |
| Sync CRDs into Helm chart | `make chart-crds` |
| Sync cloud pricing data | `make sync-pricing` |
| Check pricing freshness | `make check-pricing-freshness` |

## Definition of done

1. `make fmt`, `make vet`, `make lint`, and `make test` pass.
2. If CRD types in `api/v1alpha1/` changed, run `make generate`, `make manifests`,
   and `make chart-crds` and commit the regenerated output (`git status` clean).
3. Every behavior change includes a regression test that fails without the
   production edit and passes with it.
4. No hand-edited generated files (`zz_generated.*`, `config/crd/bases/*`,
   `charts/infercost/templates/crds/*`).

## Code style

- Idiomatic Go: `gofmt`, wrapped errors (`fmt.Errorf("...: %w", err)`),
  table-driven tests.
- New Go files carry the Apache 2.0 header from `hack/boilerplate.go.txt`.
- Include units in variable and metric names (e.g. `powerDrawWatts`,
  `costPerHourUSD`, `committedKW`) and use `float64` for monetary and power
  calculations.
- Watch for `revive` (no import shadowing) and `unparam` (no always-constant
  test helper arguments); CI runs custom `golangci-lint` with `logcheck`.

## Commits

Use conventional commit prefixes so Release Please generates accurate
changelogs and version bumps:

| Prefix | Use for | Version bump |
|---|---|---|
| `feat:` | New features, CRD fields, CLI commands | minor |
| `fix:` | Bug fixes, correctness improvements | patch |
| `docs:` | Documentation only | patch |
| `chore:` | Dependencies, CI, tooling | none |
| `test:` | Test-only changes | none |
| `refactor:` | Refactor without behavior change | none |

- Human contributors sign off commits with `git commit -s` (DCO).
- Bot-authored commits (`defilan-agent[bot]`) carry no `Signed-off-by`,
  `Co-Authored-By`, or tool-attribution trailers; disclose AI assistance in the
  PR description (`Assisted-by: ...`).

## Pull request submissions

Every PR (human or agent-authored) must follow
[.github/PULL_REQUEST_TEMPLATE.md](.github/PULL_REQUEST_TEMPLATE.md):

1. **Conventional PR title:** Start with `feat:`, `fix:`, `docs:`, `chore:`,
   `test:`, `refactor:`, or `perf:` (with optional scope, e.g.
   `feat(controller): compute node power headroom`).
2. **Filled template sections (no leftover HTML comments):**
   - `## What` — concrete summary of changed files and behavior.
   - `## Why` — motivation and issue link (`Fixes #<N>` when closing the issue,
     or `Refs #<N>` for a multi-PR story that should not close the issue yet).
   - `## How` — key implementation choices, edge cases, and verification run.
   - `## Checklist` — only check boxes that were actually verified.
3. **No claims unsupported by the diff or test output.**

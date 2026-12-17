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

package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestRun_FreshAndSynced(t *testing.T) {
	dir := t.TempDir()
	yaml := []byte(`lastVerified: 2026-12-10
sources:
  OpenAI: https://developers.openai.com/api/docs/pricing
providers:
  - provider: OpenAI
    models:
      - model: gpt-5.4
        inputPerMillion: 2.50
        outputPerMillion: 15.00
`)
	canonical := filepath.Join(dir, "canonical.yaml")
	embedded := filepath.Join(dir, "embedded.yaml")
	chart := filepath.Join(dir, "chart.yaml")
	for _, p := range []string{canonical, embedded, chart} {
		if err := os.WriteFile(p, yaml, 0o600); err != nil {
			t.Fatal(err)
		}
	}

	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	if err := run(canonical, embedded, chart, 30, now); err != nil {
		t.Fatalf("expected success, got: %v", err)
	}
}

func TestRun_FailsWhenStale(t *testing.T) {
	dir := t.TempDir()
	yaml := []byte(`lastVerified: 2026-10-01
sources:
  OpenAI: https://developers.openai.com/api/docs/pricing
providers:
  - provider: OpenAI
    models:
      - model: gpt-5.4
        inputPerMillion: 2.50
        outputPerMillion: 15.00
`)
	canonical := filepath.Join(dir, "canonical.yaml")
	if err := os.WriteFile(canonical, yaml, 0o600); err != nil {
		t.Fatal(err)
	}

	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	if err := run(canonical, "", "", 30, now); err == nil {
		t.Fatal("expected stale catalog error, got nil")
	}
}

func TestRun_FailsOnDrift(t *testing.T) {
	dir := t.TempDir()
	canonicalYAML := []byte(`lastVerified: 2026-12-17
sources:
  OpenAI: https://developers.openai.com/api/docs/pricing
providers:
  - provider: OpenAI
    models:
      - model: gpt-5.4
        inputPerMillion: 2.50
        outputPerMillion: 15.00
`)
	driftedYAML := append([]byte("# drifted\n"), canonicalYAML...)
	canonical := filepath.Join(dir, "canonical.yaml")
	embedded := filepath.Join(dir, "embedded.yaml")
	if err := os.WriteFile(canonical, canonicalYAML, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(embedded, driftedYAML, 0o600); err != nil {
		t.Fatal(err)
	}

	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	if err := run(canonical, embedded, "", 30, now); err == nil {
		t.Fatal("expected drift error, got nil")
	}
}

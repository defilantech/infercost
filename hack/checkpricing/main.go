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

// Command checkpricing validates the canonical cloud pricing catalog's schema,
// freshness (lastVerified <= max-age-days), and byte-level sync with the
// embedded Go copy and the Helm chart copy.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/defilantech/infercost/internal/calculator"
)

func main() {
	canonicalPath := flag.String("file", "config/pricing/cloud-pricing.yaml", "path to canonical cloud-pricing.yaml")
	embeddedPath := flag.String(
		"embedded",
		"internal/calculator/bundled-cloud-pricing.yaml",
		"path to embedded pricing copy",
	)
	chartPath := flag.String("chart", "charts/infercost/pricing/cloud-pricing.yaml", "path to Helm chart pricing copy")
	maxAgeDays := flag.Int("max-age-days", 30, "maximum allowed age in days for lastVerified")
	flag.Parse()

	if err := run(*canonicalPath, *embeddedPath, *chartPath, *maxAgeDays, time.Now()); err != nil {
		fmt.Fprintf(os.Stderr, "pricing validation failed: %v\n", err)
		os.Exit(1)
	}
}

func run(canonicalPath, embeddedPath, chartPath string, maxAgeDays int, now time.Time) error {
	catalog, err := calculator.LoadCloudPricingFile(canonicalPath)
	if err != nil {
		return err
	}

	maxAge := time.Duration(maxAgeDays) * 24 * time.Hour
	if err := catalog.CheckFreshness(now, maxAge); err != nil {
		return err
	}

	canonicalBytes, err := os.ReadFile(canonicalPath)
	if err != nil {
		return fmt.Errorf("reading %s: %w", canonicalPath, err)
	}

	for _, copyPath := range []string{embeddedPath, chartPath} {
		if copyPath == "" {
			continue
		}
		copyBytes, err := os.ReadFile(copyPath)
		if err != nil {
			return fmt.Errorf("reading %s: %w", copyPath, err)
		}
		if !bytes.Equal(canonicalBytes, copyBytes) {
			return fmt.Errorf("%s has drifted from %s — run 'make sync-pricing'", copyPath, canonicalPath)
		}
	}

	fmt.Printf("OK: %s is valid, synced, and fresh (lastVerified=%s, maxAge=%dd, providers=%d)\n",
		canonicalPath, catalog.LastVerified, maxAgeDays, len(catalog.Providers))
	return nil
}

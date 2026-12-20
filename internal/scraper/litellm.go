package scraper

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
)

const (
	// LiteLLMInputTokensMetric is the cumulative input (prompt) token counter
	// exposed by LiteLLM's /metrics endpoint.
	LiteLLMInputTokensMetric = "litellm_input_tokens_metric"
	// LiteLLMOutputTokensMetric is the cumulative output (completion) token
	// counter exposed by LiteLLM's /metrics endpoint.
	LiteLLMOutputTokensMetric = "litellm_output_tokens_metric"
	// LiteLLMTotalTokensMetric is the cumulative total token counter exposed
	// by LiteLLM's /metrics endpoint.
	LiteLLMTotalTokensMetric = "litellm_total_tokens_metric"
	// LiteLLMSpendMetric is the cumulative spend counter exposed by LiteLLM's
	// /metrics endpoint.
	LiteLLMSpendMetric = "litellm_spend_metric"
)

// LiteLLMUserUsage is per-user inference usage scraped from a LiteLLM proxy.
type LiteLLMUserUsage struct {
	// User is the caller identity (user label, falling back to api_key_alias
	// then end_user). Raw-key-looking values are sanitized before storage.
	User string
	// APIKeyAlias is the api_key_alias label, sanitized if it looks like a raw key.
	APIKeyAlias string
	// Model is the "model" label (empty string if absent).
	Model string
	// Provider is the "litellm_provider" label (empty string if absent).
	Provider string
	// InputTokens is the summed input token counter for this group.
	InputTokens float64
	// OutputTokens is the summed output token counter for this group.
	OutputTokens float64
	// TotalTokens is the summed total token counter for this group.
	TotalTokens float64
	// SpendUSD is the summed spend counter for this group.
	SpendUSD float64
}

// ScrapeLiteLLM fetches per-user usage metrics from a LiteLLM proxy /metrics
// endpoint.
//
// LiteLLM labels its metrics with user / api_key_alias / end_user / model /
// litellm_provider labels; the scraper aggregates cumulative counters per
// (user, model, provider) triple so the result reflects one entry per distinct
// caller-model pair. The user identity falls back from the user label to
// api_key_alias to end_user, and finally to "unknown" when all three are
// empty. Raw-key-looking identifiers are sanitized (see
// sanitizeLiteLLMIdentifier) so secrets never leave the scraper; the scraper
// performs no logging.
func ScrapeLiteLLM(ctx context.Context, client *Client, endpoint string) ([]LiteLLMUserUsage, error) {
	samples, err := client.Scrape(ctx, endpoint)
	if err != nil {
		return nil, fmt.Errorf("scraping litellm: %w", err)
	}

	type groupKey struct {
		user     string
		model    string
		provider string
	}
	groups := map[groupKey]*LiteLLMUserUsage{}
	order := []groupKey{}

	add := func(metric string, apply func(u *LiteLLMUserUsage, v float64)) {
		for _, s := range FilterByName(samples, metric) {
			user := litellmUserLabel(s.Labels)
			model := s.Labels["model"]
			provider := s.Labels["litellm_provider"]
			key := groupKey{
				user:     sanitizeLiteLLMIdentifier(user),
				model:    model,
				provider: provider,
			}
			u, ok := groups[key]
			if !ok {
				u = &LiteLLMUserUsage{
					User:        key.user,
					APIKeyAlias: sanitizeLiteLLMIdentifier(s.Labels["api_key_alias"]),
					Model:       model,
					Provider:    provider,
				}
				groups[key] = u
				order = append(order, key)
			}
			apply(u, s.Value)
		}
	}

	add(LiteLLMInputTokensMetric, func(u *LiteLLMUserUsage, v float64) { u.InputTokens += v })
	add(LiteLLMOutputTokensMetric, func(u *LiteLLMUserUsage, v float64) { u.OutputTokens += v })
	add(LiteLLMTotalTokensMetric, func(u *LiteLLMUserUsage, v float64) { u.TotalTokens += v })
	add(LiteLLMSpendMetric, func(u *LiteLLMUserUsage, v float64) { u.SpendUSD += v })

	result := make([]LiteLLMUserUsage, 0, len(order))
	for _, key := range order {
		result = append(result, *groups[key])
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].User != result[j].User {
			return result[i].User < result[j].User
		}
		return result[i].Model < result[j].Model
	})
	return result, nil
}

// litellmUserLabel resolves the caller identity from the user label, falling
// back to api_key_alias then end_user, and finally to "unknown".
func litellmUserLabel(labels map[string]string) string {
	for _, name := range []string{"user", "api_key_alias", "end_user"} {
		if v := labels[name]; v != "" {
			return v
		}
	}
	return "unknown"
}

// sanitizeLiteLLMIdentifier redacts raw-key-looking identifiers. Values of 16
// characters or more are treated as raw keys and replaced with the first 8
// characters plus a short sha256-derived suffix, preserving enough prefix for
// correlation without exposing the secret. Shorter values are returned
// unchanged.
func sanitizeLiteLLMIdentifier(s string) string {
	if len(s) < 16 {
		return s
	}
	sum := sha256.Sum256([]byte(s))
	return s[:8] + "-" + hex.EncodeToString(sum[:])[:8]
}

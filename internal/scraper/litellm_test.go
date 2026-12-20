package scraper

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// litellmMetricsText is a representative LiteLLM /metrics response with
// per-user, per-model labels. Counters include input/output/total tokens and
// spend; two users each call two models, and one user has two label sets for
// the same model that must be summed.
const litellmMetricsText = `# HELP litellm_input_tokens_metric Total input tokens.
# TYPE litellm_input_tokens_metric counter
litellm_input_tokens_metric{model="gpt-4o",litellm_provider="openai",user="alice"} 12000
litellm_input_tokens_metric{model="gpt-4o",litellm_provider="openai",user="bob"} 8000
litellm_input_tokens_metric{model="llama-3-70b",litellm_provider="vertex_ai",user="alice"} 3000
litellm_input_tokens_metric{model="llama-3-70b",litellm_provider="vertex_ai",user="alice"} 2000
# HELP litellm_output_tokens_metric Total output tokens.
# TYPE litellm_output_tokens_metric counter
litellm_output_tokens_metric{model="gpt-4o",litellm_provider="openai",user="alice"} 4000
litellm_output_tokens_metric{model="gpt-4o",litellm_provider="openai",user="bob"} 1500
litellm_output_tokens_metric{model="llama-3-70b",litellm_provider="vertex_ai",user="alice"} 900
litellm_output_tokens_metric{model="llama-3-70b",litellm_provider="vertex_ai",user="alice"} 600
# HELP litellm_total_tokens_metric Total tokens.
# TYPE litellm_total_tokens_metric counter
litellm_total_tokens_metric{model="gpt-4o",litellm_provider="openai",user="alice"} 16000
litellm_total_tokens_metric{model="gpt-4o",litellm_provider="openai",user="bob"} 9500
litellm_total_tokens_metric{model="llama-3-70b",litellm_provider="vertex_ai",user="alice"} 3900
litellm_total_tokens_metric{model="llama-3-70b",litellm_provider="vertex_ai",user="alice"} 2600
# HELP litellm_spend_metric Total spend in USD.
# TYPE litellm_spend_metric counter
litellm_spend_metric{model="gpt-4o",litellm_provider="openai",user="alice"} 0.48
litellm_spend_metric{model="gpt-4o",litellm_provider="openai",user="bob"} 0.24
litellm_spend_metric{model="llama-3-70b",litellm_provider="vertex_ai",user="alice"} 0.05
litellm_spend_metric{model="llama-3-70b",litellm_provider="vertex_ai",user="alice"} 0.03
# HELP go_goroutines Number of goroutines that currently exist.
# TYPE go_goroutines gauge
go_goroutines 37
`

const (
	testUserAlice          = "alice"
	testUserCharlie        = "charlie"
	testAliasTeamAnalytics = "team-analytics"
	testUserUnknown        = "unknown"
)

func newLiteLLMTestServer(t *testing.T, body string) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	return server
}

// TestScrapeLiteLLM covers the happy path: multiple users and models are
// grouped into one entry per (user, model, provider) triple, counters are
// summed within each group, and results are sorted by User then Model.
func TestScrapeLiteLLM(t *testing.T) {
	server := newLiteLLMTestServer(t, litellmMetricsText)

	client := NewClient(5 * time.Second)
	usage, err := ScrapeLiteLLM(context.Background(), client, server.URL)
	if err != nil {
		t.Fatalf("ScrapeLiteLLM returned error: %v", err)
	}

	if len(usage) != 3 {
		t.Fatalf("got %d entries, want 3 (alice/gpt-4o, alice/llama-3-70b, bob/gpt-4o): %+v", len(usage), usage)
	}

	// Sorted by User then Model.
	want := []LiteLLMUserUsage{
		{User: testUserAlice, Model: "gpt-4o", Provider: "openai", InputTokens: 12000, OutputTokens: 4000, TotalTokens: 16000, SpendUSD: 0.48},
		{User: testUserAlice, Model: "llama-3-70b", Provider: "vertex_ai", InputTokens: 5000, OutputTokens: 1500, TotalTokens: 6500, SpendUSD: 0.08},
		{User: "bob", Model: "gpt-4o", Provider: "openai", InputTokens: 8000, OutputTokens: 1500, TotalTokens: 9500, SpendUSD: 0.24},
	}
	for i, w := range want {
		got := usage[i]
		if got.User != w.User || got.Model != w.Model || got.Provider != w.Provider {
			t.Errorf("entry %d = (%q, %q, %q), want (%q, %q, %q)", i, got.User, got.Model, got.Provider, w.User, w.Model, w.Provider)
		}
		if got.InputTokens != w.InputTokens {
			t.Errorf("entry %d InputTokens = %v, want %v", i, got.InputTokens, w.InputTokens)
		}
		if got.OutputTokens != w.OutputTokens {
			t.Errorf("entry %d OutputTokens = %v, want %v", i, got.OutputTokens, w.OutputTokens)
		}
		if got.TotalTokens != w.TotalTokens {
			t.Errorf("entry %d TotalTokens = %v, want %v", i, got.TotalTokens, w.TotalTokens)
		}
		if got.SpendUSD != w.SpendUSD {
			t.Errorf("entry %d SpendUSD = %v, want %v", i, got.SpendUSD, w.SpendUSD)
		}
	}
}

// TestScrapeLiteLLM_MissingLabels verifies the identity fallback chain:
// user -> api_key_alias -> end_user -> testUserUnknown.
func TestScrapeLiteLLM_MissingLabels(t *testing.T) {
	body := `# HELP litellm_input_tokens_metric Total input tokens.
# TYPE litellm_input_tokens_metric counter
litellm_input_tokens_metric{api_key_alias="team-analytics"} 500
litellm_input_tokens_metric{end_user="charlie"} 700
litellm_input_tokens_metric{} 900
# HELP litellm_output_tokens_metric Total output tokens.
# TYPE litellm_output_tokens_metric counter
litellm_output_tokens_metric{api_key_alias="team-analytics"} 100
litellm_output_tokens_metric{end_user="charlie"} 200
litellm_output_tokens_metric{} 300
`
	server := newLiteLLMTestServer(t, body)

	client := NewClient(5 * time.Second)
	usage, err := ScrapeLiteLLM(context.Background(), client, server.URL)
	if err != nil {
		t.Fatalf("ScrapeLiteLLM returned error: %v", err)
	}

	if len(usage) != 3 {
		t.Fatalf("got %d entries, want 3: %+v", len(usage), usage)
	}

	// Sorted lexicographically by User: "charlie" < testAliasTeamAnalytics < testUserUnknown.
	wantUsers := []string{testUserCharlie, testAliasTeamAnalytics, testUserUnknown}
	wantInput := map[string]float64{testUserCharlie: 700, testAliasTeamAnalytics: 500, testUserUnknown: 900}
	wantOutput := map[string]float64{testUserCharlie: 200, testAliasTeamAnalytics: 100, testUserUnknown: 300}
	for i, u := range usage {
		if u.User != wantUsers[i] {
			t.Errorf("entry %d User = %q, want %q", i, u.User, wantUsers[i])
		}
		if u.InputTokens != wantInput[u.User] {
			t.Errorf("entry %d InputTokens = %v, want %v", i, u.InputTokens, wantInput[u.User])
		}
		if u.OutputTokens != wantOutput[u.User] {
			t.Errorf("entry %d OutputTokens = %v, want %v", i, u.OutputTokens, wantOutput[u.User])
		}
	}

	// The api_key_alias fallback entry keeps its alias populated.
	for _, u := range usage {
		if u.User == testAliasTeamAnalytics && u.APIKeyAlias != testAliasTeamAnalytics {
			t.Errorf("api_key_alias fallback entry has APIKeyAlias = %q, want %q", u.APIKeyAlias, testAliasTeamAnalytics)
		}
	}
}

// TestScrapeLiteLLM_RawKeySanitized verifies that raw-key-looking identifiers
// (>= 16 chars) are redacted: the raw substring must not appear anywhere in
// the returned entries, and the sanitized form has the 8-char + "-" + 8-hex
// shape.
func TestScrapeLiteLLM_RawKeySanitized(t *testing.T) {
	rawKey := "sk-1234567890abcdefabcdef" // 28 chars, raw-key-looking
	body := `# HELP litellm_input_tokens_metric Total input tokens.
# TYPE litellm_input_tokens_metric counter
litellm_input_tokens_metric{user="` + rawKey + `",api_key_alias="` + rawKey + `",model="gpt-4o"} 42
`
	server := newLiteLLMTestServer(t, body)

	client := NewClient(5 * time.Second)
	usage, err := ScrapeLiteLLM(context.Background(), client, server.URL)
	if err != nil {
		t.Fatalf("ScrapeLiteLLM returned error: %v", err)
	}
	if len(usage) != 1 {
		t.Fatalf("got %d entries, want 1: %+v", len(usage), usage)
	}

	got := usage[0]
	for field, value := range map[string]string{"User": got.User, "APIKeyAlias": got.APIKeyAlias} {
		if strings.Contains(value, rawKey) {
			t.Errorf("%s contains raw key %q: %q", field, rawKey, value)
		}
	}

	// Sanitized shape: first 8 chars + "-" + 8 lowercase hex chars.
	for field, value := range map[string]string{"User": got.User, "APIKeyAlias": got.APIKeyAlias} {
		if len(value) != 8+1+8 {
			t.Errorf("%s = %q, want 17-char sanitized form (8 + '-' + 8 hex)", field, value)
			continue
		}
		if value[:8] != rawKey[:8] || value[8] != '-' {
			t.Errorf("%s = %q, want prefix %q + '-'", field, value, rawKey[:8])
		}
		suffix := value[9:]
		for _, c := range suffix {
			isHex := (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')
			if !isHex {
				t.Errorf("%s suffix = %q, want 8 lowercase hex chars", field, suffix)
				break
			}
		}
	}

	// Short identifiers are left unchanged.
	if sanitizeLiteLLMIdentifier(testUserAlice) != testUserAlice {
		t.Errorf("sanitizeLiteLLMIdentifier(%q) = %q, want %q", testUserAlice, sanitizeLiteLLMIdentifier(testUserAlice), testUserAlice)
	}
}

// TestScrapeLiteLLM_UnreachableEndpoint verifies a scrape failure is returned
// as a non-nil error wrapped with the "scraping litellm:" prefix.
func TestScrapeLiteLLM_UnreachableEndpoint(t *testing.T) {
	server := newLiteLLMTestServer(t, litellmMetricsText)
	url := server.URL
	server.Close() // close before scraping so the endpoint is unreachable

	client := NewClient(5 * time.Second)
	usage, err := ScrapeLiteLLM(context.Background(), client, url)
	if err == nil {
		t.Fatalf("expected error for unreachable endpoint, got usage %+v", usage)
	}
	if usage != nil {
		t.Errorf("expected nil usage on error, got %+v", usage)
	}
	if !strings.Contains(err.Error(), "scraping litellm:") {
		t.Errorf("error = %q, want it wrapped with %q", err.Error(), "scraping litellm:")
	}
}

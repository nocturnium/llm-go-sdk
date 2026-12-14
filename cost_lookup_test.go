package llms

import (
	"strings"
	"sync"
	"testing"
)

// lookupTable is a small table covering every tier. It is indexed directly so
// the tests do not depend on the real DefaultPricing contents.
var lookupTable = map[string]Pricing{
	"openai:gpt-4o":                             {Input: 2.50, Output: 10},
	"openai:gpt-4o-2024-08-06":                  {Input: 2.50, Output: 10},
	"anthropic:claude-fable-5-2":                {Input: 8, Output: 40},
	"zai:glm-5.3-flash":                         {Input: 0.15, Output: 0.50},
	"gemini:gemini-3.5-flash":                   {Input: 1.5, Output: 9},
	"togetherai:Qwen/Qwen3.8-Flash":             {Input: 0.15, Output: 0.47},
	"fireworks:accounts/x/models/qwen3.8-flash": {Input: 0.30, Output: 0.90},
	"groq:qwen/qwen3.8-27b":                     {Input: 0.80, Output: 4},
	"togetherai:Qwen/Qwen3.8-27B":               {Input: 0.45, Output: 3},
	"togetherai:Prism-ML/Free-27B":              {},
	"openrouter:vendor/free-model":              {},
	"togetherai:deepseek-ai/V4-Pro-0813":        {Input: 1.32, Output: 3.96},
	"openrouter:deepseek/v4-pro":                {Input: 0.89, Output: 1.50},
	"togetherai:acme/Dual-0101":                 {Input: 1, Output: 2},
	"openrouter:acme/dual-0202":                 {Input: 3, Output: 4},
	"openrouter:mistralai/mistral-large-2512":   {Input: 0.5, Output: 1.5},
	"openrouter:anthropic/tiered":               {Input: 1, Output: 2, Tiers: []PricingTier{{MinInputTokens: 100, Input: 2, Output: 4}}},
	"badkey-without-colon":                      {Input: 9, Output: 9},
}

func TestPriceIndex_Lookup(t *testing.T) {
	ix := newPriceIndex(lookupTable)
	tests := []struct {
		name     string
		provider Provider
		model    string
		wantOK   bool
		match    PriceMatch
		key      string
		input    float64
	}{
		{"normalized case", ProviderZAI, "GLM-5.3-FLASH", true, PriceMatchNormalized, "zai:glm-5.3-flash", 0.15},
		{"normalized own provider vendor prefix", ProviderTogetherAI, "qwen/qwen3.8-flash", true, PriceMatchNormalized, "togetherai:Qwen/Qwen3.8-Flash", 0.15},
		{"normalized vendor prefix maps to provider", ProviderOpenRouter, "openai/gpt-4o", true, PriceMatchNormalized, "openai:gpt-4o", 2.50},
		{"normalized zai vendor", ProviderOpenRouter, "z-ai/glm-5.3-flash", true, PriceMatchNormalized, "zai:glm-5.3-flash", 0.15},
		{"normalized date suffix full beats stripped", ProviderOpenAI, "gpt-4o-2024-08-06", true, PriceMatchNormalized, "openai:gpt-4o-2024-08-06", 2.50},
		{"normalized date suffix stripped", ProviderOpenAI, "gpt-4o-2024-11-20", true, PriceMatchNormalized, "openai:gpt-4o", 2.50},
		{"normalized compact date and dotted version", ProviderAnthropic, "claude-fable-5.2-20261101", true, PriceMatchNormalized, "anthropic:claude-fable-5-2", 8},
		{"normalized dash version and date", ProviderAnthropic, "claude-fable-5-2-20261101", true, PriceMatchNormalized, "anthropic:claude-fable-5-2", 8},
		{"normalized latest suffix", ProviderGemini, "gemini-3.5-flash-latest", true, PriceMatchNormalized, "gemini:gemini-3.5-flash", 1.5},
		{"normalized underscores", ProviderZAI, "glm_5.3_flash", true, PriceMatchNormalized, "zai:glm-5.3-flash", 0.15},
		{"normalized free entry stays free", ProviderTogetherAI, "prism-ml/free-27b", true, PriceMatchNormalized, "togetherai:Prism-ML/Free-27B", 0},
		{"estimated from another provider", ProviderOpenRouter, "qwen/qwen3.8-27b", true, PriceMatchEstimated, "groq:qwen/qwen3.8-27b", 0.80},
		{"estimated takes highest rate", ProviderOpenRouter, "qwen/qwen3.8-flash", true, PriceMatchEstimated, "fireworks:accounts/x/models/qwen3.8-flash", 0.30},
		{"normalized base in the same provider", ProviderOpenRouter, "deepseek/v4-pro-0914", true, PriceMatchNormalized, "openrouter:deepseek/v4-pro", 0.89},
		{"estimated pinned release from other provider", ProviderOpenAI, "claude-fable-5-2-20261101", true, PriceMatchEstimated, "anthropic:claude-fable-5-2", 8},
		{"ambiguous base two releases", ProviderGroq, "acme/dual-0303", false, PriceMatchNone, "", 0},
		{"latest alias is not estimated from a release", ProviderMistral, "mistral-large-latest", false, PriceMatchNone, "", 0},
		{"free entry is never an estimate", ProviderGroq, "other/free-model", false, PriceMatchNone, "", 0},
		{"unknown model", ProviderOpenAI, "no-such-model", false, PriceMatchNone, "", 0},
		{"variant suffix does not match paid card", ProviderOpenRouter, "qwen/qwen3.8-27b:free", false, PriceMatchNone, "", 0},
		{"empty model", ProviderOpenAI, "", false, PriceMatchNone, "", 0},
		{"blank model", ProviderOpenAI, "  /  ", false, PriceMatchNone, "", 0},
		{"key without colon is ignored", ProviderOpenAI, "badkey-without-colon", false, PriceMatchNone, "", 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := ix.lookup(tc.provider, tc.model)
			if ok != tc.wantOK {
				t.Fatalf("lookup(%q, %q) ok = %v, want %v (got %+v)", tc.provider, tc.model, ok, tc.wantOK, got)
			}
			if !ok {
				if got.Match != PriceMatchNone || got.Pricing.Input != 0 || got.Key != "" {
					t.Fatalf("a miss must be zero valued, got %+v", got)
				}
				return
			}
			if got.Match != tc.match || got.Key != tc.key || got.Pricing.Input != tc.input {
				t.Fatalf("lookup(%q, %q) = {%v %q input %v}, want {%v %q input %v}",
					tc.provider, tc.model, got.Match, got.Key, got.Pricing.Input, tc.match, tc.key, tc.input)
			}
		})
	}
}

func TestLookupPricing_Exact(t *testing.T) {
	const key = "zz-exact:model"
	DefaultPricing[key] = Pricing{Input: 1, Output: 2, Tiers: []PricingTier{{MinInputTokens: 10, Input: 3, Output: 4}}}
	DefaultPricing["zz-exact:free"] = Pricing{}
	t.Cleanup(func() {
		delete(DefaultPricing, key)
		delete(DefaultPricing, "zz-exact:free")
	})

	p, m, ok := LookupPricing("zz-exact", "model")
	if !ok || m != PriceMatchExact || p.Input != 1 || p.Output != 2 {
		t.Fatalf("exact lookup = %+v %v %v", p, m, ok)
	}
	p.Tiers[0].Input = 99
	if DefaultPricing[key].Tiers[0].Input != 3 {
		t.Fatal("LookupPricing returned a card aliasing DefaultPricing tiers")
	}

	res, ok := LookupPricingDetail("zz-exact", "free")
	if !ok || res.Match != PriceMatchExact || res.Key != "zz-exact:free" || res.Pricing.Input != 0 || res.Pricing.Output != 0 {
		t.Fatalf("a deliberate free entry must be an exact hit, got %+v %v", res, ok)
	}
	if _, _, ok := LookupPricing("zz-exact", "missing-xyz"); ok {
		t.Fatal("a missing model must not return a price")
	}
	if _, _, ok := LookupPricing(ProviderOpenAI, ""); ok {
		t.Fatal("an empty model must not return a price")
	}
}

func TestLookupPricing_DefaultTable(t *testing.T) {
	tests := []struct {
		provider Provider
		model    string
		match    PriceMatch
		key      string
	}{
		{ProviderOpenRouter, "qwen/qwen3.8-27b", PriceMatchExact, "openrouter:qwen/qwen3.8-27b"},
		{ProviderOpenRouter, "z-ai/glm-5.3-flash", PriceMatchExact, "openrouter:z-ai/glm-5.3-flash"},
		{ProviderOpenRouter, "openai/gpt-4o-2024-08-06", PriceMatchExact, "openrouter:openai/gpt-4o-2024-08-06"},
		{ProviderAnthropic, "claude-fable-5-2-20261101", PriceMatchNormalized, "anthropic:claude-fable-5-2"},
		{ProviderTogetherAI, "qwen/qwen3.8-flash", PriceMatchNormalized, "togetherai:Qwen/Qwen3.8-Flash"},
		{ProviderOpenRouter, "OpenAI/GPT-4o-2024-12-01", PriceMatchNormalized, "openrouter:openai/gpt-4o"},
	}
	for _, tc := range tests {
		res, ok := LookupPricingDetail(tc.provider, tc.model)
		if !ok || res.Match != tc.match || res.Key != tc.key {
			t.Errorf("LookupPricingDetail(%q, %q) = %+v %v, want %v %q", tc.provider, tc.model, res, ok, tc.match, tc.key)
		}
	}
}

func TestLookupPricing_ModelTokenPricingStaysExact(t *testing.T) {
	for _, model := range []string{"gpt-4o-2024-12-01", "GPT-4O", "openai/gpt-4o"} {
		if _, ok := ModelTokenPricing(ProviderOpenAI, model); ok {
			t.Errorf("ModelTokenPricing(%q) matched; it must stay exact-only", model)
		}
		if _, ok := EstimateCost(ProviderOpenAI, model, Usage{PromptTokens: 1}); ok {
			t.Errorf("EstimateCost(%q) matched; it must stay exact-only", model)
		}
		if _, _, ok := LookupPricing(ProviderOpenAI, model); !ok {
			t.Errorf("LookupPricing(%q) found nothing", model)
		}
	}
}

func TestEstimateCostBestEffort(t *testing.T) {
	usage := Usage{PromptTokens: 1_000_000, CompletionTokens: 500_000}
	cost, match, ok := EstimateCostBestEffort(ProviderOpenAI, "gpt-4o-2024-12-01", usage)
	if !ok || match != PriceMatchNormalized || cost != 2.50+5.00 {
		t.Fatalf("EstimateCostBestEffort = %v %v %v, want 7.5 normalized", cost, match, ok)
	}
	exact, ok := EstimateCost(ProviderOpenAI, "gpt-4o", usage)
	if !ok || exact != cost {
		t.Fatalf("exact cost %v differs from best effort %v", exact, cost)
	}
	if c, m, ok := EstimateCostBestEffort(ProviderOpenAI, "no-such-model-xyz", usage); ok || c != 0 || m != PriceMatchNone {
		t.Fatalf("a miss must be (0, none, false), got %v %v %v", c, m, ok)
	}
	tiered, _, ok := EstimateCostBestEffort(ProviderOpenRouter, "openai/gpt-5.5", Usage{PromptTokens: 300_000})
	if !ok || tiered != 0.3*10 {
		t.Fatalf("tiers must apply to best effort cost, got %v %v", tiered, ok)
	}
}

func TestPriceIndex_Tiers(t *testing.T) {
	ix := newPriceIndex(lookupTable)
	res, ok := ix.lookup(ProviderOpenRouter, "ANTHROPIC/Tiered")
	if !ok || len(res.Pricing.Tiers) != 1 {
		t.Fatalf("tiers lost: %+v %v", res, ok)
	}
	res.Pricing.Tiers[0].Input = 99
	again, _ := ix.lookup(ProviderOpenRouter, "ANTHROPIC/Tiered")
	if again.Pricing.Tiers[0].Input != 2 {
		t.Fatal("lookup returned a card aliasing the index")
	}
}

func TestNormalizeModel(t *testing.T) {
	tests := []struct {
		in           string
		id, base, vd string
	}{
		{"Qwen/Qwen3.8-Flash", "qwen3-8-flash", "qwen3-8-flash", "qwen"},
		{"openai/gpt-4o-2024-08-06", "gpt-4o-2024-08-06", "gpt-4o", "openai"},
		{"accounts/fireworks/models/glm-5p3", "glm-5p3", "glm-5p3", "accounts"},
		{"claude-fable-5.2-20261101", "claude-fable-5-2-20261101", "claude-fable-5-2", ""},
		{"claude-3-5-sonnet-latest", "claude-3-5-sonnet-latest", "claude-3-5-sonnet", ""},
		{"qwen3.5-flash-02-23", "qwen3-5-flash-02-23", "qwen3-5-flash", ""},
		{"deepseek-r1-0528", "deepseek-r1-0528", "deepseek-r1", ""},
		{"ministral-14b-2512", "ministral-14b-2512", "ministral-14b", ""},
		{"gpt-4-32k", "gpt-4-32k", "gpt-4-32k", ""},
		{"grok-4.20", "grok-4-20", "grok-4-20", ""},
		{"glm-4.5-air", "glm-4-5-air", "glm-4-5-air", ""},
		{"  Mixed_Case Model ", "mixed-case-model", "mixed-case-model", ""},
		{"2024-08-06", "2024-08-06", "2024-08-06", ""},
		{"-latest", "latest", "latest", ""},
		{"", "", "", ""},
	}
	for _, tc := range tests {
		got := normalizeModel(tc.in)
		if got.id != tc.id || got.base != tc.base || got.vendor != tc.vd {
			t.Errorf("normalizeModel(%q) = {%q %q %q}, want {%q %q %q}", tc.in, got.id, got.base, got.vendor, tc.id, tc.base, tc.vd)
		}
	}
}

func TestPriceMatch_String(t *testing.T) {
	want := map[PriceMatch]string{
		PriceMatchNone: "none", PriceMatchExact: "exact",
		PriceMatchNormalized: "normalized", PriceMatchEstimated: "estimated",
		PriceMatch(99): "none",
	}
	for m, s := range want {
		if m.String() != s {
			t.Errorf("%d.String() = %q, want %q", int(m), m.String(), s)
		}
	}
	if PriceMatchExact >= PriceMatchNormalized || PriceMatchNormalized >= PriceMatchEstimated {
		t.Error("tiers must order best to worst")
	}
}

func TestPriceIndex_Deterministic(t *testing.T) {
	queries := [][2]string{
		{"openrouter", "qwen/qwen3.8-flash"}, {"openrouter", "qwen/qwen3.8-27b"},
		{"groq", "acme/dual-0303"}, {"openai", "gpt-4o-2024-12-01"},
	}
	first := make([]PriceLookup, len(queries))
	for i, q := range queries {
		first[i], _ = newPriceIndex(lookupTable).lookup(Provider(q[0]), q[1])
	}
	// Each run rebuilds the index, so map iteration order differs between runs.
	for run := 0; run < 50; run++ {
		ix := newPriceIndex(lookupTable)
		for i, q := range queries {
			got, _ := ix.lookup(Provider(q[0]), q[1])
			if got.Key != first[i].Key || got.Match != first[i].Match || got.Pricing.Input != first[i].Pricing.Input {
				t.Fatalf("run %d query %v: %+v != %+v", run, q, got, first[i])
			}
		}
	}
}

func TestPriceIndex_EqualRateTieBreaksOnKey(t *testing.T) {
	table := map[string]Pricing{
		"b:shared": {Input: 1, Output: 1},
		"a:shared": {Input: 1, Output: 1},
		"c:shared": {Input: 1, Output: 1},
	}
	for i := 0; i < 20; i++ {
		got, ok := newPriceIndex(table).lookup("d", "shared")
		if !ok || got.Key != "a:shared" {
			t.Fatalf("tie must pick the smallest key, got %+v %v", got, ok)
		}
	}
}

func TestLookupPricing_Concurrent(t *testing.T) {
	var wg sync.WaitGroup
	for g := 0; g < 16; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 200; i++ {
				if _, m, ok := LookupPricing(ProviderOpenAI, "gpt-4o-2024-12-01"); !ok || m != PriceMatchNormalized {
					t.Error("concurrent lookup failed")
					return
				}
				_, _, _ = LookupPricing(ProviderOpenRouter, "qwen/qwen3.8-flash")
				_, _, _ = EstimateCostBestEffort(ProviderAnthropic, "claude-fable-5-2-20261101", Usage{PromptTokens: 10})
			}
		}()
	}
	wg.Wait()
}

func TestLookupPricing_Allocations(t *testing.T) {
	if testing.Short() {
		t.Skip("allocation counts are noisy under -short instrumentation")
	}
	_, _, _ = LookupPricing(ProviderOpenAI, "gpt-4o-2024-12-01") // build the index
	allocs := testing.AllocsPerRun(100, func() {
		_, _, _ = LookupPricing(ProviderOpenAI, "gpt-4o-2024-12-01")
	})
	if allocs > 12 {
		t.Fatalf("lookup allocates %v times per call; the index must not be rebuilt per call", allocs)
	}
}

// TestDefaultPricing_OpenRouterEntries guards the generated section: every
// OpenRouter card must carry real input and output rates, and tiers must too.
func TestDefaultPricing_OpenRouterEntries(t *testing.T) {
	count := 0
	for key, p := range DefaultPricing {
		model, ok := strings.CutPrefix(key, "openrouter:")
		if !ok {
			continue
		}
		count++
		if !strings.Contains(model, "/") {
			t.Errorf("%s: OpenRouter ids are vendor/model", key)
		}
		if p.Input <= 0 || p.Output <= 0 {
			t.Errorf("%s: input %v and output %v must both be positive", key, p.Input, p.Output)
		}
		if p.CacheRead < 0 || p.CacheWrite < 0 {
			t.Errorf("%s: negative cache rate", key)
		}
		for _, tier := range p.Tiers {
			if tier.MinInputTokens <= 0 || tier.Input <= 0 || tier.Output <= 0 {
				t.Errorf("%s: tier %+v needs a threshold and positive rates", key, tier)
			}
		}
	}
	if count < 50 {
		t.Errorf("only %d openrouter entries; the section went missing", count)
	}
}

//go:build unit

package service

import (
	"context"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/stretchr/testify/require"
)

func TestUpstreamV0233GeminiPricingAndAliases(t *testing.T) {
	bs := newFallbackPricingBillingServiceForTest(t)

	// 1. gemini-3.5-flash-lite: Standard ($0.30 / $2.50 / cache_read $0.03), Priority (1.8x: $0.54 / $4.50 / $0.054)
	stdLite, err := bs.CalculateCostWithServiceTier("gemini-3.5-flash-lite", UsageTokens{
		InputTokens:     1_000_000,
		OutputTokens:    1_000_000,
		CacheReadTokens: 1_000_000,
	}, 1.0, "")
	require.NoError(t, err)
	require.InDelta(t, 2.83, stdLite.TotalCost, 1e-8)

	prioLite, err := bs.CalculateCostWithServiceTier("gemini-3.5-flash-lite", UsageTokens{
		InputTokens:     1_000_000,
		OutputTokens:    1_000_000,
		CacheReadTokens: 1_000_000,
	}, 1.0, "priority")
	require.NoError(t, err)
	require.InDelta(t, 5.094, prioLite.TotalCost, 1e-8)

	// 2. gemini-helium & all gemini-4-helium route/thinking-tier aliases:
	// Standard ($1.50 / $7.50 / cache_read $0.075 = $9.075), Priority (1.8x = $16.335)
	for _, model := range []string{
		"gemini-helium",
		"gemini-4-helium",
		"gemini-4-helium-eap",
		"gemini-4-helium-minimal",
		"gemini-4-helium-low",
		"gemini-4-helium-medium",
		"gemini-4-helium-high",
		"gemini-4-helium-xhigh",
		"gemini-4-helium-max",
		"gemini-4-helium-tiered",
	} {
		stdCost, err := bs.CalculateCostWithServiceTier(model, UsageTokens{
			InputTokens:     1_000_000,
			OutputTokens:    1_000_000,
			CacheReadTokens: 1_000_000,
		}, 1.0, "")
		require.NoError(t, err, "model %s should resolve standard helium pricing", model)
		require.InDelta(t, 9.075, stdCost.TotalCost, 1e-8, "model %s standard cost mismatch", model)

		prioCost, err := bs.CalculateCostWithServiceTier(model, UsageTokens{
			InputTokens:     1_000_000,
			OutputTokens:    1_000_000,
			CacheReadTokens: 1_000_000,
		}, 1.0, "priority")
		require.NoError(t, err, "model %s should resolve priority helium pricing", model)
		require.InDelta(t, 16.335, prioCost.TotalCost, 1e-8, "model %s priority cost mismatch", model)
	}

	// 3. gemini-4-neon standard ($3/$15/$0.15 = $18.15) & Priority (1.8x: $5.40/$27/$0.27 = $32.67),
	// including expanded thinking-tier suffixes (-minimal, -max, -tiered).
	for _, model := range []string{
		"gemini-4-neon",
		"gemini-4-neon-minimal",
		"gemini-4-neon-low",
		"gemini-4-neon-medium",
		"gemini-4-neon-high",
		"gemini-4-neon-xhigh",
		"gemini-4-neon-max",
		"gemini-4-neon-tiered",
	} {
		stdCost, err := bs.CalculateCostWithServiceTier(model, UsageTokens{
			InputTokens:     1_000_000,
			OutputTokens:    1_000_000,
			CacheReadTokens: 1_000_000,
		}, 1.0, "")
		require.NoError(t, err, "model %s should resolve standard neon pricing", model)
		require.InDelta(t, 18.15, stdCost.TotalCost, 1e-8, "model %s standard cost mismatch", model)

		prioCost, err := bs.CalculateCostWithServiceTier(model, UsageTokens{
			InputTokens:     1_000_000,
			OutputTokens:    1_000_000,
			CacheReadTokens: 1_000_000,
		}, 1.0, "priority")
		require.NoError(t, err, "model %s should resolve priority neon pricing", model)
		require.InDelta(t, 32.67, prioCost.TotalCost, 1e-8, "model %s priority cost mismatch", model)
	}

	// 4. Route aliases map cleanly to their priced target models.
	routePairs := []struct {
		alias  string
		target string
	}{
		{"gemini-3-pro-high", "gemini-3-pro-preview"},
		{"gemini-3-pro-low", "gemini-3-pro-preview"},
		{domain.AntigravityGemini31ProAgentModel, "gemini-3.1-pro-preview"},
		{"gemini-2.5-flash-thinking", "gemini-2.5-flash"},
		{"gemini-2.5-flash-image-preview", "gemini-2.5-flash-image"},
	}
	for _, pair := range routePairs {
		aliasCost, err := bs.CalculateCost(pair.alias, UsageTokens{InputTokens: 100_000, OutputTokens: 100_000}, 1.0)
		require.NoError(t, err, "route alias %s should resolve", pair.alias)
		targetCost, err := bs.CalculateCost(pair.target, UsageTokens{InputTokens: 100_000, OutputTokens: 100_000}, 1.0)
		require.NoError(t, err, "route target %s should resolve", pair.target)
		require.InDelta(t, targetCost.TotalCost, aliasCost.TotalCost, 1e-10, "alias %s should match %s", pair.alias, pair.target)
	}

	// 5. Local Gemini TTS audio pricing stays intact ($0.50/$10.00 and $1.00/$20.00 per 1M).
	flashTTS, err := bs.CalculateCost("gemini-2.5-flash-preview-tts", UsageTokens{InputTokens: 1_000_000, OutputTokens: 1_000_000}, 1.0)
	require.NoError(t, err)
	require.InDelta(t, 10.50, flashTTS.TotalCost, 1e-8)

	proTTS, err := bs.CalculateCost("gemini-2.5-pro-preview-tts", UsageTokens{InputTokens: 1_000_000, OutputTokens: 1_000_000}, 1.0)
	require.NoError(t, err)
	require.InDelta(t, 21.00, proTTS.TotalCost, 1e-8)
}

func TestGeminiBuiltinFallbackWithoutCatalog(t *testing.T) {
	// Even with PricingService == nil (no JSON catalog loaded), built-in fallback prices must cover
	// gemini-helium, gemini-4-helium*, gemini-4-neon*, and gemini-3.5-flash-lite with 1.8x priority.
	bs := NewBillingService(nil, nil)

	cases := []struct {
		model    string
		tier     string
		expected float64
	}{
		{"gemini-helium", "", 9.075},
		{"gemini-4-helium", "", 9.075},
		{"gemini-4-helium-eap", "", 9.075},
		{"gemini-4-helium-high", "priority", 16.335},
		{"gemini-4-neon", "", 18.15},
		{"gemini-4-neon-high", "", 18.15},
		{"gemini-4-neon-xhigh", "priority", 32.67},
		{"gemini-3.5-flash-lite", "", 2.83},
		{"gemini-3.5-flash-lite", "priority", 5.094},
		// Antigravity Gemini 3.1 Pro Agent route maps to gemini-3.1-pro ($2/$12/$0.20 = $14.20)
		{domain.AntigravityGemini31ProAgentModel, "", 14.20},
	}

	for _, tc := range cases {
		cost, err := bs.CalculateCostWithServiceTier(tc.model, UsageTokens{
			InputTokens:     1_000_000,
			OutputTokens:    1_000_000,
			CacheReadTokens: 1_000_000,
		}, 1.0, tc.tier)
		require.NoError(t, err, "builtin fallback failed for %s (tier=%q)", tc.model, tc.tier)
		require.InDelta(t, tc.expected, cost.TotalCost, 1e-8, "builtin fallback mismatch for %s (tier=%q)", tc.model, tc.tier)
	}

	// Unknown suffixes must still fail closed.
	_, err := bs.GetModelPricing("gemini-4-neon-ultra")
	require.ErrorIs(t, err, ErrModelPricingUnavailable)
}

func TestPricingAliasOfInheritanceAndPolicy(t *testing.T) {
	dir := t.TempDir()
	catalogPath := filepath.Join(dir, "catalog.json")
	overridePath := filepath.Join(dir, "override.json")

	catalogJSON := `{
		"gemini-helium": {
			"input_cost_per_token": 1.5e-06,
			"input_cost_per_token_priority": 2.7e-06,
			"output_cost_per_token": 7.5e-06,
			"output_cost_per_token_priority": 1.35e-05,
			"cache_read_input_token_cost": 7.5e-08,
			"cache_read_input_token_cost_priority": 1.35e-07,
			"litellm_provider": "vertex_ai-language-models",
			"mode": "chat",
			"supports_service_tier": true
		},
		"deepseek-v4-pro": {
			"input_cost_per_token": 6.6e-07,
			"output_cost_per_token": 1.98e-06,
			"cache_read_input_token_cost": 2.2e-08,
			"litellm_provider": "deepseek",
			"mode": "chat"
		},
		"my-helium-alias": {
			"alias_of": "gemini-helium"
		},
		"my-helium-chained-alias": {
			"alias_of": "my-helium-alias"
		},
		"my-deepseek-alias": {
			"alias_of": "deepseek-v4-pro"
		},
		"cycle-a": {
			"alias_of": "cycle-b"
		},
		"cycle-b": {
			"alias_of": "cycle-a"
		}
	}`
	overrideJSON := `{
		"my-helium-alias": {
			"cache_read_input_token_cost": 1e-07
		}
	}`
	require.NoError(t, os.WriteFile(catalogPath, []byte(catalogJSON), 0600))
	require.NoError(t, os.WriteFile(overridePath, []byte(overrideJSON), 0600))

	cfg := &config.Config{
		Pricing: config.PricingConfig{
			DataDir:      dir,
			FallbackFile: catalogPath,
			OverrideFile: overridePath,
		},
	}
	ps := NewPricingService(cfg, nil)
	require.NoError(t, ps.useFallbackPricing())
	bs := NewBillingService(cfg, ps)
	resolver := NewModelPricingResolver(nil, bs)

	// 1. Alias inherits standard/priority rates from gemini-helium, while keeping its own partial override.
	heliumPrioCost, err := bs.CalculateCostWithServiceTier("my-helium-alias", UsageTokens{
		InputTokens:     1_000_000,
		OutputTokens:    1_000_000,
		CacheReadTokens: 1_000_000,
	}, 1.0, "priority")
	require.NoError(t, err)
	require.InDelta(t, 16.335, heliumPrioCost.TotalCost, 1e-8)

	heliumStdCost, err := bs.CalculateCostWithServiceTier("my-helium-chained-alias", UsageTokens{
		InputTokens:     1_000_000,
		OutputTokens:    1_000_000,
		CacheReadTokens: 1_000_000,
	}, 1.0, "")
	require.NoError(t, err)
	// Chained alias inherits my-helium-alias's overridden cache_read ($0.10) + base input/output ($1.50+$7.50) = $9.10.
	require.InDelta(t, 9.10, heliumStdCost.TotalCost, 1e-8)

	// 2. Alias of deepseek-v4-pro inherits both off-peak rate ($2.64) and 2x peak policy ($5.28)
	// via aliasTarget propagation in calculateTokenCost.
	offPeakAt := time.Date(2026, 12, 28, 0, 30, 0, 0, time.UTC) // Monday 00:30 UTC (off-peak)
	peakAt := time.Date(2026, 12, 28, 2, 0, 0, 0, time.UTC)     // Monday 02:00 UTC (peak 2x)

	offPeakCost, err := bs.CalculateCostUnified(CostInput{
		Ctx:            context.Background(),
		Model:          "my-deepseek-alias",
		Tokens:         UsageTokens{InputTokens: 1_000_000, OutputTokens: 1_000_000},
		RateMultiplier: 1.0,
		PricingAt:      offPeakAt,
		Resolver:       resolver,
	})
	require.NoError(t, err)
	require.InDelta(t, 2.64, offPeakCost.TotalCost, 1e-8)

	peakCost, err := bs.CalculateCostUnified(CostInput{
		Ctx:            context.Background(),
		Model:          "my-deepseek-alias",
		Tokens:         UsageTokens{InputTokens: 1_000_000, OutputTokens: 1_000_000},
		RateMultiplier: 1.0,
		PricingAt:      peakAt,
		Resolver:       resolver,
	})
	require.NoError(t, err)
	require.InDelta(t, 5.28, peakCost.TotalCost, 1e-8)

	// 3. Cyclic aliases terminate cleanly and remain unpriced.
	_, err = bs.GetModelPricing("cycle-a")
	require.ErrorIs(t, err, ErrModelPricingUnavailable)
}

func TestPricingOverrideFileAliasOfExistingCatalogModel(t *testing.T) {
	dir := t.TempDir()
	overridePath := filepath.Join(dir, "override.json")
	overrideJSON := `{
		"ops-custom-helium": {
			"alias_of": "gemini-helium",
			"cache_read_input_token_cost": 1e-07
		},
		"ops-custom-helium-chain": {
			"alias_of": "ops-custom-helium"
		},
		"ops-custom-deepseek": {
			"alias_of": "deepseek-v4-pro"
		},
		"ops-cycle-a": {
			"alias_of": "ops-cycle-b"
		},
		"ops-cycle-b": {
			"alias_of": "ops-cycle-a"
		},
		"ops-dangling-alias": {
			"alias_of": "nonexistent-model-xyz"
		}
	}`
	require.NoError(t, os.WriteFile(overridePath, []byte(overrideJSON), 0600))

	cfg := &config.Config{
		Pricing: config.PricingConfig{
			DataDir:      dir,
			FallbackFile: "../../resources/model-pricing/model_prices_and_context_window.json",
			OverrideFile: overridePath,
		},
	}
	ps := NewPricingService(cfg, nil)
	require.NoError(t, ps.useFallbackPricing())
	bs := NewBillingService(cfg, ps)
	resolver := NewModelPricingResolver(nil, bs)

	// 1. override.json alias_of referencing catalog model inherits base + priority and applies partial override.
	stdCost, err := bs.CalculateCostWithServiceTier("ops-custom-helium-chain", UsageTokens{
		InputTokens:     1_000_000,
		OutputTokens:    1_000_000,
		CacheReadTokens: 1_000_000,
	}, 1.0, "")
	require.NoError(t, err)
	require.InDelta(t, 9.10, stdCost.TotalCost, 1e-8) // $1.50 + $7.50 + overridden $0.10

	prioCost, err := bs.CalculateCostWithServiceTier("ops-custom-helium", UsageTokens{
		InputTokens:     1_000_000,
		OutputTokens:    1_000_000,
		CacheReadTokens: 1_000_000,
	}, 1.0, "priority")
	require.NoError(t, err)
	require.InDelta(t, 16.335, prioCost.TotalCost, 1e-8)

	// 2. override.json alias_of deepseek-v4-pro inherits 2x peak multiplier via canonical aliasTarget.
	peakAt := time.Date(2026, 12, 28, 2, 0, 0, 0, time.UTC)
	peakCost, err := bs.CalculateCostUnified(CostInput{
		Ctx:            context.Background(),
		Model:          "ops-custom-deepseek",
		Tokens:         UsageTokens{InputTokens: 1_000_000, OutputTokens: 1_000_000},
		RateMultiplier: 1.0,
		PricingAt:      peakAt,
		Resolver:       resolver,
	})
	require.NoError(t, err)
	require.InDelta(t, 5.28, peakCost.TotalCost, 1e-8)

	// 3. Cyclic & dangling override aliases fail closed.
	_, err = bs.GetModelPricing("ops-cycle-a")
	require.ErrorIs(t, err, ErrModelPricingUnavailable)
	_, err = bs.GetModelPricing("ops-dangling-alias")
	require.ErrorIs(t, err, ErrModelPricingUnavailable)
}

func TestUnpricedFallbackBillingSafetyNet(t *testing.T) {
	fallbackCfg := &config.Config{
		Pricing: config.PricingConfig{
			DataDir:                                 t.TempDir(),
			FallbackFile:                            "../../resources/model-pricing/model_prices_and_context_window.json",
			UnpricedFallbackEnabled:                 true,
			UnpricedFallbackInputPerMillion:         3.0,
			UnpricedFallbackOutputPerMillion:        15.0,
			UnpricedFallbackCacheReadPerMillion:     0.3,
			UnpricedFallbackCacheCreationPerMillion: 3.75,
		},
	}
	ps := NewPricingService(fallbackCfg, nil)
	require.NoError(t, ps.useFallbackPricing())
	bs := NewBillingService(fallbackCfg, ps)
	resolver := NewModelPricingResolver(nil, bs)

	const unknownModel = "totally-unknown-new-model-2026"

	// 1. Pre-upstream admission & strict pricing APIs MUST stay fail-closed.
	_, err := bs.GetModelPricing(unknownModel)
	require.ErrorIs(t, err, ErrModelPricingUnavailable)
	require.False(t, bs.HasIdentifiedTokenPricing(unknownModel))

	admission := NewBillingAdmissionService(bs, resolver).EvaluateTokenAdmission(context.Background(), BillingAdmissionInput{
		Model:          unknownModel,
		RateMultiplier: 1.0,
	})
	require.Equal(t, BillingAdmissionReject, admission.Action)
	require.Equal(t, BillingAdmissionReasonModelNotPriced, admission.ReasonCode)

	// 2. CalculateUnpricedFallbackCost direct calculation (Standard, Priority, zero-token, disabled, invalid).
	tokens := UsageTokens{
		InputTokens:         1_000_000,
		OutputTokens:        1_000_000,
		CacheReadTokens:     1_000_000,
		CacheCreationTokens: 1_000_000,
	}
	fbStd, ok := bs.CalculateUnpricedFallbackCost(tokens, 0.5, "")
	require.True(t, ok)
	require.Equal(t, string(BillingModeToken), fbStd.BillingMode)
	require.InDelta(t, 22.05, fbStd.TotalCost, 1e-8)
	require.InDelta(t, 11.025, fbStd.ActualCost, 1e-8)

	fbPrio, ok := bs.CalculateUnpricedFallbackCost(tokens, 0.5, "priority")
	require.True(t, ok)
	require.InDelta(t, 44.10, fbPrio.TotalCost, 1e-8)
	require.InDelta(t, 22.05, fbPrio.ActualCost, 1e-8)

	_, ok = bs.CalculateUnpricedFallbackCost(UsageTokens{}, 1.0, "")
	require.False(t, ok, "zero-token usage should not apply fallback billing")

	disabledBS := NewBillingService(&config.Config{}, ps)
	_, ok = disabledBS.CalculateUnpricedFallbackCost(tokens, 1.0, "")
	require.False(t, ok, "disabled fallback must return false")

	invalidBS := NewBillingService(&config.Config{
		Pricing: config.PricingConfig{
			UnpricedFallbackEnabled:         true,
			UnpricedFallbackInputPerMillion: math.NaN(),
		},
	}, ps)
	_, ok = invalidBS.CalculateUnpricedFallbackCost(tokens, 1.0, "")
	require.False(t, ok, "NaN rate must return false")

	// Negative token counts must be clamped (never yield negative cost), split cache buckets backfilled,
	// image-only input tokens normalized, NaN/Inf multiplier rejected, and zero-cost fallback rejected.
	fbNeg, ok := bs.CalculateUnpricedFallbackCost(UsageTokens{InputTokens: -500_000, OutputTokens: 100_000}, 1.0, "")
	require.True(t, ok)
	require.True(t, fbNeg.FallbackPricingApplied)
	require.InDelta(t, 1.50, fbNeg.TotalCost, 1e-8) // Input clamped to 0; only 100k output @ $15/1M = $1.50

	fbSplitCache, ok := bs.CalculateUnpricedFallbackCost(UsageTokens{CacheCreation5mTokens: 1_000_000}, 1.0, "")
	require.True(t, ok)
	require.InDelta(t, 3.75, fbSplitCache.TotalCost, 1e-8)

	fbImageOnly, ok := bs.CalculateUnpricedFallbackCost(UsageTokens{ImageInputTokens: 1_000_000}, 1.0, "")
	require.True(t, ok)
	require.InDelta(t, 3.0, fbImageOnly.TotalCost, 1e-8)

	_, ok = bs.CalculateUnpricedFallbackCost(tokens, math.NaN(), "")
	require.False(t, ok, "NaN multiplier must be rejected")
	_, ok = bs.CalculateUnpricedFallbackCost(tokens, math.Inf(1), "")
	require.False(t, ok, "Inf multiplier must be rejected")

	outputOnlyBS := NewBillingService(&config.Config{
		Pricing: config.PricingConfig{
			UnpricedFallbackEnabled:          true,
			UnpricedFallbackInputPerMillion:  0,
			UnpricedFallbackOutputPerMillion: 15.0,
		},
	}, ps)
	_, ok = outputOnlyBS.CalculateUnpricedFallbackCost(UsageTokens{InputTokens: 1_000_000}, 1.0, "")
	require.False(t, ok, "zero computed fallback total cost must not claim fallback applied")

	// 3. GatewayService.calculateTokenCost applies conservative fallback instead of $0 when enabled.
	gwEnabled := &GatewayService{billingService: bs, resolver: resolver}
	gwCost := gwEnabled.calculateTokenCost(
		context.Background(),
		&ForwardResult{
			Model: unknownModel,
			Usage: ClaudeUsage{
				InputTokens:              1_000_000,
				OutputTokens:             100_000,
				CacheReadInputTokens:     500_000,
				CacheCreationInputTokens: 200_000,
			},
		},
		&APIKey{ID: 1},
		unknownModel,
		0.5,
		time.Now(),
	)
	// Expected TotalCost = 3.0 + 1.5 + 0.15 + 0.75 = 5.40; ActualCost = 2.70
	require.Equal(t, string(BillingModeToken), gwCost.BillingMode)
	require.True(t, gwCost.FallbackPricingApplied)
	require.InDelta(t, 5.40, gwCost.TotalCost, 1e-8)
	require.InDelta(t, 2.70, gwCost.ActualCost, 1e-8)

	gwDisabled := &GatewayService{billingService: disabledBS, resolver: NewModelPricingResolver(nil, disabledBS)}
	gwZero := gwDisabled.calculateTokenCost(
		context.Background(),
		&ForwardResult{
			Model: unknownModel,
			Usage: ClaudeUsage{InputTokens: 1_000_000, OutputTokens: 100_000},
		},
		&APIKey{ID: 1},
		unknownModel,
		1.0,
		time.Now(),
	)
	require.Equal(t, 0.0, gwZero.ActualCost)

	// 4. OpenAIGatewayService.RecordUsage applies conservative fallback with exact Free Fast
	// (TotalCost at 2x Priority, ActualCost at 1x Standard) AND preserves SearchCount surcharge.
	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	billingRepo := &openAIRecordUsageBillingRepoStub{result: &UsageBillingApplyResult{Applied: true}}
	openAISvc := newOpenAIRecordUsageServiceWithBillingRepoForTest(
		usageRepo,
		billingRepo,
		&openAIRecordUsageUserRepoStub{},
		&openAIRecordUsageSubRepoStub{},
		nil,
	)
	openAISvc.billingService = bs
	openAISvc.resolver = resolver

	groupID := int64(10)
	prioTier := "priority"
	err = openAISvc.RecordUsage(context.Background(), &OpenAIRecordUsageInput{
		Result: &OpenAIForwardResult{
			RequestID:   "resp_unpriced_fallback_free_fast",
			Model:       unknownModel,
			ServiceTier: &prioTier,
			SearchCount: 10, // 10 calls @ $5/1k = $0.05 additive surcharge
			Usage: OpenAIUsage{
				InputTokens:  1_000_000,
				OutputTokens: 100_000,
			},
			Duration: time.Second,
		},
		APIKey: &APIKey{
			ID:      1,
			GroupID: &groupID,
			Group: &Group{
				ID:             groupID,
				RateMultiplier: 1.0,
				Platform:       PlatformOpenAI,
				FreeOpenAIFast: true,
			},
		},
		User:    &User{ID: 2},
		Account: &Account{ID: 3, Platform: PlatformOpenAI},
	})
	require.NoError(t, err)
	require.Equal(t, 1, usageRepo.calls)
	require.NotNil(t, usageRepo.lastLog)
	// Base token fallback = $3.0 + $1.5 = $4.50; Priority (2x) = $9.00; Search surcharge = $0.05.
	// FreeOpenAIFast keeps Priority TotalCost ($9.05) and bills customer at Standard ActualCost ($4.55).
	require.InDelta(t, 9.05, usageRepo.lastLog.TotalCost, 1e-8)
	require.InDelta(t, 4.55, usageRepo.lastLog.ActualCost, 1e-8)

	// 5. OpenAIGatewayService.RecordUsage multi-turn mixed service tiers (priority + flex) under Free Fast:
	// Turn 1 (priority, 1M in) -> TotalCost $6.0, Free Fast ActualCost $3.0 (capped to Standard).
	// Turn 2 (flex, 1M in) -> TotalCost $1.5, Free Fast ActualCost $1.5 (flex preserved, NOT inflated to Standard).
	multiTurnRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	openAISvc.usageLogRepo = multiTurnRepo
	err = openAISvc.RecordUsage(context.Background(), &OpenAIRecordUsageInput{
		Result: &OpenAIForwardResult{
			RequestID: "resp_unpriced_fallback_multiturn",
			Model:     unknownModel,
			Usage:     OpenAIUsage{InputTokens: 2_000_000},
			TurnUsages: []OpenAIUsage{
				{InputTokens: 1_000_000, HasBillingServiceTier: true, BillingServiceTier: "priority"},
				{InputTokens: 1_000_000, HasBillingServiceTier: true, BillingServiceTier: "flex"},
			},
			Duration: time.Second,
		},
		APIKey: &APIKey{
			ID:      1,
			GroupID: &groupID,
			Group: &Group{
				ID:             groupID,
				RateMultiplier: 1.0,
				Platform:       PlatformOpenAI,
				FreeOpenAIFast: true,
			},
		},
		User:    &User{ID: 2},
		Account: &Account{ID: 3, Platform: PlatformOpenAI},
	})
	require.NoError(t, err)
	require.NotNil(t, multiTurnRepo.lastLog)
	require.InDelta(t, 7.50, multiTurnRepo.lastLog.TotalCost, 1e-8)
	require.InDelta(t, 4.50, multiTurnRepo.lastLog.ActualCost, 1e-8)

	// 6. response_model adoption over unpriced fallback:
	// When baseline fell back to blind $3/$15, an identified real upstream model (even MORE expensive,
	// like claude-opus-4-6 at $5/$25) MUST replace the blind fallback, whereas a $0 free model MUST NOT.
	respModelRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	openAISvc.usageLogRepo = respModelRepo
	err = openAISvc.RecordUsage(context.Background(), &OpenAIRecordUsageInput{
		Result: &OpenAIForwardResult{
			RequestID:             "resp_unpriced_response_model_opus",
			Model:                 unknownModel,
			UpstreamResponseModel: "claude-opus-4-6",
			Usage: OpenAIUsage{
				InputTokens:  1_000_000,
				OutputTokens: 1_000_000,
			},
			Duration: time.Second,
		},
		BillingModelSource: BillingModelSourceResponse,
		APIKey:             &APIKey{ID: 1, GroupID: &groupID, Group: &Group{ID: groupID, RateMultiplier: 1.0, Platform: PlatformOpenAI}},
		User:               &User{ID: 2},
		Account:            &Account{ID: 3, Platform: PlatformOpenAI},
	})
	require.NoError(t, err)
	require.NotNil(t, respModelRepo.lastLog)
	// claude-opus-4-6 = $5 input + $25 output = $30 (replaces $18 fallback).
	require.InDelta(t, 30.0, respModelRepo.lastLog.TotalCost, 1e-8)
	require.InDelta(t, 30.0, respModelRepo.lastLog.ActualCost, 1e-8)

	// Free response_model (glm-4.5-flash = $0) MUST NOT zero out the positive fallback ($18).
	freeRespRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	openAISvc.usageLogRepo = freeRespRepo
	err = openAISvc.RecordUsage(context.Background(), &OpenAIRecordUsageInput{
		Result: &OpenAIForwardResult{
			RequestID:             "resp_unpriced_response_model_free_rejected",
			Model:                 unknownModel,
			UpstreamResponseModel: "glm-4.5-flash",
			Usage: OpenAIUsage{
				InputTokens:  1_000_000,
				OutputTokens: 1_000_000,
			},
			Duration: time.Second,
		},
		BillingModelSource: BillingModelSourceResponse,
		APIKey:             &APIKey{ID: 1, GroupID: &groupID, Group: &Group{ID: groupID, RateMultiplier: 1.0, Platform: PlatformOpenAI}},
		User:               &User{ID: 2},
		Account:            &Account{ID: 3, Platform: PlatformOpenAI},
	})
	require.NoError(t, err)
	require.NotNil(t, freeRespRepo.lastLog)
	require.InDelta(t, 18.0, freeRespRepo.lastLog.TotalCost, 1e-8)
	require.InDelta(t, 18.0, freeRespRepo.lastLog.ActualCost, 1e-8)
}

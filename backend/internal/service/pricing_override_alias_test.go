//go:build unit

package service

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPricingOverride_NewAliasInheritsBeforeApplyingRates(t *testing.T) {
	svc := newPricingServiceWithOverride(t, `{
		"ops-input": {"alias_of":"base","input_cost_per_token":2e-6},
		"ops-placeholder": {"alias_of":"base","input_cost_per_token":2e-6},
		"ops-output": {"alias_of":"ops-input","output_cost_per_token":7e-6},
		"ops-zero": {"alias_of":"ops-output","input_cost_per_token":0,"cache_read_input_token_cost":0},
		"ops-image": {"alias_of":"base","output_cost_per_image":0.02},
		"ops-tokens": {"alias_of":"image-only","input_cost_per_token":2e-6,"output_cost_per_token":4e-6},
		"ops-base": {"input_cost_per_token":3e-6,"output_cost_per_token":5e-6},
		"ops-child": {"alias_of":"ops-base","output_cost_per_token":6e-6}
	}`)
	require.NoError(t, svc.loadPricingBytes("catalog.json", []byte(`{
		"base": {
			"input_cost_per_token":1e-6,"output_cost_per_token":4e-6,
			"cache_read_input_token_cost":1e-7,"output_cost_per_token_priority":8e-6,
			"supports_service_tier":true
		},
		"catalog-priced": {"alias_of":"base","input_cost_per_token":9e-6,"output_cost_per_token":10e-6},
		"image-only": {"output_cost_per_image":0.03},
		"ops-placeholder": null
	}`)))
	billing := NewBillingService(svc.cfg, svc)
	tokens := UsageTokens{InputTokens: 1_000_000, OutputTokens: 1_000_000}
	for _, tc := range []struct {
		name, target string
		total        float64
	}{
		{"ops-input", "base", 6},
		{"ops-placeholder", "base", 6},
		{"ops-output", "base", 9},
		{"ops-zero", "base", 7},
		{"ops-image", "base", 5},
		{"ops-tokens", "image-only", 6},
		{"ops-child", "ops-base", 9},
		{"base", "", 5},
		{"catalog-priced", "", 19},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cost, err := billing.CalculateCost(tc.name, tokens, 1)
			require.NoError(t, err)
			require.InDelta(t, tc.total, cost.TotalCost, 1e-9)
			require.Equal(t, tc.target, svc.pricingData[tc.name].aliasTarget)
		})
	}
	zero := svc.pricingData["ops-zero"]
	require.NotNil(t, zero)
	require.Zero(t, zero.CacheReadInputTokenCost)
	require.Equal(t, tokenPriceOverrides{input: true, output: true, cacheRead: true}, zero.priceOverrides)
	require.Equal(t, 8e-6, zero.OutputCostPerTokenPriority)
	require.True(t, zero.SupportsServiceTier)
	require.Equal(t, 0.02, svc.pricingData["ops-image"].OutputCostPerImage)
	require.Zero(t, svc.pricingData["base"].OutputCostPerImage)
	require.Equal(t, 0.03, svc.pricingData["ops-tokens"].OutputCostPerImage)
	require.True(t, svc.pricingData["image-only"].TokenPricingAbsent)
	require.Equal(t, 1e-7, svc.pricingData["base"].CacheReadInputTokenCost)
}

func TestPricingOverride_AliasKeepsLongContextAndExplicitZeros(t *testing.T) {
	svc := newPricingServiceWithOverride(t, `{
		"ops-tiered": {"alias_of":"gpt-5.4","output_cost_per_token":12e-6},
		"ops-flat": {"alias_of":"ops-tiered","long_context_input_token_threshold":0,"cache_creation_input_token_cost":0},
		"ops-invalid": {"alias_of":"ops-tiered","input_cost_per_token":"invalid"}
	}`)
	require.NoError(t, svc.loadPricingBytes("catalog.json", []byte(gpt55OverrideCatalogJSON)))
	tiered := svc.pricingData["ops-tiered"]
	require.NotNil(t, tiered)
	require.Equal(t, 272000, tiered.LongContextInputTokenThreshold)
	require.Equal(t, 2.0, tiered.LongContextInputCostMultiplier)
	require.Equal(t, 1.5, tiered.LongContextOutputCostMultiplier)
	flat := svc.pricingData["ops-flat"]
	require.NotNil(t, flat)
	require.Zero(t, flat.LongContextInputTokenThreshold)
	require.True(t, flat.CacheCreationInputTokenCostExplicit)
	require.Equal(t, 12e-6, flat.OutputCostPerToken)
	require.NotContains(t, svc.pricingData, "ops-invalid")
}

func TestPricingOverride_UnresolvedAliasCannotBecomePartialCard(t *testing.T) {
	svc := newPricingServiceWithOverride(t, `{
		"missing": {"alias_of":"unknown","input_cost_per_token":2e-6},
		"child": {"alias_of":"missing","output_cost_per_token":3e-6},
		"loop1": {"alias_of":"loop2","input_cost_per_token":1e-6},
		"loop2": {"alias_of":"loop1","output_cost_per_token":4e-6}
	}`)
	require.NoError(t, svc.loadPricingBytes("catalog.json", []byte(`{"base":{"input_cost_per_token":1e-6}}`)))
	require.Len(t, svc.pricingData, 1)
	require.Contains(t, svc.pricingData, "base")
}

func TestPricingOverride_NullBaseAcceptsObjectPatch(t *testing.T) {
	merged, ok := mergePricingOverrideEntry(json.RawMessage("null"), json.RawMessage(`{"output_cost_per_token":2e-6}`))
	require.True(t, ok)
	require.JSONEq(t, `{"output_cost_per_token":2e-6}`, string(merged))
	_, ok = mergePricingOverrideEntry(merged, json.RawMessage("null"))
	require.False(t, ok)
}

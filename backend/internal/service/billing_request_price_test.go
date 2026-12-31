//go:build unit

package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCalculateCostUnifiedExplicitFreeRequestPrice(t *testing.T) {
	svc := &BillingService{}
	for _, c := range []struct {
		name        string
		price, want float64
	}{{"regular", 0.03, 0.03}, {"zero", 0, 0}} {
		t.Run(c.name, func(t *testing.T) {
			tiers := []PricingInterval{{MinTokens: 0, PerRequestPrice: &c.price}}
			require.NoError(t, ValidateIntervals(tiers, BillingModePerRequest))
			resolved := &ResolvedPricing{Mode: BillingModePerRequest, DefaultPerRequestPrice: 0.07, RequestTiers: tiers}
			cost, err := svc.CalculateCostUnified(CostInput{Resolver: &ModelPricingResolver{}, Resolved: resolved, RateMultiplier: 1, RequestCount: 1, Tokens: UsageTokens{InputTokens: 1}})
			require.NoError(t, err)
			require.Equal(t, c.want, cost.ActualCost)
		})
	}
}

func TestCalculateCostUnifiedRequestPriceBoundaries(t *testing.T) {
	zero, base, limit := 0.0, 0.03, 10
	tiers := []PricingInterval{
		{MinTokens: 0, MaxTokens: &limit, TierLabel: "small", PerRequestPrice: &base},
		{MinTokens: 10, TierLabel: "large", PerRequestPrice: &zero},
	}
	svc := &BillingService{}
	for _, tc := range []struct {
		name, label string
		n           int
		want        float64
	}{
		{"no context fallback", "", 0, 0.07},
		{"upper inclusive", "", 10, 0.03},
		{"lower exclusive", "", 11, 0},
		{"size tier wins", "large", 1, 0},
		{"unknown tier uses context", "missing", 1, 0.03},
		{"unknown tier no context", "missing", 0, 0.07},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resolved := &ResolvedPricing{Mode: BillingModePerRequest, DefaultPerRequestPrice: 0.07, RequestTiers: tiers}
			cost, err := svc.CalculateCostUnified(CostInput{Resolver: &ModelPricingResolver{}, Resolved: resolved, RateMultiplier: 2, RequestCount: 3, SizeTier: tc.label, Tokens: UsageTokens{InputTokens: tc.n}})
			require.NoError(t, err)
			require.InDelta(t, 3*tc.want, cost.TotalCost, 1e-12)
			require.InDelta(t, 6*tc.want, cost.ActualCost, 1e-12)
		})
	}
}

func TestRequestContextValidationAndMediaIsolation(t *testing.T) {
	tiers := []PricingInterval{
		{TierLabel: "Custom-Square", PerRequestPrice: testPtrFloat64(0.9)},
		{TierLabel: "short", MaxTokens: testPtrInt(10), PerRequestPrice: testPtrFloat64(0.04)},
		{TierLabel: "long", MinTokens: 10, PerRequestPrice: testPtrFloat64(0)},
	}
	resolver := &ModelPricingResolver{}
	for _, mode := range []BillingMode{BillingModePerRequest, BillingModeImage, BillingModeVideo} {
		t.Run(string(mode), func(t *testing.T) {
			card := &ChannelModelPricing{BillingMode: mode, Intervals: tiers}
			require.NoError(t, ValidateIntervals(tiers, mode))
			resolved := &ResolvedPricing{Mode: mode}
			resolver.applyRequestTierOverrides(card, resolved)
			require.Equal(t, 0.9, resolver.GetRequestTierPrice(resolved, "custom-square"))
			require.False(t, resolvedHasConfiguredImagePrice(resolved, "unknown", 0))
			if mode == BillingModePerRequest {
				require.Equal(t, 0.04, resolver.GetRequestTierPriceByContext(resolved, 10))
				require.True(t, resolvedHasConfiguredImagePrice(resolved, "unknown", 11))
				require.Equal(t, "long", card.GetIntervalForContext(11).TierLabel)
			} else {
				require.Zero(t, resolver.GetRequestTierPriceByContext(resolved, 10))
				require.False(t, resolvedHasConfiguredImagePrice(resolved, "unknown", 11))
				require.Nil(t, card.GetIntervalForContext(11))
			}
		})
	}
	tiers[2].MinTokens = 9
	require.ErrorContains(t, ValidateIntervals(tiers, BillingModePerRequest), "overlap")
	require.NoError(t, ValidateIntervals(tiers, BillingModeImage))
	require.NoError(t, ValidateIntervals(tiers, BillingModeVideo))
}

func TestUnboundedTokenIntervalWithDisplayLabel(t *testing.T) {
	card := &ChannelModelPricing{
		BillingMode: BillingModeToken,
		Intervals:   []PricingInterval{{TierLabel: "all", InputPrice: testPtrFloat64(0.01)}},
	}
	require.NoError(t, ValidateIntervals(card.Intervals, card.BillingMode))
	require.Nil(t, card.GetIntervalForContext(0))
	require.Equal(t, &card.Intervals[0], card.GetIntervalForContext(1))
}

func TestPerRequestTiersIgnoreMissingPricesAndBlankLabels(t *testing.T) {
	price, limit := 0.30, 20
	card := &ChannelModelPricing{
		BillingMode: BillingModePerRequest,
		Intervals: []PricingInterval{
			{TierLabel: "stale", InputPrice: &price},
			{MaxTokens: &limit, PerRequestPrice: &price},
		},
	}
	require.NoError(t, ValidateIntervals(card.Intervals, card.BillingMode))
	resolved := &ResolvedPricing{Mode: card.BillingMode}
	resolver := &ModelPricingResolver{}
	resolver.applyRequestTierOverrides(card, resolved)
	require.Nil(t, card.GetTierByLabel("   "))
	require.Nil(t, requestTierPrice(resolved, "   "))
	require.Equal(t, price, resolver.GetRequestTierPriceByContext(resolved, limit))
	require.Nil(t, requestContextPrice(resolved, limit+1))
}

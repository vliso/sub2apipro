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

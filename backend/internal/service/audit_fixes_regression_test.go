//go:build unit

package service

import (
	"context"
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestComparePricingSnapshots_DetectsTierMaxTokensChange(t *testing.T) {
	max1 := 128000
	max2 := 200000
	price := 3.0

	oldP := SiteChangePricingSnapshot{
		BillingMode: "token",
		Tiers: []SiteChangePricingTier{
			{Label: "standard", MinTokens: 0, MaxTokens: &max1, Input: &price},
		},
	}
	newP := SiteChangePricingSnapshot{
		BillingMode: "token",
		Tiers: []SiteChangePricingTier{
			{Label: "standard", MinTokens: 0, MaxTokens: &max2, Input: &price},
		},
	}

	changed, dir := comparePricingSnapshots(oldP, newP)
	require.True(t, changed, "changing Tier.MaxTokens should be detected")
	require.Equal(t, SiteChangeDirectionMixed, dir)
}

func TestRedeemService_GenerateCodes_RejectsNaNInfAndUnknownType(t *testing.T) {
	svc := NewRedeemService(nil, nil, nil, nil, nil, nil, nil, nil)

	_, err := svc.GenerateCodes(context.Background(), GenerateCodesRequest{
		Count: 1,
		Value: math.NaN(),
		Type:  RedeemTypeBalance,
	})
	require.Error(t, err, "NaN value must be rejected")

	_, err = svc.GenerateCodes(context.Background(), GenerateCodesRequest{
		Count: 1,
		Value: math.Inf(1),
		Type:  RedeemTypeBalance,
	})
	require.Error(t, err, "Inf value must be rejected")

	_, err = svc.GenerateCodes(context.Background(), GenerateCodesRequest{
		Count: 1,
		Value: 10,
		Type:  "unknown_invalid_type",
	})
	require.Error(t, err, "unknown redeem type must be rejected")

	err = svc.CreateCode(context.Background(), &RedeemCode{
		Code:  "TEST-CODE-NAN",
		Type:  RedeemTypeBalance,
		Value: math.NaN(),
	})
	require.Error(t, err, "CreateCode must reject NaN")
}


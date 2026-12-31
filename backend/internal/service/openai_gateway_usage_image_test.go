//go:build unit

package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestOpenAIRecordUsageImageEvidenceAcrossTurns(t *testing.T) {
	const model = "image-test"
	gid := int64(9123)
	resolver := newOpenAIImageChannelPricingResolverForTest(t, gid, model, 3)
	svc := &OpenAIGatewayService{billingService: resolver.billingService, resolver: resolver}
	key := &APIKey{GroupID: &gid, Group: &Group{ID: gid, Platform: PlatformOpenAI, Hydrated: true}}
	for _, tc := range []struct {
		name                   string
		aggregate, first, last int
		want                   float64
	}{
		{"measured zero", 0, 0, 0, 0},
		{"aggregate only", 128, 0, 0, 3},
		{"longest turn only", 0, 128, 0, 3},
		{"shorter turn only", 0, 0, 128, 3},
		{"multiple turns billed once", 256, 128, 128, 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result := &OpenAIForwardResult{
				Model: model, Usage: OpenAIUsage{ImageOutputTokens: tc.aggregate},
				TurnUsages: []OpenAIUsage{
					{InputTokens: 300, ImageOutputTokens: tc.first},
					{InputTokens: 100, ImageOutputTokens: tc.last},
				},
			}
			cost, err := svc.calculateOpenAIRecordUsageCost(context.Background(), result, key,
				[]string{model}, 1.2, 1, 1, 1, result.Usage.billingUsageTokens(), "", nil, false, time.Time{})
			require.NoError(t, err)
			require.Equal(t, string(BillingModeImage), cost.BillingMode)
			require.InDelta(t, tc.want, cost.TotalCost, 1e-12)
			require.InDelta(t, tc.want*1.2, cost.ActualCost, 1e-12)
		})
	}
}

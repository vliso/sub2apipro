//go:build unit

package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGatewayRecordUsageGeminiGroundingSurcharge(t *testing.T) {
	const model, cheaper = "gemini-4-neon", "gemini-3.5-flash-lite"
	for _, tc := range []struct {
		name         string
		searchCount  int
		wantSearches int
	}{
		{"distinct grounding queries", 0, 3},
		{"explicit search count takes precedence", 2, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			logs := &openAIRecordUsageLogRepoStub{inserted: true}
			users := &openAIRecordUsageUserRepoStub{}
			svc := newGatewayRecordUsageServiceForTest(logs, users, &openAIRecordUsageSubRepoStub{})
			svc.resolver = NewModelPricingResolver(nil, svc.billingService)
			group := &Group{
				ID: 23, Platform: PlatformGemini, Hydrated: true, Status: StatusActive,
				RateMultiplier: 2, SearchPricePer1k: f64p(14),
				ModelPricing: []ChannelModelPricing{
					{Models: []string{model}, BillingMode: BillingModeToken, InputPrice: f64p(3e-6)},
					{Models: []string{cheaper}, BillingMode: BillingModeToken, InputPrice: f64p(0.3e-6)},
				},
			}
			err := svc.RecordUsage(context.Background(), &RecordUsageInput{
				Result: &ForwardResult{
					Model: model, UpstreamResponseModel: cheaper, RequestID: "grounding",
					Usage: ClaudeUsage{InputTokens: 1000}, UpstreamPriceMultiplier: 1.5,
					SearchCount: tc.searchCount, geminiGroundingQueryCount: 3,
				},
				APIKey: &APIKey{ID: 41, GroupID: &group.ID, Group: group},
				User:   &User{ID: 42}, Account: &Account{ID: 43, Platform: PlatformGemini},
				ChannelUsageFields: ChannelUsageFields{
					ChannelID: 9, OriginalModel: model, ChannelMappedModel: model,
					BillingModelSource: BillingModelSourceResponse,
				},
			})
			require.NoError(t, err)
			// The group card and search surcharge are final rates. Neither is
			// discounted by response-model substitution or marked up by Vertex.
			want := 0.003 + float64(tc.wantSearches)*0.014
			require.NotNil(t, logs.lastLog)
			require.InDelta(t, want, logs.lastLog.TotalCost, 1e-12)
			require.InDelta(t, want*2, logs.lastLog.ActualCost, 1e-12)
			require.InDelta(t, want*2, users.lastAmount, 1e-12)
		})
	}
}

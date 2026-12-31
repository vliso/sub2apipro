//go:build unit

package service

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

// A fallback sync must keep the off-peak base. Billing applies the weekday peak once.
func TestFallbackCatalogDeepSeekRates(t *testing.T) {
	bs := newFallbackPricingBillingServiceForTest(t)
	resolver := NewModelPricingResolver(nil, bs)
	for _, model := range []string{"deepseek-flash", "deepseek-v4-flash", "deepseek-v4-flash-vision-exp", "deepseek-v4-pro"} {
		t.Run(model, func(t *testing.T) {
			card := bs.pricingService.GetIdentifiedModelPricing(model)
			require.NotNil(t, card)
			// TestDeepseekPricingFileMatchesOfficialRates independently checks each base rate.
			base := 1000*card.InputCostPerToken + 500*card.OutputCostPerToken + 800*card.CacheReadInputTokenCost
			require.Positive(t, base)

			weekday := time.Date(2026, 12, 28, 2, 0, 0, 0, time.UTC)
			for _, slot := range []struct {
				at     time.Time
				factor float64
			}{
				{weekday, 2},
				{weekday.Add(10 * time.Hour), 1},
				{time.Date(2027, 1, 1, 2, 0, 0, 0, time.UTC), 1}, // New Year's Day
			} {
				cost, err := bs.CalculateCostUnified(CostInput{
					Ctx: t.Context(), Model: model, Resolver: resolver, RateMultiplier: 1,
					Tokens:    UsageTokens{InputTokens: 1000, OutputTokens: 500, CacheReadTokens: 800},
					PricingAt: slot.at,
				})
				require.NoError(t, err)
				require.InDelta(t, base*slot.factor, cost.ActualCost, 1e-12, "at %v", slot.at)
			}
		})
	}
}

func TestFallbackCatalogO4MiniFlexCachePrecision(t *testing.T) {
	bs := newFallbackPricingBillingServiceForTest(t)
	raw, err := os.ReadFile(bs.cfg.Pricing.FallbackFile)
	require.NoError(t, err)
	// Billing derives Flex from the standard rate. Keep the bundled field at full precision.
	flex := gjson.GetBytes(raw, "o4-mini.cache_read_input_token_cost_flex").Float()
	require.Positive(t, flex)
	const hits = 1_000_000
	cost, err := bs.CalculateCostWithServiceTier("o4-mini", UsageTokens{CacheReadTokens: hits}, 1, "flex")
	require.NoError(t, err)
	require.InDelta(t, hits*flex, cost.ActualCost, 1e-12)
}

func TestFallbackCatalogGeminiLatestBilling(t *testing.T) {
	bs := newFallbackPricingBillingServiceForTest(t)
	resolver := NewModelPricingResolver(nil, bs)
	enabled := true
	for _, model := range []string{"gemini-pro-latest", "gemini-flash-latest", "gemini-flash-lite-latest"} {
		t.Run(model, func(t *testing.T) {
			card := bs.pricingService.GetIdentifiedModelPricing(model)
			require.NotNil(t, card)
			require.Positive(t, card.InputCostPerToken)
			require.Positive(t, card.CacheReadInputTokenCost)
			require.Positive(t, card.OutputCostPerToken)
			// Cache reads count toward the 200k threshold. Output tokens do not.
			for _, hits := range []int{10000, 10001} {
				cost, err := bs.CalculateCostUnified(CostInput{
					Ctx: t.Context(), Model: "models/" + model, Resolver: resolver, RateMultiplier: 1,
					Tokens:                    UsageTokens{InputTokens: 190000, CacheReadTokens: hits, OutputTokens: 500},
					LongContextBillingEnabled: &enabled,
				})
				require.NoError(t, err)
				long := model == "gemini-pro-latest" && hits > 10000
				input := 190000*card.InputCostPerToken + float64(hits)*card.CacheReadInputTokenCost
				output := 500 * card.OutputCostPerToken
				if long {
					input *= 2
					output *= 1.5
				}
				require.Equal(t, long, cost.LongContextBillingApplied)
				require.InDelta(t, input+output, cost.ActualCost, 1e-12)
			}
		})
	}
}

func TestFallbackCatalogGeminiImageUnits(t *testing.T) {
	bs := newFallbackPricingBillingServiceForTest(t)
	for _, model := range []string{"gemini-2.0-flash-exp-image-generation", "gemini-3.1-flash-lite-image"} {
		t.Run(model, func(t *testing.T) {
			card := bs.pricingService.GetIdentifiedModelPricing(model)
			require.NotNil(t, card)
			require.Positive(t, card.OutputCostPerImage)
			cost := bs.CalculateImageCost(model, "1K", 3, nil, 0.5)
			require.InDelta(t, 3*card.OutputCostPerImage*0.5, cost.ActualCost, 1e-12)
		})
	}
}

func TestFallbackCatalogAudioUsesGroupUnits(t *testing.T) {
	bs := newFallbackPricingBillingServiceForTest(t)
	gw := &OpenAIGatewayService{billingService: bs, resolver: NewModelPricingResolver(nil, bs)}
	tts, stt, realtime := 12.0, 0.4, 0.08
	key := &APIKey{Group: &Group{ID: 1, Platform: PlatformOpenAI,
		AudioTTSPricePerMillionChars: &tts, AudioSTTPricePerHour: &stt, AudioRealtimePricePerMin: &realtime,
	}}
	for _, tc := range []struct {
		model, mode string
		units, want float64
	}{
		{"gpt-4o-mini-tts", "tts", 0.1, 1.2},
		{"gpt-4o-mini-transcribe", "stt", 0.5, 0.2},
		{"gpt-realtime-2", "realtime", 2, 0.16},
	} {
		t.Run(tc.model, func(t *testing.T) {
			require.NotNil(t, bs.pricingService.GetIdentifiedModelPricing(tc.model))
			result := &OpenAIForwardResult{Model: tc.model, AudioUsage: &AudioUsage{Mode: tc.mode, DurationOrUnits: tc.units}}
			// A response may also report tokens. They must not be charged a second time.
			cost, err := gw.calculateOpenAIRecordUsageCost(t.Context(), result, key, []string{tc.model},
				2, 1, 1, 1, UsageTokens{InputTokens: 3000, OutputTokens: 800}, "", nil, false, time.Time{})
			require.NoError(t, err)
			require.Equal(t, string(BillingModePerRequest), cost.BillingMode)
			require.InDelta(t, tc.want, cost.ActualCost, 1e-12)
		})
	}
}

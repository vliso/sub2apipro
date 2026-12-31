package service

import (
	"context"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/timezone"
	"github.com/stretchr/testify/require"
)

func TestRound4_B01_GPT55AndGPT54ProPricingWithPricingService(t *testing.T) {
	t.Run("missing catalog entries do not shadow gpt-5.5/pro with gpt-5.4", func(t *testing.T) {
		ps := &PricingService{
			pricingData: map[string]*LiteLLMModelPricing{
				"gpt-5.4": {
					InputCostPerToken:       2.5e-6,
					OutputCostPerToken:      1.5e-5,
					CacheReadInputTokenCost: 2.5e-7,
					LiteLLMProvider:         "openai",
					Mode:                    "chat",
				},
			},
		}
		bs := NewBillingService(nil, ps)

		p55, err := bs.GetModelPricing("gpt-5.5")
		require.NoError(t, err)
		require.InDelta(t, 5e-6, p55.InputPricePerToken, 1e-12)
		require.InDelta(t, 3e-5, p55.OutputPricePerToken, 1e-12)

		p55Pro, err := bs.GetModelPricing("gpt-5.5-pro")
		require.NoError(t, err)
		require.InDelta(t, 3e-5, p55Pro.InputPricePerToken, 1e-12)
		require.InDelta(t, 1.8e-4, p55Pro.OutputPricePerToken, 1e-12)

		p54Pro, err := bs.GetModelPricing("gpt-5.4-pro")
		require.NoError(t, err)
		require.InDelta(t, 3e-5, p54Pro.InputPricePerToken, 1e-12)
		require.InDelta(t, 1.8e-4, p54Pro.OutputPricePerToken, 1e-12)
	})

	t.Run("hyphenated dated pro snapshots keep pro pricing", func(t *testing.T) {
		ps := &PricingService{
			pricingData: map[string]*LiteLLMModelPricing{
				"gpt-5.4": {
					InputCostPerToken:  2.5e-6,
					OutputCostPerToken: 1.5e-5,
					LiteLLMProvider:    "openai",
					Mode:               "chat",
				},
				"gpt-5.4-pro": {
					InputCostPerToken:  3e-5,
					OutputCostPerToken: 1.8e-4,
					LiteLLMProvider:    "openai",
					Mode:               "responses",
				},
				"gpt-5.5": {
					InputCostPerToken:  5e-6,
					OutputCostPerToken: 3e-5,
					LiteLLMProvider:    "openai",
					Mode:               "chat",
				},
				"gpt-5.5-pro": {
					InputCostPerToken:  3e-5,
					OutputCostPerToken: 1.8e-4,
					LiteLLMProvider:    "openai",
					Mode:               "responses",
				},
			},
		}
		bs := NewBillingService(nil, ps)

		for _, model := range []string{
			"gpt-5.5-pro-2026-09-01",
			"gpt-5.4-pro-2026-09-01",
			"gpt-5.5-pro-preview",
			"gpt-5.4-pro-preview",
		} {
			p, err := bs.GetModelPricing(model)
			require.NoError(t, err, model)
			require.InDelta(t, 3e-5, p.InputPricePerToken, 1e-12, model)
			require.InDelta(t, 1.8e-4, p.OutputPricePerToken, 1e-12, model)
		}

		p55Dated, err := bs.GetModelPricing("gpt-5.5-2026-09-01")
		require.NoError(t, err)
		require.InDelta(t, 5e-6, p55Dated.InputPricePerToken, 1e-12)
		require.InDelta(t, 3e-5, p55Dated.OutputPricePerToken, 1e-12)
	})
}

func TestRound4_B02_8KImageFallbackOnExisting1K2K4KPriceCard(t *testing.T) {
	f64 := func(v float64) *float64 { return &v }
	tiers124 := []PricingInterval{
		{MinTokens: 0, TierLabel: "1K", PerRequestPrice: f64(0.03)},
		{MinTokens: 0, TierLabel: "2K", PerRequestPrice: f64(0.06)},
		{MinTokens: 0, TierLabel: "4K", PerRequestPrice: f64(0.12)},
	}

	// Pure size labels with no explicit token bounds must not consume a context lookup.
	require.Nil(t, FindMatchingInterval(tiers124, 5000))

	groupID := int64(9401)
	model := "gemini-3-pro-image"
	resolver := newOpenAITokenImageChannelPricingResolverForTest(t, groupID, model)
	cached, ok := resolver.channelService.cache.Load().(*channelCache)
	require.True(t, ok)
	cached.pricingByGroupModel[channelModelKey{groupID: groupID, model: model}] = &ChannelModelPricing{
		BillingMode: BillingModeImage,
		Intervals:   tiers124,
	}

	t.Run("channel image card missing 8K falls back to system 8K price instead of 1K or $0", func(t *testing.T) {
		group := &Group{
			ID:                   groupID,
			Platform:             PlatformGemini,
			Status:               StatusActive,
			Hydrated:             true,
			AllowImageGeneration: true,
			ImageCountBilling:    true,
		}
		apiKey := &APIKey{ID: 1, GroupID: &groupID, Group: group}
		gw := &GatewayService{billingService: resolver.billingService, resolver: resolver}
		oa := &OpenAIGatewayService{billingService: resolver.billingService, resolver: resolver}

		expected := resolver.billingService.CalculateImageCost(model, "8K", 1, nil, 1.0)
		require.Greater(t, expected.TotalCost, 0.2)

		gwCost := gw.calculateRecordUsageCost(context.Background(), &ForwardResult{
			Model: model, ImageCount: 1, ImageSize: "8K", ImageEndpoint: true,
			Usage: ClaudeUsage{InputTokens: 5000},
		}, apiKey, model, 1, 1, time.Time{})
		require.InDelta(t, expected.TotalCost, gwCost.TotalCost, 1e-12)

		oaCost := oa.calculateOpenAIImageCost(context.Background(), model, apiKey, &OpenAIForwardResult{
			Model: model, ImageCount: 1, ImageSize: "8K", ImageEndpoint: true,
		}, 1)
		require.InDelta(t, expected.TotalCost, oaCost.TotalCost, 1e-12)

		// An unmatched media tier must not re-enter per-request pricing as a token card.
		group.ImageCountBilling = false
		mixed := gw.calculateRecordUsageCost(context.Background(), &ForwardResult{
			Model: model, ImageCount: 1, ImageSize: "8K", Usage: ClaudeUsage{InputTokens: 5000},
		}, apiKey, model, 1, 1, time.Time{})
		require.InDelta(t, expected.TotalCost, mixed.TotalCost, 1e-12)
	})

	t.Run("group model_pricing card missing 8K falls back to Group.ImagePrice8K", func(t *testing.T) {
		price8k := 0.35
		group := &Group{
			ID:                   groupID,
			Platform:             PlatformGemini,
			Status:               StatusActive,
			Hydrated:             true,
			AllowImageGeneration: true,
			ImageCountBilling:    true,
			ImagePrice8K:         &price8k,
			ModelPricing: []ChannelModelPricing{
				{
					Models:      []string{model},
					BillingMode: BillingModeImage,
					Intervals:   tiers124,
				},
			},
		}
		apiKey := &APIKey{ID: 2, GroupID: &groupID, Group: group}
		gw := &GatewayService{billingService: resolver.billingService, resolver: resolver}
		oa := &OpenAIGatewayService{billingService: resolver.billingService, resolver: resolver}

		gwCost := gw.calculateRecordUsageCost(context.Background(), &ForwardResult{
			Model: model, ImageCount: 1, ImageSize: "8K", ImageEndpoint: true,
		}, apiKey, model, 1, 1, time.Time{})
		require.InDelta(t, 0.35, gwCost.TotalCost, 1e-12)

		oaCost := oa.calculateOpenAIImageCost(context.Background(), model, apiKey, &OpenAIForwardResult{
			Model: model, ImageCount: 1, ImageSize: "8K", ImageEndpoint: true,
		}, 1)
		require.InDelta(t, 0.35, oaCost.TotalCost, 1e-12)
	})

	t.Run("explicit free 8K tier still bills $0", func(t *testing.T) {
		group := &Group{
			ID:                   groupID,
			Platform:             PlatformGemini,
			Status:               StatusActive,
			Hydrated:             true,
			AllowImageGeneration: true,
			ImageCountBilling:    true,
			ModelPricing: []ChannelModelPricing{
				{
					Models:      []string{model},
					BillingMode: BillingModeImage,
					Intervals: append(append([]PricingInterval(nil), tiers124...), PricingInterval{
						MinTokens: 0, TierLabel: "8K", PerRequestPrice: f64(0),
					}),
				},
			},
		}
		apiKey := &APIKey{ID: 3, GroupID: &groupID, Group: group}
		gw := &GatewayService{billingService: resolver.billingService, resolver: resolver}
		gwCost := gw.calculateRecordUsageCost(context.Background(), &ForwardResult{
			Model: model, ImageCount: 1, ImageSize: "8K", ImageEndpoint: true,
		}, apiKey, model, 1, 1, time.Time{})
		require.InDelta(t, 0.0, gwCost.TotalCost, 1e-12)
	})
}

func TestPerRequestImageContextAgreesAcrossGateways(t *testing.T) {
	const model = "gemini-3-pro-image"
	id := int64(9403)
	resolver := newOpenAITokenImageChannelPricingResolverForTest(t, id, model)
	gw := &GatewayService{billingService: resolver.billingService, resolver: resolver}
	oa := &OpenAIGatewayService{billingService: resolver.billingService, resolver: resolver}
	limit, small, large := 10, 0.23, 0.37
	group := &Group{
		ID: id, Platform: PlatformGemini, Status: StatusActive, Hydrated: true,
		AllowImageGeneration: true, ImageCountBilling: true,
		ModelPricing: []ChannelModelPricing{{
			Models: []string{model}, BillingMode: BillingModePerRequest,
			Intervals: []PricingInterval{
				{TierLabel: "short", MaxTokens: &limit, PerRequestPrice: &small},
				{TierLabel: "long", MinTokens: limit, PerRequestPrice: &large},
			},
		}},
	}
	key := &APIKey{ID: 1, GroupID: &id, Group: group}
	ctx := context.Background()
	// Claude reports cache reads separately, OpenAI includes them in input_tokens.
	for _, tc := range []struct {
		total int
		want  float64
	}{{10, small}, {11, large}} {
		gwCost := gw.calculateImageCost(ctx, &ForwardResult{
			Model: model, ImageCount: 1, ImageSize: "8K", ImageEndpoint: true,
			Usage: ClaudeUsage{InputTokens: tc.total - 2, CacheReadInputTokens: 2},
		}, key, model, 1)
		oaCost := oa.calculateOpenAIImageCost(ctx, model, key, &OpenAIForwardResult{
			Model: model, ImageCount: 1, ImageSize: "8K", ImageEndpoint: true,
			Usage: OpenAIUsage{InputTokens: tc.total, CacheReadInputTokens: 2},
		}, 1)
		require.InDelta(t, tc.want, gwCost.TotalCost, 1e-12)
		require.InDelta(t, tc.want, oaCost.TotalCost, 1e-12)
	}
}

func TestRound4_B06_CalculateTokenCostForRequest_PreservesServiceTierAndPricingAt(t *testing.T) {
	bs := NewBillingService(nil, nil)

	// Without Group/Resolver, ServiceTier="priority" on gpt-5.5 must bill 2.5x ($12.50 / 1M input), not $5.00.
	costPriority, err := bs.CalculateTokenCostForRequest(TokenCostRequest{
		Model:          "gpt-5.5",
		Tokens:         UsageTokens{InputTokens: 1_000_000},
		RateMultiplier: 1.0,
		ServiceTier:    "priority",
	})
	require.NoError(t, err)
	require.InDelta(t, 12.5, costPriority.TotalCost, 1e-9)

	// Without Group/Resolver, DeepSeek PricingAt during weekday peak UTC (02:00 UTC Monday) must be 2x off-peak Sunday.
	peakAt := time.Date(2026, 9, 14, 2, 0, 0, 0, time.UTC)    // Monday 02:00 UTC (peak)
	offPeakAt := time.Date(2026, 9, 13, 2, 0, 0, 0, time.UTC) // Sunday 02:00 UTC (off-peak)

	peakCost, err := bs.CalculateTokenCostForRequest(TokenCostRequest{
		Model:          "deepseek-v4-pro",
		Tokens:         UsageTokens{InputTokens: 1_000_000},
		RateMultiplier: 1.0,
		PricingAt:      peakAt,
	})
	require.NoError(t, err)

	offPeakCost, err := bs.CalculateTokenCostForRequest(TokenCostRequest{
		Model:          "deepseek-v4-pro",
		Tokens:         UsageTokens{InputTokens: 1_000_000},
		RateMultiplier: 1.0,
		PricingAt:      offPeakAt,
	})
	require.NoError(t, err)
	require.InDelta(t, offPeakCost.TotalCost*2, peakCost.TotalCost, 1e-9)
}

func TestRound4_B14_GeminiHeliumPerQueryGrounding(t *testing.T) {
	require.True(t, geminiPerQueryGrounding("gemini-helium"))
	require.True(t, geminiPerQueryGrounding("gemini-helium-high"))
	require.True(t, geminiPerQueryGrounding("models/gemini-helium"))
	require.True(t, geminiPerQueryGrounding("gemini-3-pro-preview"))
	require.False(t, geminiPerQueryGrounding("gemini-2.5-pro"))
}

func TestRound4_B15_AudioZeroDurationAndNonPeakMultiplierConsistency(t *testing.T) {
	f64 := func(v float64) *float64 { return &v }
	groupID := int64(9402)
	model := "tts-1"
	resolver := newOpenAITokenImageChannelPricingResolverForTest(t, groupID, model)
	cached, ok := resolver.channelService.cache.Load().(*channelCache)
	require.True(t, ok)
	cached.pricingByGroupModel[channelModelKey{groupID: groupID, model: model}] = &ChannelModelPricing{
		BillingMode:     BillingModePerRequest,
		PerRequestPrice: f64(0.05),
		Intervals: []PricingInterval{
			{TierLabel: "tts", PerRequestPrice: f64(0.05)},
		},
	}

	ctx := context.Background()
	for _, tc := range []struct {
		name                         string
		enabled                      bool
		hour                         int
		peak, units, base, wantToken float64
	}{
		{"ordinary", false, 12, 2, 2, 1.5, 1.5},
		{"before", true, 9, 2, 2, 1.5, 1.5},
		{"start", true, 10, 2, 2, 1.5, 3},
		{"end", true, 14, 2, 2, 1.5, 1.5},
		{"discount", true, 12, 0.5, 2, 1.5, 0.75},
		{"zero units", true, 12, 2, 0, 1.5, 3},
		{"free group", true, 12, 2, 2, 0, 0},
		{"free peak", true, 12, 0, 2, 1.5, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			group := &Group{
				ID: groupID, Platform: PlatformOpenAI, Status: StatusActive, Hydrated: true,
				RateMultiplier: tc.base, PeakRateEnabled: tc.enabled,
				PeakStart: "10:00", PeakEnd: "14:00", PeakRateMultiplier: tc.peak,
				ImageRateIndependent: true, ImageRateMultiplier: 4,
			}
			if tc.enabled {
				group.SubscriptionType = SubscriptionTypeSubscription
			}
			require.NoError(t, ValidatePeakRateConfig(group.SubscriptionType,
				group.PeakRateEnabled, group.PeakStart, group.PeakEnd, group.PeakRateMultiplier))
			key := &APIKey{ID: 10, GroupID: &groupID, Group: group}
			gw := &GatewayService{billingService: resolver.billingService, resolver: resolver}
			oa := &OpenAIGatewayService{billingService: resolver.billingService, resolver: resolver}
			at := time.Date(2026, 9, 14, tc.hour, 0, 0, 0, timezone.Location())
			tokenRate, imageRate, _ := gw.recordUsageMultipliers(ctx, key, nil, at, &ForwardResult{})
			require.Equal(t, tc.wantToken, tokenRate)
			require.Equal(t, 4.0, imageRate)

			audio := &AudioUsage{Mode: "tts", DurationOrUnits: tc.units}
			quote := gw.QuoteUsageCost(ctx, &RecordUsageInput{
				Result: &ForwardResult{Model: model, AudioUsage: audio}, APIKey: key, PricingAt: at,
			})
			cost, err := oa.calculateOpenAIRecordUsageCost(ctx,
				&OpenAIForwardResult{Model: model, AudioUsage: audio}, key, []string{model},
				tokenRate, imageRate, tc.base, tc.base, UsageTokens{}, "", nil, false, at)
			require.NoError(t, err)
			require.InDelta(t, 0.05*tc.units, cost.TotalCost, 1e-12)
			require.InDelta(t, 0.05*tc.units*tc.base, cost.ActualCost, 1e-12)
			require.InDelta(t, cost.ActualCost, quote, 1e-12)
		})
	}
}

func TestAudioQuoteUsesUserRateDuringFreePeak(t *testing.T) {
	groupID := int64(11)
	group := &Group{
		ID: groupID, RateMultiplier: 1.5, SubscriptionType: SubscriptionTypeSubscription,
		PeakRateEnabled: true, PeakStart: "10:00", PeakEnd: "14:00", PeakRateMultiplier: 0,
		ImageRateIndependent: true, ImageRateMultiplier: 4,
	}
	userRate := 0.75
	gw := &GatewayService{
		billingService:    NewBillingService(nil, nil),
		userGroupRateRepo: &userGroupRateResolverRepoStub{rate: &userRate},
	}
	audio := &AudioUsage{Mode: "tts", DurationOrUnits: 2}
	input := &RecordUsageInput{
		Result: &ForwardResult{Model: "tts-1", AudioUsage: audio},
		APIKey: &APIKey{ID: 10, GroupID: &groupID, Group: group}, User: &User{ID: 2},
		PricingAt: time.Date(2026, 9, 14, 12, 0, 0, 0, timezone.Location()),
	}
	base := gw.billingService.CalculateAudioCost(audio.Mode, audio.DurationOrUnits, nil, 1)
	require.Positive(t, base.TotalCost)
	require.InDelta(t, base.TotalCost*userRate, gw.QuoteUsageCost(context.Background(), input), 1e-12)
}

func TestOpenAIUsageLoggedRateMatchesBillingMode(t *testing.T) {
	id := int64(9402)
	group := &Group{
		ID: id, Platform: PlatformOpenAI, Status: StatusActive, Hydrated: true, RateMultiplier: 1.5,
		SubscriptionType: SubscriptionTypeSubscription, PeakRateEnabled: true,
		PeakStart: "10:00", PeakEnd: "14:00", PeakRateMultiplier: 2,
	}
	for _, tc := range []struct {
		name   string
		result OpenAIForwardResult
		rate   float64
	}{
		{"audio", OpenAIForwardResult{Model: "tts-1", AudioUsage: &AudioUsage{Mode: "tts", DurationOrUnits: 2}}, 1.5},
		{"search", OpenAIForwardResult{Model: "gpt-5.1", WebSearchCalls: 1}, 1.5},
		{"token", OpenAIForwardResult{Model: "gpt-5.1", Usage: OpenAIUsage{InputTokens: 100}}, 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			usage := &openAIRecordUsageLogRepoStub{inserted: true}
			svc := newOpenAIRecordUsageServiceWithBillingRepoForTest(usage, &openAIRecordUsageBillingRepoStub{},
				&openAIRecordUsageUserRepoStub{}, &openAIRecordUsageSubRepoStub{}, nil)
			tc.result.RequestID = "billing_" + tc.name
			err := svc.RecordUsage(context.Background(), &OpenAIRecordUsageInput{
				Result: &tc.result,
				APIKey: &APIKey{ID: 10, GroupID: &id, Group: group},
				User:   &User{ID: 2}, Account: &Account{ID: 3, Platform: PlatformOpenAI},
				PricingAt: time.Date(2026, 9, 14, 12, 0, 0, 0, timezone.Location()),
			})
			require.NoError(t, err)
			require.NotNil(t, usage.lastLog)
			row := usage.lastLog
			require.Positive(t, row.TotalCost)
			require.InDelta(t, row.TotalCost*tc.rate, row.ActualCost, 1e-12)
			require.Equal(t, tc.rate, row.RateMultiplier)
		})
	}
}

//go:build unit

package service

import (
	"context"
	"math"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

func newFallbackPricingBillingServiceForTest(t *testing.T) *BillingService {
	t.Helper()
	cfg := &config.Config{
		Pricing: config.PricingConfig{
			DataDir:      t.TempDir(),
			FallbackFile: "../../resources/model-pricing/model_prices_and_context_window.json",
		},
	}
	ps := NewPricingService(cfg, nil)
	require.NoError(t, ps.useFallbackPricing())
	return NewBillingService(cfg, ps)
}

func TestNeonBilling_IncidentReplayAndTierNormalization(t *testing.T) {
	bs := newFallbackPricingBillingServiceForTest(t)

	// 任务 01 真实事故样本：gemini-4-neon-high，输入 566,130，输出 5,434，倍率 0.5
	// 基础价：input $3/MTok (3e-6)，output $15/MTok (15e-6)
	// 标准费用 = 566130*3e-6 + 5434*15e-6 = 1.69839 + 0.08151 = 1.77990 USD
	// 0.5 倍实收 = 0.88995 USD
	cost, err := bs.CalculateTokenCostForRequest(TokenCostRequest{
		Ctx:   context.Background(),
		Model: "gemini-4-neon-high",
		Tokens: UsageTokens{
			InputTokens:  566130,
			OutputTokens: 5434,
		},
		RateMultiplier: 0.5,
	})
	require.NoError(t, err)
	require.InDelta(t, 1.77990, cost.TotalCost, 1e-8)
	require.InDelta(t, 0.88995, cost.ActualCost, 1e-8)

	// 覆盖官方 4 个思考档位 + 基础名
	for _, model := range []string{
		"gemini-4-neon",
		"gemini-4-neon-low",
		"gemini-4-neon-medium",
		"gemini-4-neon-high",
		"gemini-4-neon-xhigh",
	} {
		c, err := bs.CalculateTokenCostForRequest(TokenCostRequest{
			Ctx:            context.Background(),
			Model:          model,
			Tokens:         UsageTokens{InputTokens: 1000, OutputTokens: 1000},
			RateMultiplier: 1.0,
		})
		require.NoError(t, err, "model %s should resolve pricing", model)
		require.InDelta(t, 0.018, c.TotalCost, 1e-8, "model %s expected $0.018 per 1k in + 1k out", model)
	}

	// 未知后缀不得继承基础价（防止未审核型号静默沿用旧价）
	for _, unknown := range []string{
		"gemini-4-neon-ultra",
		"gemini-4-neon-turbo",
		"gemini-4-neon-cyber-permissive",
	} {
		_, err := bs.CalculateTokenCostForRequest(TokenCostRequest{
			Ctx:            context.Background(),
			Model:          unknown,
			Tokens:         UsageTokens{InputTokens: 1000, OutputTokens: 1000},
			RateMultiplier: 1.0,
		})
		require.Error(t, err, "unknown Neon suffix %s must not inherit base pricing", unknown)
	}

	// 对照组 Argon High / Carbon High 保持原价不变
	argonCost, err := bs.CalculateTokenCostForRequest(TokenCostRequest{
		Ctx:            context.Background(),
		Model:          "gemini-4-argon-high",
		Tokens:         UsageTokens{InputTokens: 566130, OutputTokens: 5434},
		RateMultiplier: 0.5,
	})
	require.NoError(t, err)
	require.InDelta(t, 2.3732, argonCost.TotalCost, 1e-4)
	require.InDelta(t, 1.1866, argonCost.ActualCost, 1e-4)
}

func TestNeonBilling_ExactGroupPricingOverridesBaseAlias(t *testing.T) {
	bs := newFallbackPricingBillingServiceForTest(t)
	resolver := NewModelPricingResolver(nil, bs)

	inPrice := 5e-6   // $5 / MTok
	outPrice := 25e-6 // $25 / MTok
	group := &Group{
		ID: 42,
		ModelPricing: []ChannelModelPricing{
			{
				Models:      []string{"gemini-4-neon-high"},
				BillingMode: BillingModeToken,
				InputPrice:  &inPrice,
				OutputPrice: &outPrice,
			},
		},
	}

	// 精确配置 gemini-4-neon-high 时应命中分组精确价 ($5/$25)，而非基础回退价 ($3/$15)
	highCost, err := bs.CalculateTokenCostForRequest(TokenCostRequest{
		Ctx:            context.Background(),
		Model:          "gemini-4-neon-high",
		Group:          group,
		Tokens:         UsageTokens{InputTokens: 1_000_000, OutputTokens: 1_000_000},
		RateMultiplier: 1.0,
		Resolver:       resolver,
	})
	require.NoError(t, err)
	require.InDelta(t, 30.0, highCost.TotalCost, 1e-8)

	// 同分组下 gemini-4-neon-low 未配置精确价，走基础回退价 ($3/$15)
	lowCost, err := bs.CalculateTokenCostForRequest(TokenCostRequest{
		Ctx:            context.Background(),
		Model:          "gemini-4-neon-low",
		Group:          group,
		Tokens:         UsageTokens{InputTokens: 1_000_000, OutputTokens: 1_000_000},
		RateMultiplier: 1.0,
		Resolver:       resolver,
	})
	require.NoError(t, err)
	require.InDelta(t, 18.0, lowCost.TotalCost, 1e-8)
}

func TestDeepSeekPeakPricing_AppliedOnceAcrossUTCBoundaries(t *testing.T) {
	bs := newFallbackPricingBillingServiceForTest(t)

	// 验证工作日 UTC 边界点与周末：仅在允许窗口应用一次峰值倍率，避免重复加价
	cases := []struct {
		name string
		at   time.Time
	}{
		{"weekday_0059", time.Date(2026, 12, 28, 0, 59, 0, 0, time.UTC)},
		{"weekday_0100", time.Date(2026, 12, 28, 1, 0, 0, 0, time.UTC)},
		{"weekday_0359", time.Date(2026, 12, 28, 3, 59, 0, 0, time.UTC)},
		{"weekday_0400", time.Date(2026, 12, 28, 4, 0, 0, 0, time.UTC)},
		{"weekday_0559", time.Date(2026, 12, 28, 5, 59, 0, 0, time.UTC)},
		{"weekday_0600", time.Date(2026, 12, 28, 6, 0, 0, 0, time.UTC)},
		{"weekday_0959", time.Date(2026, 12, 28, 9, 59, 0, 0, time.UTC)},
		{"weekday_1000", time.Date(2026, 12, 28, 10, 0, 0, 0, time.UTC)},
		{"weekend_0500", time.Date(2026, 12, 27, 5, 0, 0, 0, time.UTC)},
	}

	// 低谷基价：deepseek-v4-pro input 0.66 + output 1.98 = 2.64 USD / 1M+1M
	// 高峰（2x）最高不超过 5.28 USD / 1M+1M，绝不应出现 4x (10.56) 重复加价
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cost, err := bs.CalculateTokenCostForRequest(TokenCostRequest{
				Ctx:            context.Background(),
				Model:          "deepseek-v4-pro",
				Tokens:         UsageTokens{InputTokens: 1_000_000, OutputTokens: 1_000_000},
				RateMultiplier: 1.0,
				PricingAt:      tc.at,
			})
			require.NoError(t, err)
			require.False(t, math.IsNaN(cost.TotalCost) || math.IsInf(cost.TotalCost, 0))
			require.GreaterOrEqual(t, cost.TotalCost, 2.639999, "cost must not drop below off-peak base")
			require.LessOrEqual(t, cost.TotalCost, 5.280001, "peak multiplier must never be applied twice")
		})
	}
}

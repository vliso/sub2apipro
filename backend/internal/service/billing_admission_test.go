//go:build unit

package service

import (
	"context"
	"math"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/tlsfingerprint"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type countingHTTPUpstream struct {
	calls atomic.Int64
}

func (u *countingHTTPUpstream) Do(_ *http.Request, _ string, _ int64, _ int) (*http.Response, error) {
	u.calls.Add(1)
	return nil, http.ErrHandlerTimeout
}

func (u *countingHTTPUpstream) DoWithTLS(_ *http.Request, _ string, _ int64, _ int, _ *tlsfingerprint.Profile) (*http.Response, error) {
	u.calls.Add(1)
	return nil, http.ErrHandlerTimeout
}

func TestBillingAdmission_T01_UnknownNeonSuffixRejectedBeforeUpstream(t *testing.T) {
	gin.SetMode(gin.TestMode)
	bs := newFallbackPricingBillingServiceForTest(t)
	resolver := NewModelPricingResolver(nil, bs)
	admission := NewBillingAdmissionService(bs, resolver)

	upstream := &countingHTTPUpstream{}
	svc := &AntigravityGatewayService{
		httpUpstream: upstream,
	}
	svc.SetBillingAdmission(admission)

	account := &Account{
		ID:       101,
		Name:     "antigravity-test",
		Platform: PlatformAntigravity,
		Type:     AccountTypeOAuth,
		Credentials: map[string]any{
			"model_mapping": map[string]any{
				"gemini-4-neon-ultra": "gemini-4-neon-ultra",
			},
		},
	}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/chat/completions", nil)

	body := []byte(`{"model":"gemini-4-neon-ultra","messages":[{"role":"user","content":"hi"}]}`)
	_, err := svc.ForwardAsChatCompletions(context.Background(), c, account, body, nil)
	require.Error(t, err)
	require.Equal(t, http.StatusBadRequest, w.Code)
	require.Contains(t, w.Body.String(), BillingAdmissionReasonModelNotPriced)
	require.Equal(t, int64(0), upstream.calls.Load(), "unpriced model must NEVER trigger upstream HTTP calls")
}

func TestBillingAdmission_T03_T04_T12_PricingAndMarginGuards(t *testing.T) {
	bs := newFallbackPricingBillingServiceForTest(t)
	resolver := NewModelPricingResolver(nil, bs)
	admission := NewBillingAdmissionService(bs, resolver)

	// T12: 已核准的 gemini-4-neon-high 付费放行
	dNeon := admission.EvaluateTokenAdmission(context.Background(), BillingAdmissionInput{
		Model:          "gemini-4-neon-high",
		RateMultiplier: 0.5,
	})
	require.Equal(t, BillingAdmissionPaidAllow, dNeon.Action)
	require.Equal(t, BillingAdmissionReasonOK, dNeon.ReasonCode)

	// T04: 折后倒挂拒绝（Neon 基础输入 $3/MTok，倍率 0.5 -> 折后 $1.5/MTok；若采购成本 $2.0/MTok、目标毛利 20% -> 倒挂）
	highCost := 2e-6
	dInverted := admission.EvaluateTokenAdmission(context.Background(), BillingAdmissionInput{
		Model:                     "gemini-4-neon-high",
		RateMultiplier:            0.5,
		UpstreamInputCostPerToken: &highCost,
		MinMarginRatio:            0.2,
	})
	require.Equal(t, BillingAdmissionReject, dInverted.Action)
	require.Equal(t, BillingAdmissionReasonCostInverted, dInverted.ReasonCode)
	require.Equal(t, http.StatusBadRequest, dInverted.HTTPStatus)

	// T04: 非法 NaN / 负数 / 意外零价拒绝
	nanRate := math.NaN()
	zeroRate := 0.0
	groupNaN := &Group{
		ID: 10,
		ModelPricing: []ChannelModelPricing{
			{Models: []string{"bad-nan-model"}, BillingMode: BillingModeToken, InputPrice: &nanRate},
			{Models: []string{"zero-unauth-model"}, BillingMode: BillingModeToken, InputPrice: &zeroRate, OutputPrice: &zeroRate},
		},
	}
	dNaN := admission.EvaluateTokenAdmission(context.Background(), BillingAdmissionInput{
		Model: "bad-nan-model",
		Group: groupNaN,
	})
	require.Equal(t, BillingAdmissionReject, dNaN.Action)
	require.Equal(t, BillingAdmissionReasonInvalidPricing, dNaN.ReasonCode)

	dZero := admission.EvaluateTokenAdmission(context.Background(), BillingAdmissionInput{
		Model: "zero-unauth-model",
		Group: groupNaN,
	})
	require.Equal(t, BillingAdmissionReject, dZero.Action)
	require.Equal(t, BillingAdmissionReasonInvalidPricing, dZero.ReasonCode)

	// 显式授权免费则允许走 AuthorizedAllow
	dFree := admission.EvaluateTokenAdmission(context.Background(), BillingAdmissionInput{
		Model:          "zero-unauth-model",
		Group:          groupNaN,
		AuthorizedFree: true,
	})
	require.Equal(t, BillingAdmissionAuthorizedAllow, dFree.Action)

	// T03: 空价格目录且无独立价卡 -> 返回 503 billing_unavailable
	emptyPS := NewPricingService(&config.Config{Pricing: config.PricingConfig{DataDir: t.TempDir()}}, nil)
	emptyBS := NewBillingService(&config.Config{}, emptyPS)
	emptyAdmission := NewBillingAdmissionService(emptyBS, NewModelPricingResolver(nil, emptyBS))
	dEmpty := emptyAdmission.EvaluateTokenAdmission(context.Background(), BillingAdmissionInput{
		Model: "gemini-4-neon-high",
	})
	require.Equal(t, BillingAdmissionReject, dEmpty.Action)
	require.Equal(t, BillingAdmissionReasonBillingUnavailable, dEmpty.ReasonCode)
	require.Equal(t, http.StatusServiceUnavailable, dEmpty.HTTPStatus)
}

func TestBillingAdmission_B03_NaNRequestTiersIntervalsAndNativeAntigravityGuards(t *testing.T) {
	gin.SetMode(gin.TestMode)
	bs := newFallbackPricingBillingServiceForTest(t)
	resolver := NewModelPricingResolver(nil, bs)
	admission := NewBillingAdmissionService(bs, resolver)

	// 1. NaN MinMarginRatio and NaN/negative RateMultiplier must reject instead of bypassing
	cost := 1e-6
	dNaNMargin := admission.EvaluateTokenAdmission(context.Background(), BillingAdmissionInput{
		Model:                     "gemini-4-neon-high",
		RateMultiplier:            1.0,
		MinMarginRatio:            math.NaN(),
		UpstreamInputCostPerToken: &cost,
	})
	require.Equal(t, BillingAdmissionReject, dNaNMargin.Action)
	require.Equal(t, BillingAdmissionReasonInvalidPricing, dNaNMargin.ReasonCode)

	dNaNMult := admission.EvaluateTokenAdmission(context.Background(), BillingAdmissionInput{
		Model:          "gemini-4-neon-high",
		RateMultiplier: math.NaN(),
	})
	require.Equal(t, BillingAdmissionReject, dNaNMult.Action)
	require.Equal(t, BillingAdmissionReasonInvalidPricing, dNaNMult.ReasonCode)

	// 2. Per-request mode with zero default & zero/nil tier price or +Inf must reject
	zero := 0.0
	infPrice := math.Inf(1)
	pos := 0.000002
	neg := -0.000001
	groupBad := &Group{
		ID: 11,
		ModelPricing: []ChannelModelPricing{
			{
				Models:          []string{"bad-req-model"},
				BillingMode:     BillingModePerRequest,
				PerRequestPrice: &zero,
				Intervals:       []PricingInterval{{MinTokens: 0, PerRequestPrice: &zero}},
			},
			{
				Models:          []string{"inf-req-model"},
				BillingMode:     BillingModePerRequest,
				PerRequestPrice: &infPrice,
			},
		},
	}
	dBadReq := admission.EvaluateTokenAdmission(context.Background(), BillingAdmissionInput{
		Model: "bad-req-model",
		Group: groupBad,
	})
	require.Equal(t, BillingAdmissionReject, dBadReq.Action)
	require.Contains(t, []string{BillingAdmissionReasonModelNotPriced, BillingAdmissionReasonInvalidPricing}, dBadReq.ReasonCode)

	dInfReq := admission.EvaluateTokenAdmission(context.Background(), BillingAdmissionInput{
		Model: "inf-req-model",
		Group: groupBad,
	})
	require.Equal(t, BillingAdmissionReject, dInfReq.Action)
	require.Equal(t, BillingAdmissionReasonInvalidPricing, dInfReq.ReasonCode)

	// Multi-interval token cards are resolved via ChannelService (Group token cards intentionally strip intervals).
	badMult := -0.5
	channelResolver := newResolverWithChannel(t, []ChannelModelPricing{
		{
			Platform:    "anthropic",
			Models:      []string{"bad-multi-interval"},
			BillingMode: BillingModeToken,
			Intervals: []PricingInterval{
				{MinTokens: 0, InputPrice: &pos, OutputPrice: &pos},
				{MinTokens: 128000, InputPrice: &neg, OutputPrice: &pos},
			},
		},
		{
			Platform:    "anthropic",
			Models:      []string{"claude-sonnet-4"},
			BillingMode: BillingModeToken,
			Intervals: []PricingInterval{
				{MinTokens: 0, InputMultiplier: &badMult},
			},
		},
	})
	channelAdmission := NewBillingAdmissionService(bs, channelResolver)

	dBadInterval := channelAdmission.EvaluateTokenAdmission(context.Background(), BillingAdmissionInput{
		Model:   "bad-multi-interval",
		GroupID: groupIDPtr(),
	})
	require.Equal(t, BillingAdmissionReject, dBadInterval.Action)
	require.Equal(t, BillingAdmissionReasonInvalidPricing, dBadInterval.ReasonCode)

	dBadIntervalMult := channelAdmission.EvaluateTokenAdmission(context.Background(), BillingAdmissionInput{
		Model:   "claude-sonnet-4",
		GroupID: groupIDPtr(),
	})
	require.Equal(t, BillingAdmissionReject, dBadIntervalMult.Action)
	require.Equal(t, BillingAdmissionReasonInvalidPricing, dBadIntervalMult.ReasonCode)

	// 3. Antigravity native Claude / Gemini / Upstream paths must reject unpriced models with 0 upstream HTTP calls
	upstream := &countingHTTPUpstream{}
	svc := &AntigravityGatewayService{httpUpstream: upstream}
	svc.SetBillingAdmission(admission)

	account := &Account{
		ID:       102,
		Name:     "antigravity-native-test",
		Platform: PlatformAntigravity,
		Type:     AccountTypeOAuth,
		Credentials: map[string]any{
			"base_url": "https://upstream.example.com",
			"api_key":  "sk-test",
			"model_mapping": map[string]any{
				"gemini-4-neon-ultra": "gemini-4-neon-ultra",
			},
		},
	}

	// Native Claude Forward
	wClaude := httptest.NewRecorder()
	cClaude, _ := gin.CreateTestContext(wClaude)
	cClaude.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", nil)
	_, err := svc.Forward(context.Background(), cClaude, account, []byte(`{"model":"gemini-4-neon-ultra","messages":[{"role":"user","content":"hi"}]}`), false)
	require.Error(t, err)
	require.Equal(t, http.StatusBadRequest, wClaude.Code)
	require.Equal(t, int64(0), upstream.calls.Load())

	// Native Gemini ForwardGemini
	wGemini := httptest.NewRecorder()
	cGemini, _ := gin.CreateTestContext(wGemini)
	cGemini.Request = httptest.NewRequest(http.MethodPost, "/v1beta/models/gemini-4-neon-ultra:generateContent", nil)
	_, err = svc.ForwardGemini(context.Background(), cGemini, account, "gemini-4-neon-ultra", "generateContent", false, []byte(`{"contents":[]}`), false)
	require.Error(t, err)
	require.Equal(t, http.StatusBadRequest, wGemini.Code)
	require.Equal(t, int64(0), upstream.calls.Load())

	// Native Upstream ForwardUpstream
	wUp := httptest.NewRecorder()
	cUp, _ := gin.CreateTestContext(wUp)
	cUp.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", nil)
	_, err = svc.ForwardUpstream(context.Background(), cUp, account, []byte(`{"model":"gemini-4-neon-ultra","messages":[{"role":"user","content":"hi"}]}`))
	require.Error(t, err)
	require.Equal(t, http.StatusBadRequest, wUp.Code)
	require.Equal(t, int64(0), upstream.calls.Load())
}

func TestBillingAdmission_RequestModeMixedZeroTiersAndAuthorizedFree(t *testing.T) {
	bs := newFallbackPricingBillingServiceForTest(t)
	resolver := NewModelPricingResolver(nil, bs)
	admission := NewBillingAdmissionService(bs, resolver)

	zero := 0.0
	pos := 0.05
	group := &Group{
		ID: 55,
		ModelPricing: []ChannelModelPricing{
			{
				Models:      []string{"mixed-req-tier"},
				BillingMode: BillingModePerRequest,
				Intervals: []PricingInterval{
					{MinTokens: 0, PerRequestPrice: &zero},
					{MinTokens: 64000, PerRequestPrice: &pos},
				},
			},
			{
				Models:          []string{"all-zero-req-tier"},
				BillingMode:     BillingModePerRequest,
				PerRequestPrice: &zero,
				Intervals:       []PricingInterval{{MinTokens: 0, PerRequestPrice: &zero}},
			},
		},
	}

	// Mixed $0 + >$0 request tiers must be allowed for regular paid users (aligns with 3e243aeda).
	dMixed := admission.EvaluateTokenAdmission(context.Background(), BillingAdmissionInput{
		Model: "mixed-req-tier",
		Group: group,
	})
	require.Equal(t, BillingAdmissionPaidAllow, dMixed.Action)

	// Explicit all-$0 tier is rejected for regular paid users...
	dPaidZero := admission.EvaluateTokenAdmission(context.Background(), BillingAdmissionInput{
		Model: "all-zero-req-tier",
		Group: group,
	})
	require.Equal(t, BillingAdmissionReject, dPaidZero.Action)

	// ...but explicitly allowed when AuthorizedFree or ActiveSubscription!
	dAuthFree := admission.EvaluateTokenAdmission(context.Background(), BillingAdmissionInput{
		Model:          "all-zero-req-tier",
		Group:          group,
		AuthorizedFree: true,
	})
	require.Equal(t, BillingAdmissionAuthorizedAllow, dAuthFree.Action)

	dSub := admission.EvaluateTokenAdmission(context.Background(), BillingAdmissionInput{
		Model:              "all-zero-req-tier",
		Group:              group,
		ActiveSubscription: true,
	})
	require.Equal(t, BillingAdmissionAuthorizedAllow, dSub.Action)
}

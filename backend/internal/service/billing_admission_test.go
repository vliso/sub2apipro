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

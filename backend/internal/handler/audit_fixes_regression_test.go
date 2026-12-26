//go:build unit

package handler

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestExchangeRateCache_ColdStartFailureShortBackoff(t *testing.T) {
	var cache rateCache
	t0 := time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)

	first := cache.get(t0, func(time.Time) (displayRates, error) {
		return displayRates{}, errors.New("temporary network glitch")
	})
	require.Nil(t, first.Rates)

	// 1 分钟后上游恢复，空缓存冷启动不应锁死 10 分钟
	recovered := cache.get(t0.Add(1*time.Minute), func(time.Time) (displayRates, error) {
		return displayRates{Date: "2026-12-26", Rates: map[string]float64{"EUR": 0.92}}, nil
	})
	require.NotNil(t, recovered.Rates)
	require.Equal(t, 0.92, recovered.Rates["EUR"])
}

func TestSiteChangeHandler_Clear_NilBodyDoesNotPanic(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := NewSiteChangeHandler(service.NewSiteChangeService(nil, nil), nil, nil)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/admin/site-changes?mode=before&before_days=30", nil)
	req.Body = nil
	c.Request = req

	require.NotPanics(t, func() {
		h.Clear(c)
	})
}

func TestAPIKeyUpdate_RejectsPastExpiresAt(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := NewAPIKeyHandler(nil)

	past := time.Now().Add(-24 * time.Hour).UTC().Format(time.RFC3339)
	body := `{"expires_at":"` + past + `"}`

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPut, "/api/v1/keys/1", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Params = gin.Params{{Key: "id", Value: "1"}}
	c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 1})

	// 修复前会跳过过去时间校验并继续调用 nil apiKeyService 导致 panic；修复后应直接返回 400
	require.NotPanics(t, func() {
		h.Update(c)
	})
	require.Equal(t, http.StatusBadRequest, w.Code)
}

func TestApplyWeChatPaymentResumeClaimsForUser_RejectsMismatchedUser(t *testing.T) {
	req := CreateOrderRequest{PaymentType: "wxpay"}
	claims := &service.WeChatPaymentResumeClaims{
		UserID:      101,
		OpenID:      "openid-user-101",
		PaymentType: "wxpay",
	}

	// 跨用户使用必须拒绝
	err := applyWeChatPaymentResumeClaimsForUser(&req, claims, 202)
	require.Error(t, err)

	// 本人使用允许通过
	err = applyWeChatPaymentResumeClaimsForUser(&req, claims, 101)
	require.NoError(t, err)
	require.Equal(t, "openid-user-101", req.OpenID)

	// 历史无 UserID 的旧 token 保持兼容
	legacyReq := CreateOrderRequest{PaymentType: "wxpay"}
	err = applyWeChatPaymentResumeClaimsForUser(&legacyReq, &service.WeChatPaymentResumeClaims{
		OpenID:      "openid-legacy",
		PaymentType: "wxpay",
	}, 202)
	require.NoError(t, err)
}

func TestPaymentWebhookHandler_NilBodyAndOversizedBody(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := NewPaymentWebhookHandler(nil, nil)

	// 1. POST Body == nil 不得 panic，应返回 400
	w1 := httptest.NewRecorder()
	c1, _ := gin.CreateTestContext(w1)
	req1 := httptest.NewRequest(http.MethodPost, "/api/v1/payment/webhook/stripe", nil)
	req1.Body = nil
	c1.Request = req1
	require.NotPanics(t, func() {
		h.StripeWebhook(c1)
	})
	require.Equal(t, http.StatusBadRequest, w1.Code)

	// 2. Body > 1MB 应直接返回 413 Payload Too Large，而非静默截断进入后续流程
	w2 := httptest.NewRecorder()
	c2, _ := gin.CreateTestContext(w2)
	oversized := strings.Repeat("a", maxWebhookBodySize+10)
	c2.Request = httptest.NewRequest(http.MethodPost, "/api/v1/payment/webhook/stripe", strings.NewReader(oversized))
	require.NotPanics(t, func() {
		h.StripeWebhook(c2)
	})
	require.Equal(t, http.StatusRequestEntityTooLarge, w2.Code)

	// 3. 仅明确为 ErrProviderNotFound 且非微信渠道时才返回 200 ack；DB 超时等瞬时错误禁止 ack
	require.True(t, shouldAckWebhookProviderLookupError("alipay", payment.ErrProviderNotFound))
	require.False(t, shouldAckWebhookProviderLookupError("wxpay", payment.ErrProviderNotFound))
	require.False(t, shouldAckWebhookProviderLookupError("alipay", errors.New("dial tcp: i/o timeout")))
	require.False(t, shouldAckWebhookProviderLookupError("stripe", errors.New("context deadline exceeded")))
}



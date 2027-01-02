package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/gin-gonic/gin"
)

// PaymentWebhookHandler handles payment provider webhook callbacks.
type PaymentWebhookHandler struct {
	paymentService *service.PaymentService
	registry       *payment.Registry
}

// maxWebhookBodySize is the maximum allowed webhook request body size (1 MB).
const maxWebhookBodySize = 1 << 20

// webhookLogTruncateLen is the maximum length of raw body logged on verify failure.
const webhookLogTruncateLen = 200

const (
	// maxWebhookRedactJSONBytes caps full JSON decode/redact in debug logging so large
	// unauthenticated payloads cannot amplify CPU/heap allocations on verify failures.
	maxWebhookRedactJSONBytes = 64 << 10 // 64 KB
	maxWebhookJSONRedactDepth = 16
)

var fallbackJSONSecretRe = regexp.MustCompile(`(?i)("(?:[^"]*(?:secret|token|signature)[^"]*|sign|key|password|authorization)"\s*:\s*)"[^"]*"`)

// NewPaymentWebhookHandler creates a new PaymentWebhookHandler.
func NewPaymentWebhookHandler(paymentService *service.PaymentService, registry *payment.Registry) *PaymentWebhookHandler {
	return &PaymentWebhookHandler{
		paymentService: paymentService,
		registry:       registry,
	}
}

func isSensitiveWebhookKey(k string) bool {
	lower := strings.ToLower(strings.TrimSpace(k))
	return lower == "sign" ||
		lower == "key" ||
		lower == "password" ||
		lower == "authorization" ||
		strings.Contains(lower, "secret") ||
		strings.Contains(lower, "token") ||
		strings.Contains(lower, "signature")
}

func redactJSONValue(v any, depth int) any {
	if depth > maxWebhookJSONRedactDepth {
		return "[TRUNCATED_DEPTH]"
	}
	switch val := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(val))
		for k, item := range val {
			if isSensitiveWebhookKey(k) {
				out[k] = "[REDACTED]"
			} else {
				out[k] = redactJSONValue(item, depth+1)
			}
		}
		return out
	case []any:
		out := make([]any, len(val))
		for i, item := range val {
			out[i] = redactJSONValue(item, depth+1)
		}
		return out
	default:
		return v
	}
}

func redactAndTruncateWebhookBody(raw string, maxRunes int) string {
	// Redact sensitive fields in JSON payloads or query/form parameters before logging.
	trimmed := strings.TrimSpace(raw)
	cleaned := raw
	if strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "[") {
		var parsed any
		if len(trimmed) <= maxWebhookRedactJSONBytes && json.Unmarshal([]byte(trimmed), &parsed) == nil {
			if encoded, mErr := json.Marshal(redactJSONValue(parsed, 0)); mErr == nil {
				cleaned = string(encoded)
			}
		} else {
			// Fallback redaction for malformed or oversized JSON bodies so secrets never leak in logs.
			cleaned = fallbackJSONSecretRe.ReplaceAllString(trimmed, `$1"[REDACTED]"`)
		}
	} else if vals, err := url.ParseQuery(raw); err == nil && len(vals) > 0 && strings.Contains(raw, "=") {
		for k := range vals {
			if isSensitiveWebhookKey(k) {
				vals.Set(k, "[REDACTED]")
			}
		}
		cleaned = vals.Encode()
	}
	if maxRunes > 0 && utf8.RuneCountInString(cleaned) > maxRunes {
		return string([]rune(cleaned)[:maxRunes]) + "...(truncated)"
	}
	return cleaned
}

// EasyPayNotify handles EasyPay payment notifications.
// POST /api/v1/payment/webhook/easypay
func (h *PaymentWebhookHandler) EasyPayNotify(c *gin.Context) {
	h.handleNotify(c, payment.TypeEasyPay)
}

// EasyPayV2Notify handles EasyPay V2 (RSA) payment notifications.
// GET/POST /api/v1/payment/webhook/easypay_v2
func (h *PaymentWebhookHandler) EasyPayV2Notify(c *gin.Context) {
	h.handleNotify(c, payment.TypeEasyPayV2)
}

// AlipayNotify handles Alipay payment notifications.
// POST /api/v1/payment/webhook/alipay
func (h *PaymentWebhookHandler) AlipayNotify(c *gin.Context) {
	h.handleNotify(c, payment.TypeAlipay)
}

// WxpayNotify handles WeChat Pay payment notifications.
// POST /api/v1/payment/webhook/wxpay
func (h *PaymentWebhookHandler) WxpayNotify(c *gin.Context) {
	h.handleNotify(c, payment.TypeWxpay)
}

// StripeWebhook handles Stripe webhook events.
// POST /api/v1/payment/webhook/stripe
func (h *PaymentWebhookHandler) StripeWebhook(c *gin.Context) {
	h.handleNotify(c, payment.TypeStripe)
}

// AirwallexWebhook 处理空中云汇 Webhook 事件。
// POST /api/v1/payment/webhook/airwallex
func (h *PaymentWebhookHandler) AirwallexWebhook(c *gin.Context) {
	h.handleNotify(c, payment.TypeAirwallex)
}

// handleNotify is the shared logic for all provider webhook handlers.
func (h *PaymentWebhookHandler) handleNotify(c *gin.Context, providerKey string) {
	var rawBody string
	if c.Request == nil {
		c.String(http.StatusBadRequest, "invalid request")
		return
	}
	if c.Request.Method == http.MethodGet {
		// GET callbacks (e.g. EasyPay) pass params as URL query string
		rawBody = c.Request.URL.RawQuery
	} else {
		if c.Request.Body == nil {
			c.String(http.StatusBadRequest, "missing request body")
			return
		}
		body, err := io.ReadAll(io.LimitReader(c.Request.Body, maxWebhookBodySize+1))
		if err != nil {
			slog.Error("[Payment Webhook] failed to read body", "provider", providerKey, "error", err)
			c.String(http.StatusBadRequest, "failed to read body")
			return
		}
		if len(body) > maxWebhookBodySize {
			slog.Warn("[Payment Webhook] body exceeds limit", "provider", providerKey, "maxBytes", maxWebhookBodySize)
			c.String(http.StatusRequestEntityTooLarge, "request body too large")
			return
		}
		rawBody = string(body)
	}

	// Extract out_trade_no to look up the order's specific provider instance.
	// This is needed when multiple instances of the same provider exist (e.g. multiple EasyPay accounts).
	outTradeNo := extractOutTradeNo(rawBody, providerKey)

	providers, err := h.paymentService.GetWebhookProviders(c.Request.Context(), providerKey, outTradeNo)
	if err != nil {
		slog.Warn("[Payment Webhook] provider lookup failed", "provider", providerKey, "outTradeNo", outTradeNo, "error", err)
		if providerKey == payment.TypeWxpay {
			c.String(http.StatusBadRequest, "verify failed")
			return
		}
		// Only ack when the provider is genuinely not configured; transient DB/context
		// failures must return 503 so the payment gateway retries instead of dropping paid orders.
		if shouldAckWebhookProviderLookupError(providerKey, err) {
			writeSuccessResponse(c, providerKey)
			return
		}
		c.String(http.StatusServiceUnavailable, "provider lookup temporarily unavailable")
		return
	}

	headers := make(map[string]string)
	for k := range c.Request.Header {
		headers[strings.ToLower(k)] = c.GetHeader(k)
	}

	verifiedProvider, notification, err := verifyNotificationWithProviders(c.Request.Context(), providers, rawBody, headers)
	if err != nil {
		slog.Error("[Payment Webhook] verify failed", "provider", providerKey, "error", err, "method", c.Request.Method, "bodyLen", len(rawBody))
		if slog.Default().Enabled(c.Request.Context(), slog.LevelDebug) {
			truncatedBody := redactAndTruncateWebhookBody(rawBody, webhookLogTruncateLen)
			slog.Debug("[Payment Webhook] verify failed body", "provider", providerKey, "rawBody", truncatedBody)
		}
		c.String(http.StatusBadRequest, "verify failed")
		return
	}

	resolvedProviderKey := verifiedProvider.ProviderKey()

	// nil notification means irrelevant event (e.g. Stripe non-payment event); return success.
	if notification == nil {
		writeSuccessResponse(c, resolvedProviderKey)
		return
	}

	if err := h.paymentService.ConfirmNotificationUpstream(c.Request.Context(), verifiedProvider, notification); err != nil {
		slog.Error("[Payment Webhook] upstream confirmation failed", "provider", resolvedProviderKey, "outTradeNo", notification.OrderID, "tradeNo", notification.TradeNo, "error", err)
		c.String(http.StatusBadGateway, "confirm failed")
		return
	}

	if err := h.paymentService.HandlePaymentNotification(c.Request.Context(), notification, resolvedProviderKey); err != nil {
		// Unknown order: ack with 2xx so the provider stops retrying. This
		// guards against foreign environments whose webhook endpoints are
		// (mis)configured to point at us — without a 2xx, the provider will
		// retry for days and spam our error logs. We still emit a WARN so the
		// event is discoverable in logs.
		if errors.Is(err, service.ErrOrderNotFound) {
			slog.Warn("[Payment Webhook] unknown order, acking to stop retries",
				"provider", resolvedProviderKey,
				"outTradeNo", notification.OrderID,
				"tradeNo", notification.TradeNo,
			)
			writeSuccessResponse(c, resolvedProviderKey)
			return
		}
		slog.Error("[Payment Webhook] handle notification failed", "provider", resolvedProviderKey, "error", err)
		c.String(http.StatusInternalServerError, "handle failed")
		return
	}

	writeSuccessResponse(c, resolvedProviderKey)
}

// extractOutTradeNo parses the webhook body to find the out_trade_no.
// This allows looking up the correct provider instance before verification.
func extractOutTradeNo(rawBody, providerKey string) string {
	switch providerKey {
	case payment.TypeEasyPay, payment.TypeEasyPayV2, payment.TypeAlipay:
		values, err := url.ParseQuery(rawBody)
		if err == nil {
			return values.Get("out_trade_no")
		}
	case payment.TypeStripe:
		var payload struct {
			Data struct {
				Object struct {
					Metadata map[string]string `json:"metadata"`
				} `json:"object"`
			} `json:"data"`
		}
		if err := json.Unmarshal([]byte(rawBody), &payload); err == nil {
			return strings.TrimSpace(payload.Data.Object.Metadata["orderId"])
		}
	case payment.TypeAirwallex:
		var payload struct {
			Data struct {
				Object struct {
					MerchantOrderID string `json:"merchant_order_id"`
				} `json:"object"`
			} `json:"data"`
		}
		if err := json.Unmarshal([]byte(rawBody), &payload); err == nil {
			return strings.TrimSpace(payload.Data.Object.MerchantOrderID)
		}
	}
	// For other providers (Stripe, Alipay direct, WxPay direct), the registry
	// typically has only one instance, so no instance lookup is needed.
	return ""
}

// verifyNotificationWithProviders returns the provider instance that verified
// the notification so later steps (upstream confirmation) use the same
// merchant configuration.
func verifyNotificationWithProviders(ctx context.Context, providers []payment.Provider, rawBody string, headers map[string]string) (payment.Provider, *payment.PaymentNotification, error) {
	var lastErr error
	for _, provider := range providers {
		if provider == nil {
			continue
		}
		notification, err := provider.VerifyNotification(ctx, rawBody, headers)
		if err != nil {
			lastErr = err
			continue
		}
		return provider, notification, nil
	}
	if lastErr != nil {
		return nil, nil, lastErr
	}
	return nil, nil, fmt.Errorf("no webhook provider could verify notification")
}

// wxpaySuccessResponse is the JSON response expected by WeChat Pay webhook.
type wxpaySuccessResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// WeChat Pay webhook success response constants.
const (
	wxpaySuccessCode    = "SUCCESS"
	wxpaySuccessMessage = "成功"
)

// shouldAckWebhookProviderLookupError returns true only when a non-WeChat
// provider is genuinely unconfigured (ErrProviderNotFound). Transient DB or
// context errors must NOT be acked with 200 so payment gateways can retry.
func shouldAckWebhookProviderLookupError(providerKey string, err error) bool {
	if providerKey == payment.TypeWxpay {
		return false
	}
	return errors.Is(err, payment.ErrProviderNotFound)
}

// writeSuccessResponse 返回各支付服务商要求的成功响应。
// 微信支付需要 JSON {"code":"SUCCESS","message":"成功"}；
// Stripe 和空中云汇接受空 200，其它服务商接受纯文本 "success"。
func writeSuccessResponse(c *gin.Context, providerKey string) {
	switch providerKey {
	case payment.TypeWxpay:
		c.JSON(http.StatusOK, wxpaySuccessResponse{Code: wxpaySuccessCode, Message: wxpaySuccessMessage})
	case payment.TypeStripe, payment.TypeAirwallex:
		c.String(http.StatusOK, "")
	default:
		c.String(http.StatusOK, "success")
	}
}

package provider

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func generateTestRSAKeyPair(t *testing.T) (*rsa.PrivateKey, *rsa.PublicKey) {
	t.Helper()
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	return priv, &priv.PublicKey
}

func encodePKCS8PEM(t *testing.T, priv *rsa.PrivateKey) string {
	t.Helper()
	der, err := x509.MarshalPKCS8PrivateKey(priv)
	require.NoError(t, err)
	return string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))
}

func encodeRawBase64Pub(t *testing.T, pub *rsa.PublicKey) string {
	t.Helper()
	der, err := x509.MarshalPKIXPublicKey(pub)
	require.NoError(t, err)
	return base64.StdEncoding.EncodeToString(der)
}

func TestEasyPayV2KeyFormatsAndFactory(t *testing.T) {
	merchantPriv, _ := generateTestRSAKeyPair(t)
	_, platformPub := generateTestRSAKeyPair(t)

	// Supports raw Base64 platform public key (copied directly from merchant panel)
	// and PKCS#1 raw Base64 private key.
	pkcs1Raw := base64.StdEncoding.EncodeToString(x509.MarshalPKCS1PrivateKey(merchantPriv))
	cfg := map[string]string{
		"pid":               "1140",
		"privateKey":        pkcs1Raw,
		"platformPublicKey": encodeRawBase64Pub(t, platformPub),
		"apiBase":           "https://pay.example.com/api/pay/create",
		"notifyUrl":         "https://site.example.com/api/v1/payment/webhook/easypay_v2",
		"returnUrl":         "https://site.example.com/payment/result",
	}

	prov, err := CreateProvider(payment.TypeEasyPayV2, "2", cfg)
	require.NoError(t, err)
	assert.Equal(t, payment.TypeEasyPayV2, prov.ProviderKey())

	ep2, ok := prov.(*EasyPayV2)
	require.True(t, ok, "expected EasyPayV2 provider, got %T", prov)
	assert.Equal(t, "https://pay.example.com", ep2.apiBase())
}

func TestEasyPayV2CreateQueryVerifyRefundClose(t *testing.T) {
	merchantPriv, merchantPub := generateTestRSAKeyPair(t)
	platformPriv, platformPub := generateTestRSAKeyPair(t)

	signAsPlatform := func(resp map[string]string) []byte {
		sig, err := easyPayV2Sign(resp, platformPriv)
		require.NoError(t, err)
		resp["sign"] = sig
		resp["sign_type"] = "RSA"
		raw, err := json.Marshal(resp)
		require.NoError(t, err)
		return raw
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.NoError(t, r.ParseForm())
		got := make(map[string]string, len(r.PostForm))
		for k := range r.PostForm {
			got[k] = r.PostForm.Get(k)
		}
		require.Equal(t, "RSA", got["sign_type"])
		require.NoError(t, easyPayV2VerifySign(got, merchantPub, got["sign"]))
		require.NotEmpty(t, got["timestamp"])

		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/pay/create":
			assert.Equal(t, "web", got["method"])
			assert.Equal(t, "pc", got["device"])
			assert.Contains(t, []string{"wxpay", "alipay"}, got["type"])
			if got["out_trade_no"] == "empty_payment_info" {
				_, _ = w.Write(signAsPlatform(map[string]string{
					"code": "0", "trade_no": "empty", "pay_type": "qrcode", "pay_info": "", "timestamp": "1735100001",
				}))
				return
			}
			if got["out_trade_no"] == "fallback_404_order" {
				http.NotFound(w, r)
				return
			}
			_, _ = w.Write(signAsPlatform(map[string]string{
				"code":      "0",
				"trade_no":  "EPV2_9001",
				"pay_type":  "qrcode",
				"pay_info":  "weixin://wxpay/bizpayurl?pr=TESTV2",
				"timestamp": "1735100001",
			}))
		case "/api/pay/query":
			_, _ = w.Write(signAsPlatform(map[string]string{
				"code":         "0",
				"trade_no":     "EPV2_9001",
				"out_trade_no": got["out_trade_no"],
				"status":       "1",
				"money":        "10.00",
				"timestamp":    "1735100002",
			}))
		case "/api/pay/refund":
			_, _ = w.Write(signAsPlatform(map[string]string{
				"code":          "0",
				"refund_no":     "RF_9001",
				"out_refund_no": got["out_refund_no"],
				"trade_no":      "EPV2_9001",
				"money":         got["money"],
				"timestamp":     "1735100003",
			}))
		case "/api/pay/refundquery":
			_, _ = w.Write(signAsPlatform(map[string]string{
				"code":      "0",
				"refund_no": got["refund_no"],
				"status":    "1",
				"timestamp": "1735100004",
			}))
		case "/api/pay/close":
			_, _ = w.Write(signAsPlatform(map[string]string{
				"code":      "0",
				"msg":       "ok",
				"timestamp": "1735100005",
			}))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	ep, err := NewEasyPayV2("1", map[string]string{
		"pid":               "1140",
		"privateKey":        encodePKCS8PEM(t, merchantPriv),
		"platformPublicKey": encodeRawBase64Pub(t, platformPub),
		"apiBase":           srv.URL,
		"notifyUrl":         "https://site.example.com/api/v1/payment/webhook/easypay_v2",
		"returnUrl":         "https://site.example.com/payment/result",
	})
	require.NoError(t, err)
	ep.nowFunc = func() time.Time { return time.Unix(1735100000, 0) }

	ctx := context.Background()

	// 1. Create API payment (QRCode)
	createResp, err := ep.CreatePayment(ctx, payment.CreatePaymentRequest{
		OrderID:     "sub2_20261225ABCD1234",
		Amount:      "10.00",
		PaymentType: payment.TypeWxpay,
		Subject:     "VSVE 10.00 CNY",
		ClientIP:    "127.0.0.1",
	})
	require.NoError(t, err)
	assert.Equal(t, "EPV2_9001", createResp.TradeNo)
	assert.Equal(t, "weixin://wxpay/bizpayurl?pr=TESTV2", createResp.QRCode)

	_, err = ep.CreatePayment(ctx, payment.CreatePaymentRequest{
		OrderID: "empty_payment_info", Amount: "10.00", PaymentType: payment.TypeWxpay,
		Subject: "Empty payment information", ClientIP: "127.0.0.1",
	})
	require.ErrorContains(t, err, "missing payment information")

	// 2. Popup mode: prefers /api/pay/create for a stable reopenable cashier URL / QR code,
	//    and falls back to signed /api/pay/submit only when /api/pay/create fails.
	ep.config["paymentMode"] = paymentModePopup
	popupAPIResp, err := ep.CreatePayment(ctx, payment.CreatePaymentRequest{
		OrderID:     "sub2_20261225ABCD1234",
		Amount:      "10.00",
		PaymentType: payment.TypeAlipay,
		Subject:     "VSVE 10.00 CNY",
	})
	require.NoError(t, err)
	assert.Equal(t, "EPV2_9001", popupAPIResp.TradeNo)
	assert.Equal(t, "weixin://wxpay/bizpayurl?pr=TESTV2", popupAPIResp.QRCode)

	// When /api/pay/create is unsupported (HTTP 404), popup mode falls back to signed /api/pay/submit.
	redirResp, err := ep.CreatePayment(ctx, payment.CreatePaymentRequest{
		OrderID:     "fallback_404_order",
		Amount:      "10.00",
		PaymentType: payment.TypeAlipay,
		Subject:     "VSVE 10.00 CNY",
	})
	require.NoError(t, err)
	parsedURL, err := url.Parse(redirResp.PayURL)
	require.NoError(t, err)
	assert.Equal(t, "/api/pay/submit", parsedURL.Path)
	assert.Equal(t, "RSA", parsedURL.Query().Get("sign_type"))
	submitParams := make(map[string]string)
	for k := range parsedURL.Query() {
		submitParams[k] = parsedURL.Query().Get(k)
	}
	require.NoError(t, easyPayV2VerifySign(submitParams, merchantPub, submitParams["sign"]))
	ep.config["paymentMode"] = "qrcode"

	// 3. Query order
	queryResp, err := ep.QueryOrder(ctx, "sub2_20261225ABCD1234")
	require.NoError(t, err)
	assert.Equal(t, payment.ProviderStatusPaid, queryResp.Status)
	assert.Equal(t, 10.0, queryResp.Amount)
	assert.Equal(t, "EPV2_9001", queryResp.TradeNo)

	// 4. Verify notification (including extra platform extension field per V2 doc)
	notifyMap := map[string]string{
		"pid":           "1140",
		"trade_no":      "EPV2_9001",
		"out_trade_no":  "sub2_20261225ABCD1234",
		"api_trade_no":  "420000123456",
		"type":          "wxpay",
		"trade_status":  "TRADE_SUCCESS",
		"money":         "10.00",
		"buyer":         "openid_123",
		"ext_new_field": "future_extension_val",
		"timestamp":     "1735100010",
	}
	notifySig, err := easyPayV2Sign(notifyMap, platformPriv)
	require.NoError(t, err)
	q := url.Values{}
	for k, v := range notifyMap {
		q.Set(k, v)
	}
	q.Set("sign", notifySig)
	q.Set("sign_type", "RSA")

	notif, err := ep.VerifyNotification(ctx, q.Encode(), nil)
	require.NoError(t, err)
	assert.Equal(t, payment.NotificationStatusSuccess, notif.Status)
	assert.Equal(t, "sub2_20261225ABCD1234", notif.OrderID)
	assert.Equal(t, 10.0, notif.Amount)
	require.NoError(t, ep.ConfirmNotification(ctx, notif))

	// Tampered notification must fail signature verification
	q.Set("money", "999.00")
	_, err = ep.VerifyNotification(ctx, q.Encode(), nil)
	require.Error(t, err)

	// 5. Refund + QueryRefund + CancelPayment
	refundResp, err := ep.Refund(ctx, payment.RefundRequest{
		OrderID: "sub2_20261225ABCD1234",
		TradeNo: "EPV2_9001",
		Amount:  "10.00",
	})
	require.NoError(t, err)
	assert.Equal(t, "RF_9001", refundResp.RefundID)
	assert.Equal(t, payment.ProviderStatusSuccess, refundResp.Status)

	rqResp, err := ep.QueryRefund(ctx, payment.RefundQueryRequest{RefundID: "RF_9001"})
	require.NoError(t, err)
	assert.Equal(t, payment.ProviderStatusSuccess, rqResp.Status)

	require.NoError(t, ep.CancelPayment(ctx, "sub2_20261225ABCD1234"))
}

func TestEasyPayV2Amount(t *testing.T) {
	for _, raw := range []string{"", "invalid", "0", "-1", "0.001", "NaN", "Inf"} {
		if _, err := easyPayV2Amount(raw, true); err == nil {
			t.Errorf("accepted %q", raw)
		}
	}
	if got, err := easyPayV2Amount("0.01", true); err != nil || got != 0.01 {
		t.Fatal(got, err)
	}
	if _, err := easyPayV2Amount("", false); err != nil {
		t.Fatal(err)
	}
}

func TestEasyPayV2_QueryOrderNotFoundAndCancelFallback(t *testing.T) {
	merchantPriv, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	platformPriv, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	platformPub := &platformPriv.PublicKey

	signResp := func(fields map[string]string) map[string]any {
		sig, signErr := easyPayV2Sign(fields, platformPriv)
		require.NoError(t, signErr)
		out := make(map[string]any, len(fields)+2)
		for k, v := range fields {
			out[k] = v
		}
		out["sign"] = sig
		out["sign_type"] = "RSA"
		return out
	}

	var closeMode string
	var queryStatus string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.NoError(t, r.ParseForm())
		switch r.URL.Path {
		case "/api/pay/query":
			if queryStatus == "not_found" {
				_ = json.NewEncoder(w).Encode(map[string]any{"code": -1, "msg": "订单不存在"})
				return
			}
			_ = json.NewEncoder(w).Encode(signResp(map[string]string{
				"code":         "0",
				"trade_no":     "EPV2_888",
				"out_trade_no": r.Form.Get("out_trade_no"),
				"status":       queryStatus,
				"money":        "10.00",
				"timestamp":    "1735100001",
			}))
		case "/api/pay/close":
			switch closeMode {
			case "http_404":
				http.NotFound(w, r)
			case "unsupported":
				_ = json.NewEncoder(w).Encode(map[string]any{"code": -1, "msg": "当前通道不支持关闭订单"})
			case "already_paid":
				_ = json.NewEncoder(w).Encode(map[string]any{"code": -1, "msg": "订单已支付，无法关闭"})
			case "not_found":
				_ = json.NewEncoder(w).Encode(map[string]any{"code": -1, "msg": "订单不存在"})
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	ep, err := NewEasyPayV2("1", map[string]string{
		"pid":               "1140",
		"privateKey":        encodePKCS8PEM(t, merchantPriv),
		"platformPublicKey": encodeRawBase64Pub(t, platformPub),
		"apiBase":           srv.URL,
		"notifyUrl":         "https://site.example.com/api/v1/payment/webhook/easypay_v2",
		"returnUrl":         "https://site.example.com/payment/result",
	})
	require.NoError(t, err)
	ctx := context.Background()

	// 1. Upstream "订单不存在" during QueryOrder wraps payment.ErrOrderNotFound so cancellation succeeds while webhook confirm still fails.
	queryStatus = "not_found"
	_, err = ep.QueryOrder(ctx, "sub2_uncreated")
	require.ErrorIs(t, err, payment.ErrOrderNotFound)

	// 2. Upstream 404 or unsupported /api/pay/close with unpaid re-check succeeds locally.
	queryStatus = "0"
	closeMode = "http_404"
	require.NoError(t, ep.CancelPayment(ctx, "sub2_unpaid"))

	closeMode = "unsupported"
	require.NoError(t, ep.CancelPayment(ctx, "sub2_unpaid"))

	queryStatus = "not_found"
	closeMode = "not_found"
	require.NoError(t, ep.CancelPayment(ctx, "sub2_uncreated"))

	// 3. Upstream close failing because order was already paid must return an error!
	queryStatus = "1"
	closeMode = "already_paid"
	require.Error(t, ep.CancelPayment(ctx, "sub2_paid"))

	closeMode = "unsupported"
	require.Error(t, ep.CancelPayment(ctx, "sub2_paid"))
}

package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/stretchr/testify/require"
)

// Legacy httptest-based unit tests in this package talk to 127.0.0.1.
// Production builds do not compile *_test.go and keep SSRF private-host
// blocking enabled by default; TestEasyPaySSRFPolicyBlocksPrivateAndMetadataHosts
// explicitly exercises the production default (block=true).
func init() {
	SetEasyPayAllowPrivateHostsForTest(true)
}

func TestEasyPaySSRFPolicyBlocksPrivateAndMetadataHosts(t *testing.T) {
	restore := SetEasyPayAllowPrivateHostsForTest(false)
	defer restore()

	merchantPriv, _ := generateTestRSAKeyPair(t)
	_, platformPub := generateTestRSAKeyPair(t)

	badBases := []string{
		"http://127.0.0.1:8080",
		"http://localhost:9000",
		"http://169.254.169.254/latest/meta-data",
		"http://10.0.0.1/api",
		"http://100.100.100.200/latest/meta-data",
		"https://user:pass@pay.example.com",
		"https://*",
		"https://pay.example.com;frame-ancestors",
		"ftp://pay.example.com",
	}

	for _, base := range badBases {
		_, err := NewEasyPay("1", map[string]string{
			"pid":       "1001",
			"pkey":      "secret",
			"apiBase":   base,
			"notifyUrl": "https://site.example.com/notify",
			"returnUrl": "https://site.example.com/return",
		})
		require.Errorf(t, err, "NewEasyPay should reject apiBase=%q", base)

		_, err = NewEasyPayV2("2", map[string]string{
			"pid":               "1001",
			"privateKey":        encodePKCS8PEM(t, merchantPriv),
			"platformPublicKey": encodeRawBase64Pub(t, platformPub),
			"apiBase":           base,
			"notifyUrl":         "https://site.example.com/notify",
			"returnUrl":         "https://site.example.com/return",
		})
		require.Errorf(t, err, "NewEasyPayV2 should reject apiBase=%q", base)
	}
}

func TestEasyPayHTTPClientDoesNotFollowRedirects(t *testing.T) {
	redirectTargetHit := false
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		redirectTargetHit = true
		_, _ = w.Write([]byte("internal-secret-metadata"))
	}))
	defer target.Close()

	gateway := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL, http.StatusFound)
	}))
	defer gateway.Close()

	ep, err := NewEasyPay("1", map[string]string{
		"pid":       "1001",
		"pkey":      "secret",
		"apiBase":   gateway.URL,
		"notifyUrl": "https://site.example.com/notify",
		"returnUrl": "https://site.example.com/return",
	})
	require.NoError(t, err)

	_, err = ep.QueryOrder(context.Background(), "sub2_redirect_test")
	require.Error(t, err)
	require.False(t, redirectTargetHit, "EasyPay HTTP client must never follow HTTP 302 redirects")
}

func TestEasyPayV2PopupDoesNotSwallowErrorsAndCancelRejectsTransientFailure(t *testing.T) {
	merchantPriv, _ := generateTestRSAKeyPair(t)
	platformPriv, platformPub := generateTestRSAKeyPair(t)
	_, wrongPub := generateTestRSAKeyPair(t)

	signResp := func(fields map[string]string) map[string]any {
		sig, err := easyPayV2Sign(fields, platformPriv)
		require.NoError(t, err)
		out := make(map[string]any, len(fields)+2)
		for k, v := range fields {
			out[k] = v
		}
		out["sign"] = sig
		out["sign_type"] = "RSA"
		return out
	}

	var createMode string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/pay/create":
			switch createMode {
			case "http_404":
				http.NotFound(w, r)
			case "bad_sig":
				_ = json.NewEncoder(w).Encode(signResp(map[string]string{
					"code":      "0",
					"trade_no":  "EPV2_SIG",
					"pay_type":  "qrcode",
					"pay_info":  "weixin://pay",
					"timestamp": "1735100001",
				}))
			case "business_reject":
				_ = json.NewEncoder(w).Encode(map[string]any{"code": -1, "msg": "商户已停用"})
			}
		case "/api/pay/close":
			_ = json.NewEncoder(w).Encode(map[string]any{"code": -1, "msg": "系统繁忙"})
		case "/api/pay/query":
			_ = json.NewEncoder(w).Encode(signResp(map[string]string{
				"code":         "0",
				"trade_no":     "EPV2_LIVE",
				"out_trade_no": "sub2_transient",
				"status":       "0",
				"money":        "10.00",
				"timestamp":    "1735100001",
			}))
		}
	}))
	defer srv.Close()

	// 1. Bad platform RSA signature must NOT silently fall back to /api/pay/submit.
	epWrongPub, err := NewEasyPayV2("1", map[string]string{
		"pid":               "1140",
		"privateKey":        encodePKCS8PEM(t, merchantPriv),
		"platformPublicKey": encodeRawBase64Pub(t, wrongPub),
		"apiBase":           srv.URL,
		"notifyUrl":         "https://site.example.com/notify",
		"returnUrl":         "https://site.example.com/return",
		"paymentMode":       "popup",
	})
	require.NoError(t, err)
	createMode = "bad_sig"
	_, err = epWrongPub.CreatePayment(context.Background(), payment.CreatePaymentRequest{
		OrderID: "sub2_badsig", Amount: "10.00", PaymentType: "alipay", Subject: "test",
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "signature")

	// 2. Business rejection must NOT fall back; HTTP 404 DOES fall back to /api/pay/submit.
	ep, err := NewEasyPayV2("2", map[string]string{
		"pid":               "1140",
		"privateKey":        encodePKCS8PEM(t, merchantPriv),
		"platformPublicKey": encodeRawBase64Pub(t, platformPub),
		"apiBase":           srv.URL,
		"notifyUrl":         "https://site.example.com/notify",
		"returnUrl":         "https://site.example.com/return",
		"paymentMode":       "popup",
	})
	require.NoError(t, err)

	createMode = "business_reject"
	_, err = ep.CreatePayment(context.Background(), payment.CreatePaymentRequest{
		OrderID: "sub2_reject", Amount: "10.00", PaymentType: "alipay", Subject: "test",
	})
	require.Error(t, err)

	createMode = "http_404"
	resp, err := ep.CreatePayment(context.Background(), payment.CreatePaymentRequest{
		OrderID: "sub2_fallback", Amount: "10.00", PaymentType: "alipay", Subject: "test",
	})
	require.NoError(t, err)
	require.Contains(t, resp.PayURL, "/api/pay/submit?")

	// 3. Transient "系统繁忙" on /api/pay/close must return an error, NOT mark cancelled while order is pending.
	err = ep.CancelPayment(context.Background(), "sub2_transient")
	require.Error(t, err)
}

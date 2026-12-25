package provider

import (
	"bytes"
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/payment"
)

const (
	easypayV2CodeSuccess  = 0
	easypayV2SignTypeRSA  = "RSA"
	easypayV2StatusPaid   = 1
	easypayV2StatusRefund = 2
	easypayV2MethodWeb    = "web"
	easypayV2DevicePC     = "pc"
	easypayV2DeviceMobile = "mobile"
)

// EasyPayV2 implements payment.Provider, payment.NotificationConfirmer,
// payment.RefundQueryProvider, and payment.CancelableProvider for the
// EasyPay V2 (SHA256WithRSA) aggregation API specification.
type EasyPayV2 struct {
	instanceID  string
	config      map[string]string
	privateKey  *rsa.PrivateKey
	platformKey *rsa.PublicKey
	httpClient  *http.Client
	nowFunc     func() time.Time
}

// NewEasyPayV2 creates a new EasyPay V2 (RSA) provider.
// Required config keys: pid, privateKey, platformPublicKey, apiBase, notifyUrl, returnUrl.
// Optional config keys: channelId, channelIdAlipay, channelIdWxpay, paymentMode, customMethods.
func NewEasyPayV2(instanceID string, config map[string]string) (*EasyPayV2, error) {
	for _, k := range []string{"pid", "privateKey", "platformPublicKey", "apiBase", "notifyUrl", "returnUrl"} {
		if strings.TrimSpace(config[k]) == "" {
			return nil, fmt.Errorf("easypay_v2 config missing required key: %s", k)
		}
	}
	privKey, err := parseEasyPayV2PrivateKey(config["privateKey"])
	if err != nil {
		return nil, fmt.Errorf("easypay_v2 invalid privateKey: %w", err)
	}
	pubKey, err := parseEasyPayV2PublicKey(config["platformPublicKey"])
	if err != nil {
		return nil, fmt.Errorf("easypay_v2 invalid platformPublicKey: %w", err)
	}
	cfg := make(map[string]string, len(config))
	for k, v := range config {
		cfg[k] = v
	}
	cfg["apiBase"] = normalizeEasyPayV2APIBase(cfg["apiBase"])
	return &EasyPayV2{
		instanceID:  instanceID,
		config:      cfg,
		privateKey:  privKey,
		platformKey: pubKey,
		httpClient:  &http.Client{Timeout: easypayHTTPTimeout},
		nowFunc:     time.Now,
	}, nil
}

func normalizeEasyPayV2APIBase(apiBase string) string {
	base := strings.TrimSpace(apiBase)
	if base == "" {
		return ""
	}
	if parsed, err := url.Parse(base); err == nil && parsed.Scheme != "" && parsed.Host != "" {
		parsed.RawQuery = ""
		parsed.Fragment = ""
		parsed.RawPath = ""
		parsed.Path = trimEasyPayV2EndpointPath(parsed.Path)
		return strings.TrimRight(parsed.String(), "/")
	}
	return strings.TrimRight(trimEasyPayV2EndpointPath(base), "/")
}

func trimEasyPayV2EndpointPath(path string) string {
	path = strings.TrimRight(strings.TrimSpace(path), "/")
	lower := strings.ToLower(path)
	for _, suffix := range []string{
		"/api/pay/submit",
		"/api/pay/create",
		"/api/pay/query",
		"/api/pay/refund",
		"/api/pay/refundquery",
		"/api/pay/close",
		"/submit.php",
		"/mapi.php",
		"/api.php",
	} {
		if strings.HasSuffix(lower, suffix) {
			return strings.TrimRight(path[:len(path)-len(suffix)], "/")
		}
	}
	return path
}

func (e *EasyPayV2) apiBase() string {
	if e == nil {
		return ""
	}
	return normalizeEasyPayV2APIBase(e.config["apiBase"])
}

func (e *EasyPayV2) timestamp() string {
	now := time.Now
	if e != nil && e.nowFunc != nil {
		now = e.nowFunc
	}
	return strconv.FormatInt(now().Unix(), 10)
}

func (e *EasyPayV2) Name() string        { return "EasyPay V2" }
func (e *EasyPayV2) ProviderKey() string { return payment.TypeEasyPayV2 }

func (e *EasyPayV2) SupportedTypes() []payment.PaymentType {
	types := []payment.PaymentType{payment.TypeAlipay, payment.TypeWxpay}
	for _, method := range e.customMethods() {
		if method.Type != "" {
			types = append(types, method.Type)
		}
	}
	return types
}

func (e *EasyPayV2) MerchantIdentityMetadata() map[string]string {
	if e == nil {
		return nil
	}
	pid := strings.TrimSpace(e.config["pid"])
	if pid == "" {
		return nil
	}
	return map[string]string{"pid": pid}
}

func (e *EasyPayV2) CreatePayment(ctx context.Context, req payment.CreatePaymentRequest) (*payment.CreatePaymentResponse, error) {
	if strings.EqualFold(strings.TrimSpace(e.config["paymentMode"]), paymentModePopup) {
		return e.createRedirectPayment(req)
	}
	return e.createAPIPayment(ctx, req)
}

// createRedirectPayment builds a signed /api/pay/submit URL for popup/hosted checkout.
func (e *EasyPayV2) createRedirectPayment(req payment.CreatePaymentRequest) (*payment.CreatePaymentResponse, error) {
	notifyURL, returnURL := e.resolveURLs(req)
	paymentType := e.upstreamPaymentType(req.PaymentType)
	params := map[string]string{
		"pid":          strings.TrimSpace(e.config["pid"]),
		"type":         paymentType,
		"out_trade_no": req.OrderID,
		"notify_url":   notifyURL,
		"return_url":   returnURL,
		"name":         req.Subject,
		"money":        req.Amount,
		"timestamp":    e.timestamp(),
	}
	if chID := e.resolveChannelID(paymentType); chID != "" {
		params["channel_id"] = chID
	}
	sign, err := easyPayV2Sign(params, e.privateKey)
	if err != nil {
		return nil, fmt.Errorf("easypay_v2 sign submit: %w", err)
	}
	params["sign"] = sign
	params["sign_type"] = easypayV2SignTypeRSA

	q := url.Values{}
	for k, v := range params {
		q.Set(k, v)
	}
	payURL := e.apiBase() + "/api/pay/submit?" + q.Encode()
	return &payment.CreatePaymentResponse{PayURL: payURL}, nil
}

// createAPIPayment calls POST /api/pay/create to obtain a QR code or redirect URL.
func (e *EasyPayV2) createAPIPayment(ctx context.Context, req payment.CreatePaymentRequest) (*payment.CreatePaymentResponse, error) {
	notifyURL, returnURL := e.resolveURLs(req)
	paymentType := e.upstreamPaymentType(req.PaymentType)
	device := easypayV2DevicePC
	if req.IsMobile {
		device = easypayV2DeviceMobile
	}
	params := map[string]string{
		"pid":          strings.TrimSpace(e.config["pid"]),
		"method":       easypayV2MethodWeb,
		"device":       device,
		"type":         paymentType,
		"out_trade_no": req.OrderID,
		"notify_url":   notifyURL,
		"return_url":   returnURL,
		"name":         req.Subject,
		"money":        req.Amount,
		"clientip":     req.ClientIP,
		"timestamp":    e.timestamp(),
	}
	if chID := e.resolveChannelID(paymentType); chID != "" {
		params["channel_id"] = chID
	}

	fields, err := e.signedPostJSON(ctx, e.apiBase()+"/api/pay/create", params)
	if err != nil {
		return nil, fmt.Errorf("easypay_v2 create: %w", err)
	}

	tradeNo := fields["trade_no"]
	payType := strings.ToLower(strings.TrimSpace(fields["pay_type"]))
	payInfo := strings.TrimSpace(fields["pay_info"])
	base := e.apiBase()

	resp := &payment.CreatePaymentResponse{
		TradeNo: tradeNo,
	}
	switch payType {
	case "qrcode":
		resp.QRCode = resolveEasyPayReturnedRef(base, payInfo)
	case "jump", "urlscheme":
		resp.PayURL = resolveEasyPayReturnedRef(base, payInfo)
	case "html":
		if strings.HasPrefix(payInfo, "http://") || strings.HasPrefix(payInfo, "https://") || strings.HasPrefix(payInfo, "/") {
			resp.PayURL = resolveEasyPayReturnedRef(base, payInfo)
		} else {
			// Fallback to hosted redirect URL so browsers never inject raw upstream HTML.
			redir, redirErr := e.createRedirectPayment(req)
			if redirErr != nil {
				return nil, redirErr
			}
			resp.PayURL = redir.PayURL
		}
	default:
		if strings.HasPrefix(payInfo, "http://") || strings.HasPrefix(payInfo, "https://") || strings.HasPrefix(payInfo, "/") {
			resp.PayURL = resolveEasyPayReturnedRef(base, payInfo)
		} else if payInfo != "" {
			resp.QRCode = payInfo
		}
	}
	if strings.TrimSpace(resp.PayURL) == "" && strings.TrimSpace(resp.QRCode) == "" {
		return nil, fmt.Errorf("easypay_v2 missing payment information")
	}
	return resp, nil
}

func easyPayV2Amount(raw string, required bool) (float64, error) {
	if !required && strings.TrimSpace(raw) == "" {
		return 0, nil
	}
	minor, err := payment.AmountToMinorUnit(raw, payment.DefaultPaymentCurrency)
	if err != nil || minor <= 0 {
		return 0, fmt.Errorf("easypay_v2 invalid amount")
	}
	return payment.MinorUnitToAmount(minor, payment.DefaultPaymentCurrency), nil
}

func (e *EasyPayV2) QueryOrder(ctx context.Context, outTradeNo string) (*payment.QueryOrderResponse, error) {
	result, err := e.queryOrder(ctx, outTradeNo)
	if err != nil {
		return nil, err
	}
	responseTradeNo := outTradeNo
	if result.tradeNo != "" {
		responseTradeNo = result.tradeNo
	}
	amount, err := easyPayV2Amount(result.money, result.status == payment.ProviderStatusPaid)
	if err != nil {
		return nil, err
	}
	return &payment.QueryOrderResponse{
		TradeNo:  responseTradeNo,
		Status:   result.status,
		Amount:   amount,
		Metadata: e.MerchantIdentityMetadata(),
	}, nil
}

func (e *EasyPayV2) queryOrder(ctx context.Context, outTradeNo string) (*easyPayQueryResult, error) {
	params := map[string]string{
		"pid":          strings.TrimSpace(e.config["pid"]),
		"out_trade_no": strings.TrimSpace(outTradeNo),
		"timestamp":    e.timestamp(),
	}
	fields, err := e.signedPostJSON(ctx, e.apiBase()+"/api/pay/query", params)
	if err != nil {
		return nil, fmt.Errorf("easypay_v2 query: %w", err)
	}
	if echoed := strings.TrimSpace(fields["out_trade_no"]); echoed != "" && echoed != strings.TrimSpace(outTradeNo) {
		return nil, fmt.Errorf("easypay_v2 query out_trade_no mismatch: expected %s, got %s", strings.TrimSpace(outTradeNo), echoed)
	}

	status := payment.ProviderStatusPending
	switch strings.TrimSpace(fields["status"]) {
	case strconv.Itoa(easypayV2StatusPaid):
		status = payment.ProviderStatusPaid
	case strconv.Itoa(easypayV2StatusRefund):
		status = payment.ProviderStatusRefunded
	}
	return &easyPayQueryResult{
		status:  status,
		money:   strings.TrimSpace(fields["money"]),
		tradeNo: strings.TrimSpace(fields["trade_no"]),
	}, nil
}

func (e *EasyPayV2) ConfirmNotification(ctx context.Context, n *payment.PaymentNotification) error {
	if n == nil || n.Status != payment.NotificationStatusSuccess {
		return nil
	}
	result, err := e.queryOrder(ctx, n.OrderID)
	if err != nil {
		return fmt.Errorf("easypay_v2 confirm: %w", err)
	}
	if result.status != payment.ProviderStatusPaid {
		return fmt.Errorf("easypay_v2 confirm: upstream reports order %s as not paid", n.OrderID)
	}
	queriedAmount, err := easyPayV2Amount(result.money, true)
	if err != nil || math.Abs(queriedAmount-n.Amount) > easypayAmountTolerance {
		return fmt.Errorf("easypay_v2 confirm: amount mismatch: notified %v, upstream %q", n.Amount, result.money)
	}
	if result.tradeNo != "" {
		if n.TradeNo != "" && n.TradeNo != result.tradeNo {
			return fmt.Errorf("easypay_v2 confirm: trade_no mismatch: notified %s, upstream %s", n.TradeNo, result.tradeNo)
		}
		n.TradeNo = result.tradeNo
	}
	return nil
}

func (e *EasyPayV2) VerifyNotification(_ context.Context, rawBody string, _ map[string]string) (*payment.PaymentNotification, error) {
	values, err := url.ParseQuery(rawBody)
	if err != nil {
		return nil, fmt.Errorf("easypay_v2 parse notify: %w", err)
	}
	params := make(map[string]string, len(values))
	for k := range values {
		params[k] = values.Get(k)
	}
	sign := strings.TrimSpace(params["sign"])
	if sign == "" {
		return nil, fmt.Errorf("easypay_v2 notify missing sign")
	}
	if signType := strings.TrimSpace(params["sign_type"]); signType != "" && !strings.EqualFold(signType, easypayV2SignTypeRSA) {
		return nil, fmt.Errorf("easypay_v2 notify unsupported sign_type: %s", signType)
	}
	if err := easyPayV2VerifySign(params, e.platformKey, sign); err != nil {
		return nil, fmt.Errorf("easypay_v2 notify invalid signature: %w", err)
	}
	if expected, actual := strings.TrimSpace(e.config["pid"]), strings.TrimSpace(params["pid"]); actual != expected {
		return nil, fmt.Errorf("easypay_v2 pid mismatch: expected %s, got %s", expected, actual)
	}
	status := payment.ProviderStatusFailed
	if params["trade_status"] == tradeStatusSuccess {
		status = payment.ProviderStatusSuccess
	}
	amount, err := easyPayV2Amount(params["money"], status == payment.ProviderStatusSuccess)
	if err != nil {
		return nil, err
	}

	return &payment.PaymentNotification{
		TradeNo:  params["trade_no"],
		OrderID:  params["out_trade_no"],
		Amount:   amount,
		Status:   status,
		RawData:  rawBody,
		Metadata: e.MerchantIdentityMetadata(),
	}, nil
}

func (e *EasyPayV2) Refund(ctx context.Context, req payment.RefundRequest) (*payment.RefundResponse, error) {
	params := map[string]string{
		"pid":       strings.TrimSpace(e.config["pid"]),
		"money":     strings.TrimSpace(req.Amount),
		"timestamp": e.timestamp(),
	}
	if tradeNo := strings.TrimSpace(req.TradeNo); tradeNo != "" {
		params["trade_no"] = tradeNo
	}
	if orderID := strings.TrimSpace(req.OrderID); orderID != "" {
		params["out_trade_no"] = orderID
		params["out_refund_no"] = orderID + "_rf"
	}
	if params["trade_no"] == "" && params["out_trade_no"] == "" {
		return nil, fmt.Errorf("easypay_v2 refund missing order identifier")
	}
	fields, err := e.signedPostJSON(ctx, e.apiBase()+"/api/pay/refund", params)
	if err != nil {
		return nil, fmt.Errorf("easypay_v2 refund: %w", err)
	}
	refundID := strings.TrimSpace(fields["refund_no"])
	if refundID == "" {
		refundID = strings.TrimSpace(fields["out_refund_no"])
	}
	if refundID == "" {
		refundID = params["out_refund_no"]
	}
	return &payment.RefundResponse{
		RefundID: refundID,
		Status:   payment.ProviderStatusSuccess,
	}, nil
}

func (e *EasyPayV2) QueryRefund(ctx context.Context, req payment.RefundQueryRequest) (*payment.RefundResponse, error) {
	params := map[string]string{
		"pid":       strings.TrimSpace(e.config["pid"]),
		"timestamp": e.timestamp(),
	}
	if refundID := strings.TrimSpace(req.RefundID); refundID != "" {
		params["refund_no"] = refundID
	} else if orderID := strings.TrimSpace(req.OrderID); orderID != "" {
		params["out_refund_no"] = orderID + "_rf"
	} else {
		return nil, fmt.Errorf("easypay_v2 refund query missing refund identifier")
	}
	fields, err := e.signedPostJSON(ctx, e.apiBase()+"/api/pay/refundquery", params)
	if err != nil {
		return nil, fmt.Errorf("easypay_v2 refundquery: %w", err)
	}
	status := payment.ProviderStatusPending
	switch strings.TrimSpace(fields["status"]) {
	case "1":
		status = payment.ProviderStatusSuccess
	case "0":
		status = payment.ProviderStatusFailed
	}
	refundID := strings.TrimSpace(fields["refund_no"])
	if refundID == "" {
		refundID = strings.TrimSpace(req.RefundID)
	}
	return &payment.RefundResponse{
		RefundID: refundID,
		Status:   status,
	}, nil
}

func (e *EasyPayV2) CancelPayment(ctx context.Context, outTradeNo string) error {
	params := map[string]string{
		"pid":          strings.TrimSpace(e.config["pid"]),
		"out_trade_no": strings.TrimSpace(outTradeNo),
		"timestamp":    e.timestamp(),
	}
	if _, err := e.signedPostJSON(ctx, e.apiBase()+"/api/pay/close", params); err != nil {
		return fmt.Errorf("easypay_v2 close: %w", err)
	}
	return nil
}

func (e *EasyPayV2) resolveURLs(req payment.CreatePaymentRequest) (string, string) {
	notifyURL := req.NotifyURL
	if notifyURL == "" {
		notifyURL = e.config["notifyUrl"]
	}
	returnURL := req.ReturnURL
	if returnURL == "" {
		returnURL = e.config["returnUrl"]
	}
	return notifyURL, returnURL
}

func (e *EasyPayV2) resolveChannelID(paymentType string) string {
	if strings.HasPrefix(paymentType, "alipay") {
		if v := strings.TrimSpace(e.config["channelIdAlipay"]); v != "" {
			return v
		}
	} else if strings.HasPrefix(paymentType, "wxpay") {
		if v := strings.TrimSpace(e.config["channelIdWxpay"]); v != "" {
			return v
		}
	}
	return strings.TrimSpace(e.config["channelId"])
}

func (e *EasyPayV2) customMethods() []easyPayCustomMethod {
	if e == nil {
		return nil
	}
	raw := strings.TrimSpace(e.config["customMethods"])
	if raw == "" {
		return nil
	}
	var methods []easyPayCustomMethod
	if err := json.Unmarshal([]byte(raw), &methods); err != nil {
		return nil
	}
	result := make([]easyPayCustomMethod, 0, len(methods))
	for _, method := range methods {
		method.Type = strings.TrimSpace(method.Type)
		method.UpstreamType = strings.TrimSpace(method.UpstreamType)
		method.DisplayName = strings.TrimSpace(method.DisplayName)
		if method.Type == "" || method.UpstreamType == "" {
			continue
		}
		result = append(result, method)
	}
	return result
}

func (e *EasyPayV2) upstreamPaymentType(paymentType string) string {
	paymentType = strings.TrimSpace(paymentType)
	for _, method := range e.customMethods() {
		if paymentType == method.Type {
			return method.UpstreamType
		}
	}
	return paymentType
}

func (e *EasyPayV2) signedPostJSON(ctx context.Context, endpoint string, params map[string]string) (map[string]string, error) {
	signed := cloneStringMap(params)
	sign, err := easyPayV2Sign(signed, e.privateKey)
	if err != nil {
		return nil, fmt.Errorf("sign request: %w", err)
	}
	signed["sign"] = sign
	signed["sign_type"] = easypayV2SignTypeRSA

	form := url.Values{}
	for k, v := range signed {
		form.Set(k, v)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	client := e.httpClient
	if client == nil {
		client = &http.Client{Timeout: easypayHTTPTimeout}
	}
	resp, err := client.Do(req)
	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			return nil, urlErr.Err
		}
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxEasypayResponseSize))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, summarizeEasyPayResponse(body))
	}

	rawMap, err := decodeEasyPayV2JSONMap(body)
	if err != nil {
		return nil, fmt.Errorf("parse JSON response: %w", err)
	}
	fields := flattenEasyPayV2ScalarFields(rawMap)
	if codeStr, ok := fields["code"]; !ok || codeStr != strconv.Itoa(easypayV2CodeSuccess) {
		msg := strings.TrimSpace(fields["msg"])
		if msg == "" {
			msg = summarizeEasyPayResponse(body)
		}
		return nil, fmt.Errorf("upstream error (code=%s): %s", codeStr, msg)
	}
	respSign := strings.TrimSpace(fields["sign"])
	if respSign == "" {
		return nil, fmt.Errorf("response missing sign")
	}
	if err := easyPayV2VerifySign(fields, e.platformKey, respSign); err != nil {
		return nil, fmt.Errorf("response signature verify failed: %w", err)
	}
	return fields, nil
}

func decodeEasyPayV2JSONMap(body []byte) (map[string]any, error) {
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber()
	var m map[string]any
	if err := dec.Decode(&m); err != nil {
		return nil, err
	}
	if m == nil {
		return nil, fmt.Errorf("empty JSON object")
	}
	return m, nil
}

func flattenEasyPayV2ScalarFields(raw map[string]any) map[string]string {
	out := make(map[string]string, len(raw))
	for k, v := range raw {
		switch val := v.(type) {
		case nil:
			continue
		case string:
			out[k] = val
		case json.Number:
			out[k] = val.String()
		case bool:
			out[k] = strconv.FormatBool(val)
		}
	}
	return out
}

func buildEasyPayV2SignString(params map[string]string) string {
	keys := make([]string, 0, len(params))
	for k, v := range params {
		if k == "sign" || k == "sign_type" || v == "" {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var buf strings.Builder
	for i, k := range keys {
		if i > 0 {
			_ = buf.WriteByte('&')
		}
		_, _ = buf.WriteString(k)
		_ = buf.WriteByte('=')
		_, _ = buf.WriteString(params[k])
	}
	return buf.String()
}

func easyPayV2Sign(params map[string]string, privKey *rsa.PrivateKey) (string, error) {
	if privKey == nil {
		return "", fmt.Errorf("rsa private key is nil")
	}
	signStr := buildEasyPayV2SignString(params)
	digest := sha256.Sum256([]byte(signStr))
	sig, err := rsa.SignPKCS1v15(rand.Reader, privKey, crypto.SHA256, digest[:])
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(sig), nil
}

func easyPayV2VerifySign(params map[string]string, pubKey *rsa.PublicKey, sign string) error {
	if pubKey == nil {
		return fmt.Errorf("rsa public key is nil")
	}
	sigBytes, err := base64.StdEncoding.DecodeString(strings.TrimSpace(sign))
	if err != nil {
		return fmt.Errorf("decode base64 sign: %w", err)
	}
	signStr := buildEasyPayV2SignString(params)
	digest := sha256.Sum256([]byte(signStr))
	return rsa.VerifyPKCS1v15(pubKey, crypto.SHA256, digest[:], sigBytes)
}

func parseEasyPayV2PrivateKey(raw string) (*rsa.PrivateKey, error) {
	der, err := decodePEMOrBase64Key(raw)
	if err != nil {
		return nil, err
	}
	if parsed, err := x509.ParsePKCS8PrivateKey(der); err == nil {
		rsaKey, ok := parsed.(*rsa.PrivateKey)
		if !ok {
			return nil, fmt.Errorf("private key is not RSA")
		}
		return rsaKey, nil
	}
	if rsaKey, err := x509.ParsePKCS1PrivateKey(der); err == nil {
		return rsaKey, nil
	}
	return nil, fmt.Errorf("unsupported RSA private key format (expected PKCS#8 or PKCS#1)")
}

func parseEasyPayV2PublicKey(raw string) (*rsa.PublicKey, error) {
	der, err := decodePEMOrBase64Key(raw)
	if err != nil {
		return nil, err
	}
	if parsed, err := x509.ParsePKIXPublicKey(der); err == nil {
		rsaPub, ok := parsed.(*rsa.PublicKey)
		if !ok {
			return nil, fmt.Errorf("public key is not RSA")
		}
		return rsaPub, nil
	}
	if rsaPub, err := x509.ParsePKCS1PublicKey(der); err == nil {
		return rsaPub, nil
	}
	return nil, fmt.Errorf("unsupported RSA public key format (expected PKIX/X.509 or PKCS#1)")
}

func decodePEMOrBase64Key(raw string) ([]byte, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, fmt.Errorf("empty key")
	}
	if block, _ := pem.Decode([]byte(trimmed)); block != nil && len(block.Bytes) > 0 {
		return block.Bytes, nil
	}
	// Strip whitespace/newlines for raw single-line or wrapped Base64 keys copied from merchant panels.
	compact := strings.Map(func(r rune) rune {
		if r == ' ' || r == '\t' || r == '\r' || r == '\n' {
			return -1
		}
		return r
	}, trimmed)
	if der, err := base64.StdEncoding.DecodeString(compact); err == nil && len(der) > 0 {
		return der, nil
	}
	return nil, fmt.Errorf("invalid PEM or Base64 key encoding")
}

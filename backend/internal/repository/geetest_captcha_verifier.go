package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

const (
	geetestCaptchaValidateEndpoint = "https://gcaptcha4.geetest.com/validate"
	geetestCaptchaHTTPTimeout      = 10 * time.Second
)

type geetestCaptchaVerifier struct {
	endpoint string
	client   *http.Client
}

// NewGeetestCaptchaVerifier 创建极验 GT4 二次校验 HTTP 客户端。
func NewGeetestCaptchaVerifier() service.GeetestCaptchaVerifier {
	return &geetestCaptchaVerifier{
		endpoint: geetestCaptchaValidateEndpoint,
		client: &http.Client{
			Timeout: geetestCaptchaHTTPTimeout,
		},
	}
}

func (v *geetestCaptchaVerifier) Verify(
	ctx context.Context,
	captchaID, captchaKey string,
	proof service.GeetestCaptchaProof,
) (*service.GeetestCaptchaVerifyResult, error) {
	signToken := service.SignGeetestLotNumber(proof.LotNumber, captchaKey)

	form := url.Values{}
	form.Set("lot_number", proof.LotNumber)
	form.Set("captcha_output", proof.CaptchaOutput)
	form.Set("pass_token", proof.PassToken)
	form.Set("gen_time", proof.GenTime)
	form.Set("sign_token", signToken)

	targetURL := fmt.Sprintf("%s?captcha_id=%s", strings.TrimRight(v.endpoint, "/"), url.QueryEscape(captchaID))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, targetURL, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, fmt.Errorf("create geetest validate request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := v.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request geetest validate endpoint: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
	if err != nil {
		return nil, fmt.Errorf("read geetest validate response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("geetest validate unexpected status %d", resp.StatusCode)
	}

	var parsed service.GeetestCaptchaVerifyResult
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, fmt.Errorf("decode geetest validate response: %w", err)
	}
	return &parsed, nil
}

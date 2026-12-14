package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

const (
	geetestOneLoginCheckPhoneEndpoint = "https://onelogin.geetest.com/web/check_phone"
	geetestOneLoginHTTPTimeout        = 10 * time.Second
)

type geetestOneLoginVerifier struct {
	endpoint string
	client   *http.Client
	nowFunc  func() time.Time
}

// NewGeetestOneLoginVerifier 创建极验一键认证（OneLogin H5）服务端校验客户端。
func NewGeetestOneLoginVerifier() service.GeetestOneLoginVerifier {
	return &geetestOneLoginVerifier{
		endpoint: geetestOneLoginCheckPhoneEndpoint,
		client: &http.Client{
			Timeout: geetestOneLoginHTTPTimeout,
		},
		nowFunc: time.Now,
	}
}

type geetestOneLoginRawResponse struct {
	Status   any    `json:"status"`
	Result   string `json:"result"`
	ErrorMsg string `json:"error_msg"`
}

func parseGeetestStatus(raw any) int {
	switch v := raw.(type) {
	case float64:
		return int(v)
	case int:
		return v
	case string:
		n, err := strconv.Atoi(strings.TrimSpace(v))
		if err == nil {
			return n
		}
	}
	return 0
}

func (v *geetestOneLoginVerifier) CheckPhone(
	ctx context.Context,
	appID, appKey string,
	proof service.GeetestOneLoginProof,
) (*service.GeetestOneLoginCheckResult, error) {
	now := time.Now()
	if v.nowFunc != nil {
		now = v.nowFunc()
	}
	timestamp := strconv.FormatInt(now.UnixMilli(), 10)
	sign := service.SignGeetestOneLogin(appID, timestamp, appKey)

	form := url.Values{}
	form.Set("process_id", proof.ProcessID)
	form.Set("token", proof.Token)
	form.Set("timestamp", timestamp)
	form.Set("sign", sign)
	if strings.TrimSpace(proof.Phone) != "" {
		form.Set("phone", strings.TrimSpace(proof.Phone))
	}
	if strings.TrimSpace(proof.AuthCode) != "" {
		form.Set("auth_code", strings.TrimSpace(proof.AuthCode))
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, v.endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, fmt.Errorf("create geetest onelogin request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := v.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request geetest onelogin check_phone: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
	if err != nil {
		return nil, fmt.Errorf("read geetest onelogin response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("geetest onelogin unexpected status %d", resp.StatusCode)
	}

	var parsed geetestOneLoginRawResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, fmt.Errorf("decode geetest onelogin response: %w", err)
	}
	return &service.GeetestOneLoginCheckResult{
		Status:   parseGeetestStatus(parsed.Status),
		Result:   strings.TrimSpace(parsed.Result),
		ErrorMsg: strings.TrimSpace(parsed.ErrorMsg),
	}, nil
}

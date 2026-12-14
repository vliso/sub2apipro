package service

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strings"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
)

var (
	ErrGeetestCaptchaVerificationFailed = infraerrors.BadRequest("GEETEST_CAPTCHA_VERIFICATION_FAILED", "geetest captcha verification failed")
	ErrGeetestCaptchaNotConfigured      = infraerrors.ServiceUnavailable("GEETEST_CAPTCHA_NOT_CONFIGURED", "geetest captcha not configured")
)

const (
	GeetestCaptchaProductFloat = "float"
	GeetestCaptchaProductPopup = "popup"
	GeetestCaptchaProductBind  = "bind"
)

// NormalizeGeetestCaptchaProduct 规范化极验 v4 展示模式，仅允许 float / popup / bind，非法值回退 float。
func NormalizeGeetestCaptchaProduct(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case GeetestCaptchaProductPopup:
		return GeetestCaptchaProductPopup
	case GeetestCaptchaProductBind:
		return GeetestCaptchaProductBind
	default:
		return GeetestCaptchaProductFloat
	}
}

// GeetestCaptchaConfig 极验行为验证第四代（GT4）服务端配置。
type GeetestCaptchaConfig struct {
	Enabled    bool
	CaptchaID  string
	CaptchaKey string
	Product    string
}

// GeetestCaptchaProof 前端极验 GT4 SDK 校验成功后返回的四个二次验证凭证字段。
type GeetestCaptchaProof struct {
	LotNumber     string
	CaptchaOutput string
	PassToken     string
	GenTime       string
}

// HasAny 返回是否携带了任意极验 GT4 凭证字段。
func (p GeetestCaptchaProof) HasAny() bool {
	return strings.TrimSpace(p.LotNumber) != "" ||
		strings.TrimSpace(p.CaptchaOutput) != "" ||
		strings.TrimSpace(p.PassToken) != "" ||
		strings.TrimSpace(p.GenTime) != ""
}

// GeetestCaptchaVerifyResult 极验 GT4 /validate 接口的归一化响应。
type GeetestCaptchaVerifyResult struct {
	Status string `json:"status"`
	Result string `json:"result"`
	Reason string `json:"reason"`
	Code   string `json:"code"`
}

// GeetestCaptchaVerifier 调用极验 GT4 服务端二次校验接口的端口。
type GeetestCaptchaVerifier interface {
	Verify(ctx context.Context, captchaID, captchaKey string, proof GeetestCaptchaProof) (*GeetestCaptchaVerifyResult, error)
}

// SignGeetestLotNumber 按极验 GT4 官方规范生成 HMAC-SHA256(lot_number, captcha_key) 小写十六进制签名。
func SignGeetestLotNumber(lotNumber, captchaKey string) string {
	mac := hmac.New(sha256.New, []byte(captchaKey))
	_, _ = mac.Write([]byte(lotNumber))
	return hex.EncodeToString(mac.Sum(nil))
}

func isASCIIUint(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// GeetestCaptchaService 极验行为验证第四代（GT4）校验服务。
type GeetestCaptchaService struct {
	settingService *SettingService
	verifier       GeetestCaptchaVerifier
}

func NewGeetestCaptchaService(settingService *SettingService, verifier GeetestCaptchaVerifier) *GeetestCaptchaService {
	return &GeetestCaptchaService{
		settingService: settingService,
		verifier:       verifier,
	}
}

// VerifyWithConfig 使用给定配置校验前端提交的极验 GT4 凭证（fail-closed）。
func (s *GeetestCaptchaService) VerifyWithConfig(ctx context.Context, config GeetestCaptchaConfig, proof GeetestCaptchaProof) error {
	if s == nil || s.verifier == nil {
		return ErrGeetestCaptchaNotConfigured
	}
	captchaID := strings.TrimSpace(config.CaptchaID)
	captchaKey := strings.TrimSpace(config.CaptchaKey)
	if captchaID == "" || captchaKey == "" {
		return ErrGeetestCaptchaNotConfigured
	}

	normalized := GeetestCaptchaProof{
		LotNumber:     strings.TrimSpace(proof.LotNumber),
		CaptchaOutput: strings.TrimSpace(proof.CaptchaOutput),
		PassToken:     strings.TrimSpace(proof.PassToken),
		GenTime:       strings.TrimSpace(proof.GenTime),
	}
	if normalized.LotNumber == "" || normalized.CaptchaOutput == "" || normalized.PassToken == "" || !isASCIIUint(normalized.GenTime) {
		return ErrGeetestCaptchaVerificationFailed
	}

	res, err := s.verifier.Verify(ctx, captchaID, captchaKey, normalized)
	if err != nil {
		logger.LegacyPrintf("service.geetest_captcha", "[GeetestCaptcha] Verification request error: %v", err)
		return ErrGeetestCaptchaVerificationFailed
	}
	if res == nil || strings.ToLower(strings.TrimSpace(res.Result)) != "success" {
		logger.LegacyPrintf("service.geetest_captcha", "%s", "[GeetestCaptcha] Verification failed")
		return ErrGeetestCaptchaVerificationFailed
	}
	return nil
}

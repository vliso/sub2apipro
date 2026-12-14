package service

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"strings"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
)

var (
	ErrGeetestOneLoginDisabled      = infraerrors.Forbidden("GEETEST_ONELOGIN_DISABLED", "geetest onelogin is disabled")
	ErrGeetestOneLoginNotConfigured = infraerrors.ServiceUnavailable("GEETEST_ONELOGIN_NOT_CONFIGURED", "geetest onelogin is not configured")
	ErrGeetestOneLoginFailed        = infraerrors.BadRequest("GEETEST_ONELOGIN_FAILED", "geetest onelogin verification failed")
)

const (
	PhoneSyntheticEmailDomain     = "@phone.vsve.local"
	DefaultGeetestOneLoginAppName = "VSVE"
	DefaultGeetestOneLoginSDKURL  = "https://static.geetest.com/onelogin/oneloginh5.js"
)

var phoneDigitsPattern = regexp.MustCompile(`^[0-9]{7,20}$`)

// PhoneLookupRepository 扩展按手机号查询与绑定用户的仓储能力。
type PhoneLookupRepository interface {
	GetByPhone(ctx context.Context, phone string) (*User, error)
	SetPhone(ctx context.Context, userID int64, phone string) error
}

// GeetestOneLoginConfig 极验一键认证（OneLogin H5）后台配置。
type GeetestOneLoginConfig struct {
	Enabled bool
	AppID   string
	AppKey  string
	AppName string
	SDKURL  string
}

// GeetestOneLoginProof 前端 oneloginh5.js 授权回调提交的临时凭证。
type GeetestOneLoginProof struct {
	ProcessID string
	Token     string
	Phone     string
	AuthCode  string
}

// GeetestOneLoginCheckResult 极验 /web/check_phone 响应结构。
type GeetestOneLoginCheckResult struct {
	Status   int
	Result   string
	ErrorMsg string
}

// GeetestOneLoginVerifier 调用极验一键认证服务端换号接口的端口。
type GeetestOneLoginVerifier interface {
	CheckPhone(ctx context.Context, appID, appKey string, proof GeetestOneLoginProof) (*GeetestOneLoginCheckResult, error)
}

// SignGeetestOneLogin 按极验 OneLogin H5 官方规范计算签名：
// HMAC-SHA256(app_id + "&&" + timestamp, app_key) 小写十六进制字符串。
func SignGeetestOneLogin(appID, timestamp, appKey string) string {
	mac := hmac.New(sha256.New, []byte(appKey))
	_, _ = mac.Write([]byte(appID + "&&" + timestamp))
	return hex.EncodeToString(mac.Sum(nil))
}

func normalizeResolvedPhone(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	trimmed = strings.TrimPrefix(trimmed, "+86")
	trimmed = strings.TrimPrefix(trimmed, "+")
	var digits strings.Builder
	for _, r := range trimmed {
		if r >= '0' && r <= '9' {
			_ = digits.WriteByte(byte(r))
		}
	}
	out := digits.String()
	if !phoneDigitsPattern.MatchString(out) {
		return ""
	}
	return out
}

// GeetestOneLoginService 极验一键认证（OneLogin H5）服务。
type GeetestOneLoginService struct {
	settingService *SettingService
	verifier       GeetestOneLoginVerifier
}

func NewGeetestOneLoginService(settingService *SettingService, verifier GeetestOneLoginVerifier) *GeetestOneLoginService {
	return &GeetestOneLoginService{
		settingService: settingService,
		verifier:       verifier,
	}
}

// VerifyAndResolvePhone 向极验服务端校验临时凭证并换取真实手机号。
func (s *GeetestOneLoginService) VerifyAndResolvePhone(ctx context.Context, proof GeetestOneLoginProof) (string, error) {
	if s == nil || s.settingService == nil || s.verifier == nil {
		return "", ErrGeetestOneLoginNotConfigured
	}
	cfg, err := s.settingService.GetGeetestOneLoginConfig(ctx)
	if err != nil {
		return "", ErrServiceUnavailable
	}
	if !cfg.Enabled {
		return "", ErrGeetestOneLoginDisabled
	}
	appID := strings.TrimSpace(cfg.AppID)
	appKey := strings.TrimSpace(cfg.AppKey)
	if appID == "" || appKey == "" {
		return "", ErrGeetestOneLoginNotConfigured
	}

	normalized := GeetestOneLoginProof{
		ProcessID: strings.TrimSpace(proof.ProcessID),
		Token:     strings.TrimSpace(proof.Token),
		Phone:     strings.TrimSpace(proof.Phone),
		AuthCode:  strings.TrimSpace(proof.AuthCode),
	}
	if normalized.ProcessID == "" || normalized.Token == "" {
		return "", ErrGeetestOneLoginFailed
	}

	res, err := s.verifier.CheckPhone(ctx, appID, appKey, normalized)
	if err != nil {
		logger.LegacyPrintf("service.geetest_onelogin", "[GeetestOneLogin] CheckPhone request failed: %v", err)
		return "", ErrGeetestOneLoginFailed
	}
	if res == nil || res.Status != 200 {
		status := 0
		if res != nil {
			status = res.Status
		}
		logger.LegacyPrintf("service.geetest_onelogin", "[GeetestOneLogin] CheckPhone failed: status=%d", status)
		return "", ErrGeetestOneLoginFailed
	}

	phone := normalizeResolvedPhone(res.Result)
	if phone == "" {
		logger.LegacyPrintf("service.geetest_onelogin", "[GeetestOneLogin] CheckPhone returned invalid phone result")
		return "", ErrGeetestOneLoginFailed
	}
	return phone, nil
}

// LoginOrRegisterByPhoneWithTokenPair 按已核验的真实手机号登录或自动建号登录（推荐一键直达模式）。
func (s *AuthService) LoginOrRegisterByPhoneWithTokenPair(
	ctx context.Context,
	phone, invitationCode, affiliateCode, promoCode string,
) (*TokenPair, *User, error) {
	normalizedPhone := normalizeResolvedPhone(phone)
	if normalizedPhone == "" {
		return nil, nil, ErrGeetestOneLoginFailed
	}

	if s == nil || s.userRepo == nil {
		return nil, nil, ErrServiceUnavailable
	}
	phoneRepo, ok := s.userRepo.(PhoneLookupRepository)
	if !ok {
		return nil, nil, ErrServiceUnavailable
	}
	// A random reserved email is storage only, never proof of phone ownership.
	// Legacy preclaimed placeholder emails must not be adopted by phone login.
	tag, err := randomHexString(16)
	if err != nil {
		return nil, nil, ErrServiceUnavailable
	}
	email := fmt.Sprintf("phone_%s%s", tag, PhoneSyntheticEmailDomain)
	tokens, user, err := s.loginOrRegisterOAuthWithVerifiedPhone(ctx, email, "u_"+tag[:12], invitationCode, affiliateCode, promoCode, "geetest_onelogin", normalizedPhone)
	if errors.Is(err, ErrServiceUnavailable) {
		// A concurrent signup may have won the phone unique index. The failed
		// transaction has already rolled back; only the verified phone can select its owner.
		if existing, lookupErr := phoneRepo.GetByPhone(ctx, normalizedPhone); lookupErr == nil && existing != nil {
			if !existing.IsActive() {
				return nil, nil, ErrUserNotActive
			}
			pair, tokenErr := s.GenerateTokenPair(ctx, existing, "")
			return pair, existing, tokenErr
		}
	}
	return tokens, user, err
}

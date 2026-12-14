package service

import (
	"context"
	"math"
	"strconv"
	"strings"
)

// CaptchaAction 定义分场景人机验证的业务动作枚举。
type CaptchaAction string

const (
	CaptchaActionLogin         CaptchaAction = "login"
	CaptchaActionSendCode      CaptchaAction = "send_code"
	CaptchaActionRegister      CaptchaAction = "register"
	CaptchaActionResetPassword CaptchaAction = "reset_password"
)

// NormalizeThemeMode 规范化默认主题模式，仅允许 light / dark / system，非法值回退为 light。
func NormalizeThemeMode(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "dark":
		return "dark"
	case "system":
		return "system"
	default:
		return DefaultThemeMode
	}
}

// SupportedSiteCurrencies 站点支持的展示货币清单（底层账本始终按 USD 记账，切换不影响后端数据）。
var SupportedSiteCurrencies = map[string]struct{}{
	"USD": {},
	"CNY": {},
	"EUR": {},
	"GBP": {},
	"JPY": {},
	"KRW": {},
	"HKD": {},
	"TWD": {},
	"SGD": {},
	"RUB": {},
	"VND": {},
}

// IsSupportedSiteCurrency 检查货币代码是否在支持清单内。
func IsSupportedSiteCurrency(raw string) bool {
	_, ok := SupportedSiteCurrencies[strings.ToUpper(strings.TrimSpace(raw))]
	return ok
}

// NormalizeSiteCurrency 规范化全站展示货币，非法值回退为 USD。
func NormalizeSiteCurrency(raw string) string {
	code := strings.ToUpper(strings.TrimSpace(raw))
	if _, ok := SupportedSiteCurrencies[code]; ok {
		return code
	}
	return DefaultSiteCurrency
}

// NormalizeSiteCurrencyRate 规范化全站展示汇率（1 USD = ? CNY），范围 [0.01, 1000]，非法值回退为默认值 7.2。
func NormalizeSiteCurrencyRate(rate float64) float64 {
	if math.IsNaN(rate) || math.IsInf(rate, 0) || rate <= 0 {
		return DefaultSiteCurrencyRate
	}
	if rate < 0.01 {
		return 0.01
	}
	if rate > 1000 {
		return 1000
	}
	return math.Round(rate*10000) / 10000
}

// NormalizePasswordLengthBounds 规范化注册与改密密码长度上下限。
// 约束范围：minLength ∈ [6, 32]，maxLength ∈ [minLength, 128]。
func NormalizePasswordLengthBounds(minLen, maxLen int) (int, int) {
	if minLen <= 0 {
		minLen = DefaultPasswordMinLength
	}
	if minLen < 6 {
		minLen = 6
	}
	if minLen > 32 {
		minLen = 32
	}

	if maxLen <= 0 {
		maxLen = DefaultPasswordMaxLength
	}
	if maxLen < minLen {
		maxLen = minLen
	}
	if maxLen > 128 {
		maxLen = 128
	}
	return minLen, maxLen
}

// NormalizeVerifyCodeTTLMinutes 规范化注册邮箱验证码有效时长（分钟），范围 [1, 60]。
func NormalizeVerifyCodeTTLMinutes(minutes int) int {
	if minutes <= 0 {
		return DefaultVerifyCodeTTLMinutes
	}
	if minutes < 1 {
		return 1
	}
	if minutes > 60 {
		return 60
	}
	return minutes
}

// NormalizeVerifyCodeCooldownSeconds 规范化发码冷却倒计时（秒），范围 [15, 300]。
func NormalizeVerifyCodeCooldownSeconds(seconds int) int {
	if seconds <= 0 {
		return DefaultVerifyCodeCooldownSeconds
	}
	if seconds < 15 {
		return 15
	}
	if seconds > 300 {
		return 300
	}
	return seconds
}

func parseBoolOrDefault(settings map[string]string, key string, defaultVal bool) bool {
	raw, ok := settings[key]
	if !ok {
		return defaultVal
	}
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "true", "1", "yes", "on":
		return true
	case "false", "0", "no", "off":
		return false
	default:
		return defaultVal
	}
}

func parseIntOrDefault(settings map[string]string, key string, defaultVal int) int {
	raw, ok := settings[key]
	if !ok || strings.TrimSpace(raw) == "" {
		return defaultVal
	}
	v, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return defaultVal
	}
	return v
}

func parseFloatOrDefault(settings map[string]string, key string, defaultVal float64) float64 {
	raw, ok := settings[key]
	if !ok || strings.TrimSpace(raw) == "" {
		return defaultVal
	}
	v, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return defaultVal
	}
	return v
}

// IsLoginAllowUsernameEnabled 返回是否允许“用户名或邮箱”混合登录（未配置时默认开启）。
func (s *SettingService) IsLoginAllowUsernameEnabled(ctx context.Context) bool {
	if s == nil || s.settingRepo == nil {
		return true
	}
	raw, err := s.settingRepo.GetValue(ctx, SettingKeyLoginAllowUsername)
	if err != nil || strings.TrimSpace(raw) == "" {
		return true
	}
	return !strings.EqualFold(strings.TrimSpace(raw), "false")
}

// GetPasswordLengthBounds 获取当前生效的新注册/改密密码最小与最大长度。
func (s *SettingService) GetPasswordLengthBounds(ctx context.Context) (int, int) {
	if s == nil || s.settingRepo == nil {
		return DefaultPasswordMinLength, DefaultPasswordMaxLength
	}
	values, err := s.settingRepo.GetMultiple(ctx, []string{
		SettingKeyPasswordMinLength,
		SettingKeyPasswordMaxLength,
	})
	if err != nil {
		return DefaultPasswordMinLength, DefaultPasswordMaxLength
	}
	minLen := parseIntOrDefault(values, SettingKeyPasswordMinLength, DefaultPasswordMinLength)
	maxLen := parseIntOrDefault(values, SettingKeyPasswordMaxLength, DefaultPasswordMaxLength)
	return NormalizePasswordLengthBounds(minLen, maxLen)
}

// GetVerifyCodePolicy 获取注册邮箱验证码有效期（分钟）与重发冷却秒数。
func (s *SettingService) GetVerifyCodePolicy(ctx context.Context) (ttlMinutes int, cooldownSeconds int) {
	if s == nil || s.settingRepo == nil {
		return DefaultVerifyCodeTTLMinutes, DefaultVerifyCodeCooldownSeconds
	}
	values, err := s.settingRepo.GetMultiple(ctx, []string{
		SettingKeyVerifyCodeTTLMinutes,
		SettingKeyVerifyCodeCooldownSeconds,
	})
	if err != nil {
		return DefaultVerifyCodeTTLMinutes, DefaultVerifyCodeCooldownSeconds
	}
	ttl := NormalizeVerifyCodeTTLMinutes(parseIntOrDefault(values, SettingKeyVerifyCodeTTLMinutes, DefaultVerifyCodeTTLMinutes))
	cd := NormalizeVerifyCodeCooldownSeconds(parseIntOrDefault(values, SettingKeyVerifyCodeCooldownSeconds, DefaultVerifyCodeCooldownSeconds))
	return ttl, cd
}

// IsCaptchaRequiredForAction 判断指定认证动作是否需要执行真人验证。
// 仅当系统已启用至少一家验证码服务商（Turnstile / 腾讯云 / 阿里云）且对应场景开关开启时返回 true。
func (s *SettingService) IsCaptchaRequiredForAction(ctx context.Context, action CaptchaAction) bool {
	if s == nil || s.settingRepo == nil {
		return false
	}
	var actionKey string
	defaultEnabled := true
	switch action {
	case CaptchaActionLogin:
		actionKey = SettingKeyCaptchaOnLogin
	case CaptchaActionSendCode:
		actionKey = SettingKeyCaptchaOnSendCode
	case CaptchaActionRegister:
		actionKey = SettingKeyCaptchaOnRegister
	case CaptchaActionResetPassword:
		actionKey = SettingKeyCaptchaOnResetPassword
	default:
		return true
	}

	values, err := s.settingRepo.GetMultiple(ctx, []string{
		SettingKeyTurnstileEnabled,
		SettingKeyTencentCaptchaEnabled,
		SettingKeyAliyunCaptchaEnabled,
		SettingKeyGeetestCaptchaEnabled,
		actionKey,
	})
	if err != nil {
		return defaultEnabled
	}

	anyProviderEnabled := values[SettingKeyTurnstileEnabled] == "true" ||
		values[SettingKeyTencentCaptchaEnabled] == "true" ||
		values[SettingKeyAliyunCaptchaEnabled] == "true" ||
		values[SettingKeyGeetestCaptchaEnabled] == "true"
	if !anyProviderEnabled {
		return false
	}
	return parseBoolOrDefault(values, actionKey, defaultEnabled)
}

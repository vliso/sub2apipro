//go:build unit

package service

import (
	"context"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

func TestVSVESettingHelpers_DefaultsAndNormalization(t *testing.T) {
	require.Equal(t, "light", NormalizeThemeMode(""))
	require.Equal(t, "light", NormalizeThemeMode("invalid"))
	require.Equal(t, "dark", NormalizeThemeMode(" DARK "))
	require.Equal(t, "system", NormalizeThemeMode("System"))

	require.Equal(t, "USD", NormalizeSiteCurrency(""))
	require.Equal(t, "USD", NormalizeSiteCurrency("XYZ"))
	require.Equal(t, "CNY", NormalizeSiteCurrency(" cny "))
	require.Equal(t, "EUR", NormalizeSiteCurrency("eur"))
	require.Equal(t, "JPY", NormalizeSiteCurrency("JPY"))
	require.True(t, IsSupportedSiteCurrency("VND"))
	require.False(t, IsSupportedSiteCurrency("BTC"))
	require.Equal(t, 7.2, NormalizeSiteCurrencyRate(0))
	require.Equal(t, 7.2, NormalizeSiteCurrencyRate(-5))
	require.Equal(t, 0.01, NormalizeSiteCurrencyRate(0.001))
	require.Equal(t, 1000.0, NormalizeSiteCurrencyRate(9999))
	require.Equal(t, 7.25, NormalizeSiteCurrencyRate(7.25))

	minLen, maxLen := NormalizePasswordLengthBounds(0, 0)
	require.Equal(t, 8, minLen)
	require.Equal(t, 20, maxLen)

	minLen, maxLen = NormalizePasswordLengthBounds(4, 10)
	require.Equal(t, 6, minLen)
	require.Equal(t, 10, maxLen)

	minLen, maxLen = NormalizePasswordLengthBounds(16, 12)
	require.Equal(t, 16, minLen)
	require.Equal(t, 16, maxLen)

	require.Equal(t, 10, NormalizeVerifyCodeTTLMinutes(0))
	require.Equal(t, 60, NormalizeVerifyCodeTTLMinutes(120))
	require.Equal(t, 60, NormalizeVerifyCodeCooldownSeconds(0))
	require.Equal(t, 15, NormalizeVerifyCodeCooldownSeconds(5))
}

func TestSettingService_GetPublicSettings_VSVEDefaults(t *testing.T) {
	repo := &settingPublicRepoStub{values: map[string]string{}}
	svc := NewSettingService(repo, &config.Config{})

	pub, err := svc.GetPublicSettings(context.Background())
	require.NoError(t, err)
	require.Equal(t, "VSVE", pub.SiteName)
	require.Equal(t, "/brand/vsve-logo-light.png", pub.SiteLogoLight)
	require.Equal(t, "/brand/vsve-logo-dark.png", pub.SiteLogoDark)
	require.Equal(t, "/favicon.ico", pub.SiteFavicon)
	require.Equal(t, "light", pub.DefaultThemeMode)
	require.Equal(t, "USD", pub.SiteCurrency)
	require.Equal(t, 7.2, pub.SiteCurrencyRate)
	require.True(t, pub.LoginAllowUsername)
	require.Equal(t, 8, pub.PasswordMinLength)
	require.Equal(t, 20, pub.PasswordMaxLength)
	require.Equal(t, 60, pub.VerifyCodeCooldownSeconds)
	require.True(t, pub.CaptchaOnLogin)
	require.True(t, pub.CaptchaOnSendCode)
	require.True(t, pub.CaptchaOnRegister)
	require.True(t, pub.CaptchaOnResetPassword)
}

func TestSettingService_IsCaptchaRequiredForAction(t *testing.T) {
	ctx := context.Background()

	// No captcha provider enabled -> always false even when action switches default to true.
	svcNoProvider := NewSettingService(&settingPublicRepoStub{values: map[string]string{}}, &config.Config{})
	require.False(t, svcNoProvider.IsCaptchaRequiredForAction(ctx, CaptchaActionLogin))
	require.False(t, svcNoProvider.IsCaptchaRequiredForAction(ctx, CaptchaActionRegister))

	// Turnstile enabled, login=true (default), register=false -> login requires captcha, register does not.
	svcSelective := NewSettingService(&settingPublicRepoStub{values: map[string]string{
		SettingKeyTurnstileEnabled:  "true",
		SettingKeyCaptchaOnRegister: "false",
	}}, &config.Config{})
	require.True(t, svcSelective.IsCaptchaRequiredForAction(ctx, CaptchaActionLogin))
	require.True(t, svcSelective.IsCaptchaRequiredForAction(ctx, CaptchaActionSendCode))
	require.False(t, svcSelective.IsCaptchaRequiredForAction(ctx, CaptchaActionRegister))
	require.True(t, svcSelective.IsCaptchaRequiredForAction(ctx, CaptchaActionResetPassword))
}

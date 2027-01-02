//go:build unit

package service

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestExtractOriginFromURLRejectsCSPInjectionAndWildcards(t *testing.T) {
	t.Parallel()

	require.Equal(t, "https://pay.papamii.cn", extractOriginFromURL("https://pay.papamii.cn/api/pay/submit"))
	require.Equal(t, "https://pay.example.com:8443", extractOriginFromURL("https://pay.example.com:8443/checkout"))
	require.Equal(t, "http://127.0.0.1:8080", extractOriginFromURL("http://127.0.0.1:8080/pay"))

	// Must reject wildcards, CSP separators, userinfo, invalid ports, and non-HTTP schemes.
	for _, malicious := range []string{
		"https://*",
		"https://*.example.com",
		"https://pay.example.com;frame-ancestors",
		"https://pay.example.com,default-src",
		"https://user:pass@pay.example.com",
		"https://pay.example.com:99999",
		"javascript:alert(1)",
	} {
		require.Emptyf(t, extractOriginFromURL(malicious), "extractOriginFromURL should reject %q", malicious)
	}
}

func TestDetectClaudeSafeguardErrorDoesNotFalsePositiveOnPlainInvalidPrompt(t *testing.T) {
	t.Parallel()

	// Generic parameter/format invalid_prompt must NOT trigger hard Claude Safeguard block.
	plainPayload := []byte(`{"type":"error","error":{"type":"invalid_request_error","code":"invalid_prompt","message":"prompt exceeds maximum length"}}`)
	hit, _, _ := DetectClaudeSafeguardError(http.StatusBadRequest, plainPayload)
	require.False(t, hit)

	// Genuine policy/safety invalid_prompt MUST still be detected.
	policyPayload := []byte(`{"type":"error","error":{"type":"invalid_request_error","code":"invalid_prompt","message":"Your prompt was flagged as potentially violating our usage policy."}}`)
	hit, _, _ = DetectClaudeSafeguardError(http.StatusBadRequest, policyPayload)
	require.True(t, hit)
}

func TestParseAnthropicUnixResetTimeNormalizesMillisAndRejectsOutOfBounds(t *testing.T) {
	t.Parallel()

	now := time.Unix(1770000000, 0)

	// Valid 10-digit seconds timestamp (+1h).
	tsSec, ok := parseAnthropicUnixResetTime("1770003600", now)
	require.True(t, ok)
	require.Equal(t, now.Add(time.Hour), tsSec)

	// Valid 13-digit millisecond timestamp (+1h) normalized to seconds.
	tsMs, ok := parseAnthropicUnixResetTime("1770003600000", now)
	require.True(t, ok)
	require.Equal(t, now.Add(time.Hour), tsMs)

	// Past timestamp rejected.
	_, ok = parseAnthropicUnixResetTime("1769999000", now)
	require.False(t, ok)

	// Far-future timestamp (>30d) rejected.
	_, ok = parseAnthropicUnixResetTime("1800000000", now)
	require.False(t, ok)
}

func TestIsAccountExpiredForPlugin(t *testing.T) {
	t.Parallel()

	now := time.Now()
	past := now.Add(-time.Minute)
	future := now.Add(time.Hour)

	require.True(t, isAccountExpiredForPlugin(&Account{
		Status:             StatusActive,
		AutoPauseOnExpired: true,
		ExpiresAt:          &past,
	}, now))
	require.False(t, isAccountExpiredForPlugin(&Account{
		Status:             StatusActive,
		AutoPauseOnExpired: true,
		ExpiresAt:          &future,
	}, now))
	require.False(t, isAccountExpiredForPlugin(&Account{
		Status:             StatusActive,
		AutoPauseOnExpired: false,
		ExpiresAt:          &past,
	}, now))
}

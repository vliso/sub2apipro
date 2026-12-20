//go:build unit

package service

import (
	"math"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/require"
)

func TestValidateCreateAPIKeyRequestNumericLimits(t *testing.T) {
	positiveExpiry := 1
	require.NoError(t, validateCreateAPIKeyRequest(CreateAPIKeyRequest{
		Quota: 1e100, RateLimit5h: 1e100, ExpiresInDays: &positiveExpiry,
	}))
	require.NoError(t, validateCreateAPIKeyRequest(CreateAPIKeyRequest{}))

	invalidExpiry := 0
	tests := []CreateAPIKeyRequest{
		{Quota: -1},
		{Quota: math.NaN()},
		{Quota: math.Inf(1)},
		{RateLimit5h: -1},
		{RateLimit1d: math.NaN()},
		{RateLimit7d: math.Inf(-1)},
		{ExpiresInDays: &invalidExpiry},
	}
	for _, req := range tests {
		require.Error(t, validateCreateAPIKeyRequest(req))
	}
}

func TestValidateUpdateAPIKeyRequestNumericLimits(t *testing.T) {
	zero, large, negative, nan, inf := 0.0, 1e100, -1.0, math.NaN(), math.Inf(1)
	require.NoError(t, validateUpdateAPIKeyRequest(UpdateAPIKeyRequest{Quota: &zero, RateLimit7d: &large}))

	for _, req := range []UpdateAPIKeyRequest{
		{Quota: &negative},
		{RateLimit5h: &nan},
		{RateLimit1d: &inf},
		{RateLimit7d: &negative},
	} {
		require.Error(t, validateUpdateAPIKeyRequest(req))
	}
}

func TestNormalizeAPIKeyTextFields_PlainTextNoHTMLEscaping(t *testing.T) {
	// Must preserve &, ', " verbatim instead of escaping to &amp; / &#39;, while stripping control chars.
	require.Equal(t, `R&D "Cursor" 'Prod'`, normalizeAPIKeyName("  R&D \"Cursor\" 'Prod'\x00\n\t  "))
	require.Equal(t, 100, utf8.RuneCountInString(normalizeAPIKeyName(strings.Repeat("键", 150))))

	// Notes allow newlines and tabs, strip other control chars, and cap at 500 runes.
	require.Equal(t, "Line 1 & Line 2\n\t\"Quoted\"", normalizeAPIKeyNotes("  Line 1 & Line 2\x00\n\t\"Quoted\"  "))
	require.Equal(t, 500, utf8.RuneCountInString(normalizeAPIKeyNotes(strings.Repeat("注", 600))))
}

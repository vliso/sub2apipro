//go:build unit

package repository

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/require"
)

func TestTruncateRunes_PreservesValidUTF8(t *testing.T) {
	cn := strings.Repeat("上游模型额度不足🔥", 30) // 270 runes, > 180
	out := truncateRunes(cn, accountQualityMaxMessageLen)
	require.True(t, utf8.ValidString(out), "truncated string must remain valid UTF-8")
	require.True(t, strings.HasSuffix(out, "..."))
	require.Equal(t, accountQualityMaxMessageLen+3, utf8.RuneCountInString(out))

	short := "简短错误"
	require.Equal(t, short, truncateRunes(short, accountQualityMaxMessageLen))
}

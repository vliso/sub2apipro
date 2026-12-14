//go:build unit

package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBuiltinAvatars_WhitelistAndNormalization(t *testing.T) {
	for _, path := range BuiltinAvatarPaths {
		require.True(t, IsBuiltinAvatarPath(path))
		require.NoError(t, ValidateUserAvatar(path))

		input, err := normalizeUserAvatarInput(path)
		require.NoError(t, err)
		require.Equal(t, "builtin", input.StorageProvider)
		require.Equal(t, path, input.URL)
		require.Equal(t, "image/jpeg", input.ContentType)
	}

	// Non-whitelisted relative paths must still be rejected.
	for _, bad := range []string{"/avatars/alice.png", "/avatars/tx99.jpg", "/avatars/../etc/passwd", "javascript:alert(1)"} {
		require.False(t, IsBuiltinAvatarPath(bad))
		require.ErrorIs(t, ValidateUserAvatar(bad), ErrAvatarInvalid)
	}
}

func TestPickRandomBuiltinAvatarPath(t *testing.T) {
	seen := make(map[string]bool)
	for i := 0; i < 40; i++ {
		path := PickRandomBuiltinAvatarPath()
		require.True(t, IsBuiltinAvatarPath(path))
		seen[path] = true
	}
	require.Greater(t, len(seen), 1, "random picker should distribute across built-in avatars")
}

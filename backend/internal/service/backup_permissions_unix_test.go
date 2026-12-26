//go:build unit && !windows

package service

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func requirePrivateBackup(t *testing.T, _ string, info os.FileInfo, perm os.FileMode) {
	t.Helper()
	require.Equal(t, perm, info.Mode().Perm())
}

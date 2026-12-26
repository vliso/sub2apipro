//go:build unit

package service

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/sys/windows"
)

func requirePrivateBackup(t *testing.T, path string, _ os.FileInfo, _ os.FileMode) {
	t.Helper()
	sd, err := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
	require.NoError(t, err)
	control, _, err := sd.Control()
	require.NoError(t, err)
	require.NotZero(t, control&windows.SE_DACL_PROTECTED)
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	require.NoError(t, err)
	rules := sd.String()
	require.Contains(t, rules, "(A;;FA;;;SY)")
	count := 1
	if !user.User.Sid.IsWellKnown(windows.WinLocalSystemSid) {
		// Convert through Windows so aliases such as LA (local administrator)
		// and numeric account SIDs are compared in the same canonical form.
		expected, err := windows.SecurityDescriptorFromString("D:(A;;FA;;;" + user.User.Sid.String() + ")")
		require.NoError(t, err)
		require.Contains(t, rules, strings.TrimPrefix(expected.String(), "D:"))
		count++
	}
	require.Equal(t, count, strings.Count(rules, "("), rules)
}

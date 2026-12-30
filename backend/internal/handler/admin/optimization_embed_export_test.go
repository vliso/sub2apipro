//go:build unit && embed

package admin

import (
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

// The public handler package imports admin. Expose the shared in-memory
// fixture to admin_test without adding a production API or an import cycle.
func NewOptimizationFixture(t *testing.T, stored map[string]string) (*SettingHandler, *service.SettingService) {
	t.Helper()
	h, _ := newStepUpSwitchTestHandler(t, stored)
	return h, h.settingService
}

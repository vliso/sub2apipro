//go:build unit

package admin

import (
	"net/http"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/pkg/optimization"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestWebsiteOptimizationAdminRoundTrip(t *testing.T) {
	h, repo := newStepUpSwitchTestHandler(t, map[string]string{service.SettingKeySiteName: "Original"})
	cfg := optimization.Default()
	cfg.SEO.Title = "Custom homepage"
	cfg.GEO.LLMS = false
	cfg.Verification["360-site-verification"] = "code-123"
	payload := map[string]any{service.SettingKeyWebsiteOptimization: cfg}
	rec := doUpdateSettings(t, h, payload, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), "Custom homepage")
	original := repo.values[service.SettingKeyWebsiteOptimization]
	require.NotEmpty(t, original)
	require.Equal(t, cfg, optimization.Parse(original))
	require.Equal(t, "Original", repo.values[service.SettingKeySiteName])
	rec = doUpdateSettings(t, h, map[string]any{"site_name": "Renamed"}, nil)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, original, repo.values[service.SettingKeyWebsiteOptimization])
	cfg.SEO.Canonical = "https://example.org/wrong"
	rec = doUpdateSettings(t, h, map[string]any{"site_name": "Broken", service.SettingKeyWebsiteOptimization: cfg}, nil)
	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.Equal(t, original, repo.values[service.SettingKeyWebsiteOptimization])
	require.Equal(t, "Renamed", repo.values[service.SettingKeySiteName])
}

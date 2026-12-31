//go:build unit

package admin

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/optimization"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestWebsiteOptimizationFallbackOriginReadOnly(t *testing.T) {
	h, repo := newStepUpSwitchTestHandler(t, map[string]string{service.SettingKeySiteName: "Original"})
	cfg := &config.Config{Default: config.DefaultConfig{UserConcurrency: 5}}
	cfg.Server.FrontendURL = "https://portal.example:8443/site?source=internal"
	h.settingService = service.NewSettingService(repo, cfg)
	assertOrigin := func(w *httptest.ResponseRecorder) {
		t.Helper()
		require.Equal(t, http.StatusOK, w.Code)
		var response struct {
			Data struct {
				Origin      string `json:"optimization_fallback_origin"`
				FrontendURL string `json:"frontend_url"`
			} `json:"data"`
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
		require.Equal(t, "https://portal.example:8443", response.Data.Origin)
		require.Empty(t, response.Data.FrontendURL)
	}
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "https://admin.example/api/v1/admin/settings", nil)
	h.GetSettings(c)
	assertOrigin(w)
	assertOrigin(doUpdateSettings(t, h, map[string]any{
		"site_name": "Renamed", "optimization_fallback_origin": "https://other.example",
	}, nil))
	require.Empty(t, repo.values[service.SettingKeyFrontendURL])
	require.NotContains(t, repo.values, "optimization_fallback_origin")
}

func TestWebsiteOptimizationAdminRoundTrip(t *testing.T) {
	h, repo := newStepUpSwitchTestHandler(t, map[string]string{service.SettingKeySiteName: "Original"})
	cfg := optimization.Default()
	cfg.SEO.Description = "Custom homepage"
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

func TestWebsiteOptimizationRetiredTitlesAreNotStored(t *testing.T) {
	h, repo := newStepUpSwitchTestHandler(t, map[string]string{service.SettingKeySiteName: "Portal"})
	rec := doUpdateSettings(t, h, map[string]any{
		service.SettingKeyWebsiteOptimization: json.RawMessage(`{
			"seo": {"title":"Legacy global","pages":{"/":{"title":"Legacy home"},"/docs":{"title":"Legacy docs","description":"Guide"}}},
			"social": {"title":"Share site","pages":{"/docs":{"title":"Share docs"}}}
		}`),
	}, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	stored := repo.values[service.SettingKeyWebsiteOptimization]
	require.NotContains(t, stored, "Legacy")
	require.NotContains(t, rec.Body.String(), "Legacy")
	cfg := optimization.Parse(stored)
	require.Equal(t, "Guide", cfg.SEO.Pages["/docs"].Description)
	require.Equal(t, "Share site", cfg.Social.Title)
	require.Equal(t, "Share docs", cfg.Social.Pages["/docs"].Title)
}

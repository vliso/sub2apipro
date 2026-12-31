//go:build unit

package service

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

func TestWebsiteOptimizationPublicBoundary(t *testing.T) {
	repo := &settingPublicRepoStub{values: map[string]string{
		SettingKeySiteName:              "Portal",
		SettingKeySiteSubtitle:          "统一模型服务",
		SettingKeyFrontendURL:           "https://portal.example",
		SettingKeyModelPlazaEnabled:     "true",
		SettingKeyModelPlazaRequireAuth: "true",
		SettingKeyWebsiteOptimization:   `{"geo":{"intro":"not for html"},"verification":{"test-verification":"private-code"},"seo":{"title":"Welcome","pages":{"/pricing":{"title":"private pricing"}}}}`,
	}}
	svc := NewSettingService(repo, &config.Config{})
	ctx := context.Background()
	result, err := svc.GetPublicSettingsForInjection(ctx)
	require.NoError(t, err)
	payload := result.(*PublicSettingsInjectionPayload)
	pages, codes := payload.OptimizationHead()
	require.Equal(t, "Portal - 统一模型服务", pages["/"].Title)
	require.Equal(t, "https://portal.example/docs", pages["/docs"].Canonical)
	require.Equal(t, "private-code", codes["test-verification"])
	require.NotContains(t, pages, "/pricing")
	raw, err := json.Marshal(payload)
	require.NoError(t, err)
	for _, str := range []string{"Welcome", "not for html", "private-code", "private pricing", "website_optimization", "optimization_fallback_origin"} {
		require.NotContains(t, string(raw), str)
	}
	repo.values[SettingKeyModelPlazaRequireAuth] = "false"
	site, err := svc.OptimizationSite(ctx)
	require.NoError(t, err)
	require.True(t, site.PublicPricing)
	repo.values[SettingKeyBackendModeEnabled] = "true"
	site, err = svc.OptimizationSite(ctx)
	require.NoError(t, err)
	require.Empty(t, site.Pages())
}

func TestWebsiteOptimizationOriginPrecedence(t *testing.T) {
	cfg := &config.Config{}
	cfg.Server.FrontendURL = "https://fallback.example/portal?source=internal"
	svc := NewSettingService(nil, cfg)
	settings := map[string]string{}
	require.Equal(t, "https://fallback.example", svc.optimizationSite(settings).Origin())
	settings[SettingKeyFrontendURL] = "https://frontend.example/app"
	require.Equal(t, "https://frontend.example", svc.optimizationSite(settings).Origin())
	settings[SettingKeyWebsiteOptimization] = `{"seo":{"canonical":"https://canonical.example"}}`
	require.Equal(t, "https://canonical.example", svc.optimizationSite(settings).Origin())
	cfg.Server.FrontendURL = "https://user:password@fallback.example"
	require.Empty(t, svc.OptimizationFallbackOrigin())
}

func TestWebsiteOptimizationClearedSubtitle(t *testing.T) {
	repo := &settingPublicRepoStub{values: map[string]string{SettingKeySiteName: "Portal"}}
	svc := NewSettingService(repo, &config.Config{})
	require.Equal(t, "Subscription to API Conversion Platform", svc.parseSettings(repo.values).SiteSubtitle)
	repo.values[SettingKeySiteSubtitle] = ""
	require.Empty(t, svc.parseSettings(repo.values).SiteSubtitle)
	result, err := svc.GetPublicSettingsForInjection(context.Background())
	require.NoError(t, err)
	payload := result.(*PublicSettingsInjectionPayload)
	require.Empty(t, payload.SiteSubtitle)
	pages, _ := payload.OptimizationHead()
	require.Equal(t, "Portal", pages["/"].Title)
}

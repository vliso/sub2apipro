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
	require.Equal(t, "Welcome", pages["/"].Title)
	require.Equal(t, "https://portal.example/docs", pages["/docs"].Canonical)
	require.Equal(t, "private-code", codes["test-verification"])
	require.NotContains(t, pages, "/pricing")
	raw, err := json.Marshal(payload)
	require.NoError(t, err)
	for _, str := range []string{"not for html", "private-code", "private pricing", "website_optimization"} {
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

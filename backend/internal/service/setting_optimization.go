package service

import (
	"context"
	"github.com/Wei-Shaw/sub2api/internal/pkg/optimization"
)

func (s *SettingService) optimizationSite(m map[string]string) optimization.Site {
	fallback := ""
	if s.cfg != nil {
		fallback = s.cfg.Server.FrontendURL
	}
	return optimization.Site{
		Config:        optimization.Parse(m[SettingKeyWebsiteOptimization]),
		Name:          s.getStringOrDefault(m, SettingKeySiteName, DefaultSiteName),
		Subtitle:      s.getStringOrDefault(m, SettingKeySiteSubtitle, "Subscription to API Conversion Platform"),
		API:           m[SettingKeyAPIBaseURL],
		Logo:          firstNonEmpty(m[SettingKeySiteLogo], m[SettingKeySiteLogoLight], DefaultSiteLogoLight),
		FrontendURL:   firstNonEmpty(m[SettingKeyFrontendURL], fallback),
		BackendOnly:   m[SettingKeyBackendModeEnabled] == "true",
		PublicPricing: m[SettingKeyModelPlazaEnabled] == "true" && m[SettingKeyModelPlazaRequireAuth] != "true",
	}
}

func (s *SettingService) OptimizationSite(ctx context.Context) (optimization.Site, error) {
	m, err := s.settingRepo.GetMultiple(ctx, []string{SettingKeyWebsiteOptimization, SettingKeyFrontendURL, SettingKeySiteName, SettingKeySiteSubtitle, SettingKeyAPIBaseURL, SettingKeySiteLogo, SettingKeySiteLogoLight, SettingKeyBackendModeEnabled, SettingKeyModelPlazaEnabled, SettingKeyModelPlazaRequireAuth})
	if err != nil {
		return optimization.Site{}, err
	}
	return s.optimizationSite(m), nil
}

func (p *PublicSettingsInjectionPayload) OptimizationHead() (optimization.Pages, map[string]string) {
	return p.OptimizationPages, p.SiteVerification
}

package service

import (
	"context"

	"github.com/Wei-Shaw/sub2api/internal/pkg/optimization"
)

// OptimizationFallbackOrigin exposes only the configured scheme and authority
// for admin previews. It is not a persisted setting or a request Host default.
func (s *SettingService) OptimizationFallbackOrigin() string {
	if s == nil || s.cfg == nil {
		return ""
	}
	return (optimization.Site{FrontendURL: s.cfg.Server.FrontendURL}).Origin()
}

// An explicitly cleared subtitle leaves the homepage title as the site name.
func siteSubtitle(settings map[string]string) string {
	if subtitle, present := settings[SettingKeySiteSubtitle]; present {
		return subtitle
	}
	return "Subscription to API Conversion Platform"
}

func (s *SettingService) optimizationSite(m map[string]string) optimization.Site {
	return optimization.Site{
		Config:        optimization.Parse(m[SettingKeyWebsiteOptimization]),
		Name:          s.getStringOrDefault(m, SettingKeySiteName, DefaultSiteName),
		Subtitle:      siteSubtitle(m),
		API:           m[SettingKeyAPIBaseURL],
		Logo:          firstNonEmpty(m[SettingKeySiteLogo], m[SettingKeySiteLogoLight], DefaultSiteLogoLight),
		FrontendURL:   firstNonEmpty(m[SettingKeyFrontendURL], s.OptimizationFallbackOrigin()),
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

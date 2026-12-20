package routes

import (
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// RegisterSiteChangesRoutes registers the public/authenticated site model & pricing changelog route.
// Mirrors ModelPlaza visibility and auth policy via OptionalJWT + BackendModeUserGuard.
func RegisterSiteChangesRoutes(
	v1 *gin.RouterGroup,
	h *handler.Handlers,
	optionalJWT middleware.OptionalJWTAuthMiddleware,
	settingService *service.SettingService,
	panelRateLimiter *middleware.PanelRateLimiter,
) {
	if h == nil || h.SiteChange == nil {
		return
	}
	changes := v1.Group("/site-changes")
	changes.Use(panelRateLimiter.PublicIP())
	changes.Use(gin.HandlerFunc(optionalJWT))
	changes.Use(middleware.BackendModeUserGuard(settingService))
	{
		changes.GET("", h.SiteChange.List)
	}
}

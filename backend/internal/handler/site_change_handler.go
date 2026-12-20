package handler

import (
	"log/slog"
	"strconv"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// SiteChangeHandler serves public/authenticated model availability & pricing change records.
type SiteChangeHandler struct {
	siteChangeService *service.SiteChangeService
	apiKeyService     *service.APIKeyService
	settingService    *service.SettingService
}

// NewSiteChangeHandler constructs a SiteChangeHandler.
func NewSiteChangeHandler(
	siteChangeService *service.SiteChangeService,
	apiKeyService *service.APIKeyService,
	settingService *service.SettingService,
) *SiteChangeHandler {
	return &SiteChangeHandler{
		siteChangeService: siteChangeService,
		apiKeyService:     apiKeyService,
		settingService:    settingService,
	}
}

// List returns visible model added / removed / price_changed records.
// GET /api/v1/site-changes?type=all|added|removed|price_changed&q=...&page=1&page_size=20&refresh=0|1
func (h *SiteChangeHandler) List(c *gin.Context) {
	if h.settingService == nil || h.siteChangeService == nil {
		response.NotFound(c, "Site changes feature is not enabled")
		return
	}
	rt := h.settingService.GetSiteChangesRuntime(c.Request.Context())
	if !rt.Enabled {
		response.NotFound(c, "Site changes feature is not enabled")
		return
	}

	subject, authed := middleware.GetAuthSubjectFromContext(c)
	if rt.RequireAuth && !authed {
		response.Unauthorized(c, "Authentication required")
		return
	}

	var allowedGroupIDs []int64
	var restrictPublicGroups bool
	var userRates map[int64]float64
	if authed && h.apiKeyService != nil {
		allowedMap, restrictPub, err := h.apiKeyService.GetUserGroupVisibility(c.Request.Context(), subject.UserID)
		if err != nil {
			response.ErrorFrom(c, err)
			return
		}
		restrictPublicGroups = restrictPub
		allowedGroupIDs = make([]int64, 0, len(allowedMap))
		for gid := range allowedMap {
			allowedGroupIDs = append(allowedGroupIDs, gid)
		}

		userRates, err = h.apiKeyService.GetUserGroupRates(c.Request.Context(), subject.UserID)
		if err != nil {
			slog.Warn("site_changes_user_rates_failed", "error", err, "user_id", subject.UserID)
			userRates = nil
		}
	}

	page, _ := strconv.Atoi(strings.TrimSpace(c.DefaultQuery("page", "1")))
	pageSize, _ := strconv.Atoi(strings.TrimSpace(c.DefaultQuery("page_size", "20")))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}

	changeType := strings.ToLower(strings.TrimSpace(c.DefaultQuery("type", "all")))
	switch changeType {
	case "", "all", service.SiteChangeTypeAdded, service.SiteChangeTypeRemoved, service.SiteChangeTypePriceChanged:
	default:
		changeType = "all"
	}

	userRole, _ := middleware.GetUserRoleFromContext(c)
	res, err := h.siteChangeService.ListChanges(c.Request.Context(), service.SiteChangeListFilter{
		AllowedGroupIDs:      allowedGroupIDs,
		Authenticated:        authed,
		RestrictPublicGroups: restrictPublicGroups,
		ChangeType:           changeType,
		Query:                truncateQueryRunes(c.Query("q"), 100),
		Page:                 page,
		PageSize:             pageSize,
		// Only admins may trigger an explicit on-demand refresh (still bounded by service min cooldown).
		ForceRefresh: authed && userRole == service.RoleAdmin && c.Query("refresh") == "1",
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}

	// Apply user-specific group multiplier when configured so displayed prices match actual billing.
	if len(userRates) > 0 && len(res.Items) > 0 {
		for i := range res.Items {
			if rate, ok := userRates[res.Items[i].GroupID]; ok {
				res.Items[i].OldPricing = service.ScalePricingForUser(res.Items[i].OldPricing, rate)
				res.Items[i].NewPricing = service.ScalePricingForUser(res.Items[i].NewPricing, rate)
			}
		}
	}

	response.Success(c, res)
}

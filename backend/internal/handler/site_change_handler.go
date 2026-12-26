package handler

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/url"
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

// Clear deletes historical site change records according to admin-specified criteria.
// DELETE /api/v1/admin/site-changes
func (h *SiteChangeHandler) Clear(c *gin.Context) {
	if h.siteChangeService == nil {
		response.NotFound(c, "Site changes service is not available")
		return
	}

	var req service.SiteChangeCleanupFilter
	// Never combine two sources of destructive filters.
	if c.Request == nil || c.Request.Body == nil || c.Request.Body == http.NoBody {
		rawQuery := ""
		if c.Request != nil && c.Request.URL != nil {
			rawQuery = c.Request.URL.RawQuery
		}
		q, parseErr := url.ParseQuery(rawQuery)
		if parseErr != nil || !bindCleanupQuery(q, &req) {
			response.BadRequest(c, "Invalid cleanup query")
			return
		}
	} else {
		dec := json.NewDecoder(c.Request.Body)
		dec.DisallowUnknownFields()
		err := dec.Decode(&req)
		if err == io.EOF {
			q, parseErr := url.ParseQuery(c.Request.URL.RawQuery)
			if parseErr != nil || !bindCleanupQuery(q, &req) {
				response.BadRequest(c, "Invalid cleanup query")
				return
			}
		} else if err != nil || c.Request.URL.RawQuery != "" || dec.Decode(new(any)) != io.EOF {
			response.BadRequest(c, "Invalid cleanup request")
			return
		}
	}
	res, err := h.siteChangeService.ClearChanges(c.Request.Context(), req)
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, res)
}

func bindCleanupQuery(q url.Values, req *service.SiteChangeCleanupFilter) bool {
	for key, values := range q {
		if len(values) != 1 || strings.TrimSpace(values[0]) == "" {
			return false
		}
		value := strings.TrimSpace(values[0])
		var err error
		switch key {
		case "mode":
			req.Mode = value
		case "change_type":
			req.ChangeType = value
		case "before_days":
			req.BeforeDays, err = strconv.Atoi(value)
			if req.BeforeDays <= 0 {
				return false
			}
		case "group_id":
			req.GroupID, err = strconv.ParseInt(value, 10, 64)
			if req.GroupID <= 0 {
				return false
			}
		case "confirm_all":
			req.ConfirmAll, err = strconv.ParseBool(value)
		case "reset_baseline":
			req.ResetBaseline, err = strconv.ParseBool(value)
		default:
			return false
		}
		if err != nil {
			return false
		}
	}
	return true
}

// DeleteByID deletes a single site change record by ID.
// DELETE /api/v1/admin/site-changes/:id
func (h *SiteChangeHandler) DeleteByID(c *gin.Context) {
	if h.siteChangeService == nil {
		response.NotFound(c, "Site changes service is not available")
		return
	}

	id, err := strconv.ParseInt(strings.TrimSpace(c.Param("id")), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "Invalid site change ID")
		return
	}

	deleted, err := h.siteChangeService.DeleteChangeByID(c.Request.Context(), id)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if !deleted {
		response.NotFound(c, "Site change record not found")
		return
	}
	response.Success(c, gin.H{"deleted": true, "id": id})
}

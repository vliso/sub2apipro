//go:build unit

package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type siteChangeTestSettingRepo struct {
	service.SettingRepository
	values map[string]string
}

func (r siteChangeTestSettingRepo) GetMultiple(_ context.Context, keys []string) (map[string]string, error) {
	out := make(map[string]string, len(keys))
	for _, k := range keys {
		if v, ok := r.values[k]; ok {
			out[k] = v
		}
	}
	return out, nil
}

type siteChangeTestRepo struct {
	result     service.SiteChangeListResult
	lastFilter *service.SiteChangeListFilter
}

func (r *siteChangeTestRepo) GetSnapshot(context.Context) (string, []service.SiteCatalogSnapshotEntry, bool, error) {
	return "", nil, true, nil
}

func (r *siteChangeTestRepo) SaveSnapshotAndChanges(
	context.Context,
	string,
	[]service.SiteCatalogSnapshotEntry,
	[]service.SiteModelChange,
	time.Time,
) error {
	return nil
}

func (r *siteChangeTestRepo) ListChanges(_ context.Context, f service.SiteChangeListFilter) (service.SiteChangeListResult, error) {
	if r.lastFilter != nil {
		*r.lastFilter = f
	}
	return r.result, nil
}

func TestSiteChangeHandler_DisabledReturns404(t *testing.T) {
	gin.SetMode(gin.TestMode)
	plazaSvc := service.NewModelPlazaService(plazaVaryChannelRepo{}, plazaVaryGroupRepo{}, nil, nil, nil)
	settingSvc := service.NewSettingService(siteChangeTestSettingRepo{
		values: map[string]string{
			service.SettingKeyModelPlazaEnabled:  "true",
			service.SettingKeySiteChangesEnabled: "false",
		},
	}, &config.Config{})
	changeSvc := service.NewSiteChangeService(plazaSvc, &siteChangeTestRepo{})
	h := NewSiteChangeHandler(changeSvc, nil, settingSvc)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/site-changes", nil)

	h.List(c)
	require.Equal(t, http.StatusNotFound, w.Code)
}

func TestSiteChangeHandler_RequireAuthReturns401ForAnonymous(t *testing.T) {
	gin.SetMode(gin.TestMode)
	plazaSvc := service.NewModelPlazaService(plazaVaryChannelRepo{}, plazaVaryGroupRepo{}, nil, nil, nil)
	settingSvc := service.NewSettingService(siteChangeTestSettingRepo{
		values: map[string]string{
			service.SettingKeyModelPlazaEnabled:     "true",
			service.SettingKeyModelPlazaRequireAuth: "true",
			service.SettingKeySiteChangesEnabled:    "true",
		},
	}, &config.Config{})
	changeSvc := service.NewSiteChangeService(plazaSvc, &siteChangeTestRepo{})
	h := NewSiteChangeHandler(changeSvc, nil, settingSvc)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/site-changes", nil)

	h.List(c)
	require.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestSiteChangeHandler_PublicEnabledReturnsList(t *testing.T) {
	gin.SetMode(gin.TestMode)
	plazaSvc := service.NewModelPlazaService(plazaVaryChannelRepo{}, plazaVaryGroupRepo{}, nil, nil, nil)
	settingSvc := service.NewSettingService(siteChangeTestSettingRepo{
		values: map[string]string{
			service.SettingKeyModelPlazaEnabled:  "true",
			service.SettingKeySiteChangesEnabled: "true",
		},
	}, &config.Config{})
	price := 2.5
	now := time.Now().UTC()
	changeSvc := service.NewSiteChangeService(plazaSvc, &siteChangeTestRepo{
		result: service.SiteChangeListResult{
			UpdatedAt: &now,
			Items: []service.SiteModelChange{
				{
					ID:            1,
					BatchID:       "batch-1",
					OccurredAt:    now,
					GroupID:       10,
					GroupName:     "OpenAI",
					GroupPlatform: "openai",
					ModelName:     "gpt-5",
					ChangeType:    service.SiteChangeTypeAdded,
					BillingMode:   string(service.BillingModeToken),
					NewPricing:    &service.SiteChangePricingSnapshot{BillingMode: string(service.BillingModeToken), RateMultiplier: 1, Input: &price},
				},
			},
			Counts:   service.SiteChangeCounts{All: 1, Added: 1},
			Total:    1,
			Page:     1,
			PageSize: 20,
		},
	})
	h := NewSiteChangeHandler(changeSvc, nil, settingSvc)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/site-changes?type=added&page=1&page_size=20", nil)

	h.List(c)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	var payload struct {
		Code int `json:"code"`
		Data struct {
			Total  int `json:"total"`
			Counts struct {
				All   int `json:"all"`
				Added int `json:"added"`
			} `json:"counts"`
			Items []struct {
				ModelName  string `json:"model_name"`
				ChangeType string `json:"change_type"`
			} `json:"items"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &payload))
	require.Equal(t, 0, payload.Code)
	require.Equal(t, 1, payload.Data.Total)
	require.Equal(t, 1, payload.Data.Counts.Added)
	require.Len(t, payload.Data.Items, 1)
	require.Equal(t, "gpt-5", payload.Data.Items[0].ModelName)
}

func TestSiteChangeHandler_RefreshQueryRestrictedToAdmin(t *testing.T) {
	gin.SetMode(gin.TestMode)
	plazaSvc := service.NewModelPlazaService(plazaVaryChannelRepo{}, plazaVaryGroupRepo{}, nil, nil, nil)
	settingSvc := service.NewSettingService(siteChangeTestSettingRepo{
		values: map[string]string{
			service.SettingKeyModelPlazaEnabled:  "true",
			service.SettingKeySiteChangesEnabled: "true",
		},
	}, &config.Config{})

	var captured service.SiteChangeListFilter
	changeSvc := service.NewSiteChangeService(plazaSvc, &siteChangeTestRepo{lastFilter: &captured})
	h := NewSiteChangeHandler(changeSvc, nil, settingSvc)

	// 1. Anonymous ?refresh=1 must NOT force refresh
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/site-changes?refresh=1", nil)
	h.List(c)
	require.Equal(t, http.StatusOK, w.Code)
	require.False(t, captured.ForceRefresh)

	// 2. Regular user ?refresh=1 must NOT force refresh
	w = httptest.NewRecorder()
	c, _ = gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/site-changes?refresh=1", nil)
	c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 2})
	c.Set(string(middleware.ContextKeyUserRole), service.RoleUser)
	h.List(c)
	require.Equal(t, http.StatusOK, w.Code)
	require.False(t, captured.ForceRefresh)

	// 3. Admin ?refresh=1 IS allowed to trigger ForceRefresh
	w = httptest.NewRecorder()
	c, _ = gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/site-changes?refresh=1", nil)
	c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 1})
	c.Set(string(middleware.ContextKeyUserRole), service.RoleAdmin)
	h.List(c)
	require.Equal(t, http.StatusOK, w.Code)
	require.True(t, captured.ForceRefresh)
}

package routes

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/handler"
	adminhandler "github.com/Wei-Shaw/sub2api/internal/handler/admin"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type brandRouteRepo struct {
	service.SettingRepository
	value string
}

func (repo *brandRouteRepo) GetValue(_ context.Context, key string) (string, error) {
	if key != service.SettingKeyModelBrands || repo.value == "" {
		return "", service.ErrSettingNotFound
	}
	return repo.value, nil
}

func (repo *brandRouteRepo) Set(_ context.Context, key, value string) error {
	if key != service.SettingKeyModelBrands {
		return service.ErrSettingNotFound
	}
	repo.value = value
	return nil
}

func TestModelBrandRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := &brandRouteRepo{}
	svc := service.NewSettingService(repo, nil)
	h := &handler.Handlers{
		Auth:    &handler.AuthHandler{},
		Setting: handler.NewSettingHandler(svc, ""),
		Admin: &handler.AdminHandlers{
			Setting: adminhandler.NewSettingHandler(svc, nil, nil, nil, nil, nil, nil),
			Account: &adminhandler.AccountHandler{},
		},
	}
	router := gin.New()
	v1 := router.Group("/api/v1")
	pass := func(c *gin.Context) { c.Next() }
	requireAdmin := func(c *gin.Context) {
		if c.GetHeader("Test-Admin") != "yes" {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		c.Next()
	}
	RegisterAuthRoutes(v1, h, middleware.JWTAuthMiddleware(requireAdmin), pass, nil, nil, nil)
	RegisterAdminRoutes(v1, h, requireAdmin, pass, pass, nil, nil)
	const publicPath = "/api/v1/settings/model-brands"
	const adminPath = "/api/v1/admin/settings/model-brands"
	send := func(method, path, body, etag string, admin bool) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if admin {
			req.Header.Set("Test-Admin", "yes")
		}
		req.Header.Set("If-None-Match", etag)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}
	require.Equal(t, 401, send("GET", adminPath, "", "", false).Code)
	require.Equal(t, 401, send("PUT", adminPath, `{"items":[]}`, "", false).Code)
	require.Equal(t, 404, send("PUT", publicPath, `{"items":[]}`, "", false).Code)
	first := send("GET", publicPath, "", "", false)
	require.Equal(t, 200, first.Code)
	require.JSONEq(t, `{"code":0,"message":"success","data":{"items":[]}}`, first.Body.String())
	require.Equal(t, "public, no-cache", first.Header().Get("Cache-Control"))
	firstTag := first.Header().Get("ETag")
	require.NotEmpty(t, firstTag)
	const valid = `{"items":[{"id":"gemini","kind":"product","name":" Gemini ","vendor":"Google","aliases":[" My-Model "]}]}`
	put := send("PUT", adminPath, valid, "", true)
	require.Equal(t, 200, put.Code)
	require.Equal(t, "no-store", put.Header().Get("Cache-Control"))
	require.JSONEq(t, `{"items":[{"id":"gemini","kind":"product","name":"Gemini","vendor":"Google","light_png":"","dark_png":"","aliases":["my-model"],"prefixes":[]}]}`, repo.value)
	admin := send("GET", adminPath, "", "", true)
	require.Equal(t, 200, admin.Code)
	require.Equal(t, "no-store", admin.Header().Get("Cache-Control"))
	require.JSONEq(t, put.Body.String(), admin.Body.String())
	second := send("GET", publicPath, "", firstTag, false)
	require.Equal(t, 200, second.Code)
	require.JSONEq(t, put.Body.String(), second.Body.String())
	secondTag := second.Header().Get("ETag")
	require.NotEqual(t, firstTag, secondTag)
	for _, tag := range []string{secondTag, `"older", W/` + secondTag, "*"} {
		cached := send("GET", publicPath, "", tag, false)
		require.Equal(t, 304, cached.Code)
		require.Empty(t, cached.Body.String())
	}
	saved := repo.value
	for _, body := range []string{
		"", "null", "{}", "[]", `{"items":null}`, `{"items":{}}`, `{"items":[],"items":[]}`,
		`{"items":[]}{}`, `{"items":[],"extra":true}`, `{"items":[{"id":"unknown"}]}`,
		`{"items":[{"id":"google","kind":"vendor","name":"Google","secret":"oops"}]}`,
	} {
		require.Equal(t, 400, send("PUT", adminPath, body, "", true).Code, body)
		require.Equal(t, saved, repo.value)
	}
	require.Equal(t, 413, send("PUT", adminPath, strings.Repeat(" ", service.MaxModelBrandBytes+1), "", true).Code)
	require.Equal(t, saved, repo.value)
	require.Equal(t, 200, send("PUT", adminPath, `{"items":[]}`, "", true).Code)
	reset := send("GET", publicPath, "", secondTag, false)
	require.Equal(t, 200, reset.Code)
	require.JSONEq(t, first.Body.String(), reset.Body.String())
	require.Equal(t, firstTag, reset.Header().Get("ETag"))
}

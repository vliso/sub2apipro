package routes

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/handler/admin"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestGatewayRealtimeRouteCoverage(t *testing.T) {
	// 在鉴权阶段终止请求，验证所有网关入口均计数一次，后续注册的管理端查询不计入。
	gin.SetMode(gin.TestMode)
	router := gin.New()
	dashboard := admin.NewDashboardHandler(nil, nil)
	handlers := &handler.Handlers{
		Admin:         &handler.AdminHandlers{Dashboard: dashboard},
		Gateway:       &handler.GatewayHandler{},
		OpenAIGateway: &handler.OpenAIGatewayHandler{},
	}
	RegisterGatewayRoutes(router, handlers, func(c *gin.Context) {
		c.AbortWithStatus(http.StatusUnauthorized)
	}, nil, nil, nil, nil, nil, &config.Config{})
	router.GET("/api/v1/admin/dashboard/realtime", dashboard.GetRealtimeMetrics)

	paths := []string{"/v1/models", "/v1beta/models", "/models", "/backend-api/codex/models",
		"/antigravity/models", "/antigravity/v1/models", "/antigravity/v1beta/models"}
	for _, path := range paths {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		require.Equal(t, http.StatusUnauthorized, rec.Code, path)
	}
	for range 2 {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/admin/dashboard/realtime", nil))
		require.Equal(t, http.StatusOK, rec.Code)
		var response struct {
			Data map[string]float64 `json:"data"`
		}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &response))
		require.Len(t, response.Data, 4)
		require.Contains(t, response.Data, "active_requests")
		require.Zero(t, response.Data["active_requests"])
		require.Equal(t, float64(len(paths)), response.Data["requests_per_minute"])
		require.Equal(t, 100.0, response.Data["error_rate"])
		require.Contains(t, response.Data, "average_response_time")
	}
}

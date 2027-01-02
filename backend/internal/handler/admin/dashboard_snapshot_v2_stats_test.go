package admin

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/usagestats"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type dashboardSnapshotStatsRepo struct {
	service.UsageLogRepository
	global     *usagestats.DashboardStats
	ranged     *usagestats.DashboardStats
	rangeStart time.Time
	rangeEnd   time.Time
}

func (r *dashboardSnapshotStatsRepo) GetDashboardStats(context.Context) (*usagestats.DashboardStats, error) {
	return r.global, nil
}

func (r *dashboardSnapshotStatsRepo) GetDashboardStatsWithRange(_ context.Context, start, end time.Time) (*usagestats.DashboardStats, error) {
	r.rangeStart = start
	r.rangeEnd = end
	return r.ranged, nil
}

func TestDashboardSnapshotV2_UsesSelectedRangeForStats(t *testing.T) {
	t.Cleanup(resetDashboardReadCachesForTest)
	resetDashboardReadCachesForTest()

	gin.SetMode(gin.TestMode)
	repo := &dashboardSnapshotStatsRepo{
		global: &usagestats.DashboardStats{TotalRequests: 100},
		ranged: &usagestats.DashboardStats{TotalRequests: 7, TotalTokens: 70},
	}
	cfg := &config.Config{
		Dashboard:    config.DashboardCacheConfig{Enabled: false},
		DashboardAgg: config.DashboardAggregationConfig{Enabled: true},
	}
	handler := NewDashboardHandler(service.NewDashboardService(repo, nil, nil, cfg), nil)
	router := gin.New()
	router.GET("/admin/dashboard/snapshot-v2", handler.GetSnapshotV2)

	req := httptest.NewRequest(http.MethodGet, "/admin/dashboard/snapshot-v2?start_time=2026-03-01T00:00:00Z&end_time=2026-03-08T00:00:00Z&include_trend=false&include_model_stats=false", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC), repo.rangeStart)
	require.Equal(t, time.Date(2026, 3, 8, 0, 0, 0, 0, time.UTC), repo.rangeEnd)
	require.Contains(t, rec.Body.String(), `"range_requests":7`)
	require.Contains(t, rec.Body.String(), `"range_tokens":70`)
}

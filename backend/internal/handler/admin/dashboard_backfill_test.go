//go:build unit

package admin

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type blockingDashboardBackfillRepo struct {
	service.DashboardAggregationRepository
	release chan struct{}
}

func (r *blockingDashboardBackfillRepo) EnsureUsageLogsPartitions(context.Context, time.Time) error {
	return nil
}

func (r *blockingDashboardBackfillRepo) AggregateRange(ctx context.Context, _, _ time.Time) error {
	select {
	case <-r.release:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func TestDashboardAggregationBackfillHTTP(t *testing.T) {
	repo := &blockingDashboardBackfillRepo{release: make(chan struct{})}
	defer close(repo.release)
	cfg := &config.Config{DashboardAgg: config.DashboardAggregationConfig{BackfillEnabled: true, BackfillMaxDays: 1}}
	handler := NewDashboardHandler(nil, service.NewDashboardAggregationService(repo, nil, cfg))
	request := func(end string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		body := `{"start":"2026-06-01T00:00:00Z","end":"` + end + `"}`
		c.Request = httptest.NewRequest(http.MethodPost, "/api/v1/admin/dashboard/aggregation/backfill", strings.NewReader(body))
		handler.BackfillAggregation(c)
		return w
	}
	require.Equal(t, http.StatusBadRequest, request("2026-06-01T00:00:00Z").Code)
	require.Equal(t, http.StatusBadRequest, request("2026-06-02T00:00:01Z").Code)
	accepted := request("2026-06-02T00:00:00Z")
	require.Equal(t, http.StatusOK, accepted.Code)
	require.Contains(t, accepted.Body.String(), "accepted")
	busy := request("2026-06-02T00:00:00Z")
	require.Equal(t, http.StatusConflict, busy.Code)
	require.NotContains(t, busy.Body.String(), "accepted")
}

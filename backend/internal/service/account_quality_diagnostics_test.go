package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/usagestats"
	"github.com/stretchr/testify/require"
)

type stubAccountQualityUsageRepo struct {
	UsageLogRepository
	statsResp   *usagestats.AccountUsageStatsResponse
	qualityResp *usagestats.AccountQualityDiagnostics
	qualityErr  error
	calledStart time.Time
	calledEnd   time.Time
}

func (s *stubAccountQualityUsageRepo) GetAccountUsageStats(context.Context, int64, time.Time, time.Time) (*usagestats.AccountUsageStatsResponse, error) {
	return s.statsResp, nil
}

func (s *stubAccountQualityUsageRepo) GetAccountQualityDiagnostics(_ context.Context, _ int64, start, end time.Time) (*usagestats.AccountQualityDiagnostics, error) {
	s.calledStart = start
	s.calledEnd = end
	if s.qualityErr != nil {
		return nil, s.qualityErr
	}
	return s.qualityResp, nil
}

func TestAccountUsageService_GetAccountUsageStats_AttachesQualityDiagnostics(t *testing.T) {
	rate := 98.5
	ttft := 420.0
	repo := &stubAccountQualityUsageRepo{
		statsResp: &usagestats.AccountUsageStatsResponse{
			Summary: usagestats.AccountUsageSummary{Days: 30, TotalRequests: 100},
		},
		qualityResp: &usagestats.AccountQualityDiagnostics{
			WindowDays:      7,
			SuccessRequests: 197,
			ErrorRequests:   3,
			RateLimitCount:  1,
			SuccessRatePct:  &rate,
			AvgTTFTMs:       &ttft,
			CacheReadBasis:  "billing_cache_read_ratio",
		},
	}

	svc := &AccountUsageService{usageLogRepo: repo}
	end := time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC)
	start := end.AddDate(0, 0, -30)

	resp, err := svc.GetAccountUsageStats(context.Background(), 42, start, end)
	require.NoError(t, err)
	require.NotNil(t, resp.Quality)
	require.Equal(t, int64(197), resp.Quality.SuccessRequests)
	require.Equal(t, int64(1), resp.Quality.RateLimitCount)
	require.Equal(t, end.AddDate(0, 0, -7), repo.calledStart)

	// Best-effort degradation when quality query fails
	repo.statsResp = &usagestats.AccountUsageStatsResponse{
		Summary: usagestats.AccountUsageSummary{Days: 30, TotalRequests: 100},
	}
	repo.qualityErr = errors.New("db hiccup")
	resp2, err2 := svc.GetAccountUsageStats(context.Background(), 42, start, end)
	require.NoError(t, err2)
	require.Nil(t, resp2.Quality)
}

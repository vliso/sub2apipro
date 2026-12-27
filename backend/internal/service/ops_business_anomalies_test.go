package service

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestBuildBusinessAnomaliesResponse_AllSignalsAndThresholds(t *testing.T) {
	now := time.Date(2026, 12, 27, 14, 0, 0, 0, time.UTC)
	oldAudit := now.Add(-10 * 24 * time.Hour)

	stats := &OpsBusinessAnomalyStats{
		UnpricedUsageCount:              3,
		UnpricedSampleModel:             "gemini-4-neon-new",
		CostInvertedUsageCount:          2,
		CostInvertedLossUSD:             1.25,
		CostInvertedSampleModel:         "gpt-5.4",
		DuplicateBillingCount:           1,
		DuplicateBillingSampleRequestID: "req_dup_001",
		CacheHitCurrent24h:              0.20,
		CacheHitCurrentSamples:          120,
		CacheHitBaseline7d:              0.55,
		CacheHitBaselineSamples:         500,
		PendingFulfillmentCount:         4,
		PendingFulfillmentAmountUSD:     88.5,
	}
	syncHealth := &PricingSyncHealth{
		LastWeeklyAuditAt:  &oldAudit,
		WeeklyAuditOverdue: true,
	}

	resp := buildBusinessAnomaliesResponse(now, stats, syncHealth)
	require.Equal(t, 3, resp.P0Count)
	require.Equal(t, 3, resp.P1Count)
	require.Len(t, resp.Items, 6)

	byCode := make(map[string]OpsBusinessAnomaly, len(resp.Items))
	for _, it := range resp.Items {
		byCode[it.Code] = it
	}

	require.True(t, byCode["unpriced_usage"].Active)
	require.Equal(t, "/admin/usage", byCode["unpriced_usage"].DrilldownRoute)
	require.Equal(t, "gemini-4-neon-new", byCode["unpriced_usage"].DrilldownQuery["model"])

	require.True(t, byCode["cost_inverted_usage"].Active)
	require.NotNil(t, byCode["cost_inverted_usage"].AmountUSD)
	require.InDelta(t, 1.25, *byCode["cost_inverted_usage"].AmountUSD, 1e-6)

	require.True(t, byCode["duplicate_billing"].Active)
	require.True(t, byCode["pricing_audit_overdue"].Active)
	require.Equal(t, "/admin/channels/pricing", byCode["pricing_audit_overdue"].DrilldownRoute)

	require.True(t, byCode["cache_hit_drop"].Active)
	require.Equal(t, "billing_cache_read_ratio", byCode["cache_hit_drop"].BasisNote)

	require.True(t, byCode["pending_fulfillment_backlog"].Active)
	require.Equal(t, "/admin/orders", byCode["pending_fulfillment_backlog"].DrilldownRoute)
}

func TestBuildBusinessAnomaliesResponse_CacheHitIgnoresSmallSamples(t *testing.T) {
	now := time.Date(2026, 12, 27, 14, 0, 0, 0, time.UTC)
	recentAudit := now.Add(-24 * time.Hour)

	stats := &OpsBusinessAnomalyStats{
		CacheHitCurrent24h:      0.05,
		CacheHitCurrentSamples:  12, // below 50 sample threshold
		CacheHitBaseline7d:      0.80,
		CacheHitBaselineSamples: 200,
	}
	syncHealth := &PricingSyncHealth{
		LastWeeklyAuditAt:  &recentAudit,
		WeeklyAuditOverdue: false,
	}

	resp := buildBusinessAnomaliesResponse(now, stats, syncHealth)
	require.Equal(t, 0, resp.P0Count)
	require.Equal(t, 0, resp.P1Count)
	for _, it := range resp.Items {
		require.False(t, it.Active, "expected %s inactive", it.Code)
	}
}

type blockingBusinessAnomalyRepo struct {
	OpsRepository
	started  chan struct{}
	release  chan struct{}
	calls    atomic.Int32
	queryErr atomic.Pointer[error]
}

func (r *blockingBusinessAnomalyRepo) GetBusinessAnomalyStats(ctx context.Context, _ time.Time) (*OpsBusinessAnomalyStats, error) {
	if r.calls.Add(1) == 1 {
		close(r.started)
	}
	select {
	case <-ctx.Done():
		err := ctx.Err()
		r.queryErr.Store(&err)
		return nil, err
	case <-r.release:
	}
	if err := ctx.Err(); err != nil {
		r.queryErr.Store(&err)
		return nil, err
	}
	return &OpsBusinessAnomalyStats{
		UnpricedUsageCount:  2,
		UnpricedSampleModel: "gemini-4-neon-new",
	}, nil
}

func TestGetBusinessAnomalies_FirstCallerCancelShouldNotFailPeer(t *testing.T) {
	repo := &blockingBusinessAnomalyRepo{
		started: make(chan struct{}),
		release: make(chan struct{}),
	}
	svc := &OpsService{opsRepo: repo}

	ctx1, cancel1 := context.WithCancel(context.Background())
	defer cancel1()

	var (
		wg    sync.WaitGroup
		resp1 *OpsBusinessAnomaliesResponse
		err1  error
		resp2 *OpsBusinessAnomaliesResponse
		err2  error
	)

	wg.Add(1)
	go func() {
		defer wg.Done()
		resp1, err1 = svc.GetBusinessAnomalies(ctx1)
	}()

	<-repo.started

	wg.Add(1)
	go func() {
		defer wg.Done()
		resp2, err2 = svc.GetBusinessAnomalies(context.Background())
	}()

	// Give peer goroutine a brief moment to join the in-flight singleflight group before canceling caller 1.
	time.Sleep(25 * time.Millisecond)
	cancel1()

	// Release the shared DB query after caller 1 has canceled.
	close(repo.release)
	wg.Wait()

	require.ErrorIs(t, err1, context.Canceled)
	require.Nil(t, resp1)
	require.NoError(t, err2)
	require.NotNil(t, resp2)
	require.Equal(t, 1, resp2.P0Count)
	require.Equal(t, int32(1), repo.calls.Load())
	require.Nil(t, repo.queryErr.Load(), "shared singleflight query context must not inherit caller 1 cancel")
}

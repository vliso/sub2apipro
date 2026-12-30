package service

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestFinalizeBusinessOverview_ComputesMarginAndSeparatesCashflow(t *testing.T) {
	now := time.Date(2026, 12, 27, 15, 0, 0, 0, time.UTC)

	res := finalizeBusinessOverview(&DashboardBusinessOverview{
		TodayRechargeUSD:             500.0,
		TodayRechargeOrders:          10,
		TodayActualConsumptionUSD:    200.0,
		TodayAccountStatsCostUSD:     120.0,
		TodayFreeUsageSubsidyUSD:     8.5,
		TodayRechargeBonusUSD:        15.0,
		TodayZeroBilledAnomalyCount:  2,
		TodayCostInvertedLossUSD:     1.2,
		PendingFulfillmentAmountUSD:  30.0,
		PendingFulfillmentOrderCount: 1,
		TodayNewPayingUsers:          4,
	}, now)

	// 现金充值与消费收入严格分离
	require.InDelta(t, 500.0, res.TodayRechargeUSD, 1e-9)
	require.InDelta(t, 200.0, res.TodayActualConsumptionUSD, 1e-9)
	// 毛利与毛利率基于消费 - 账号统计成本
	require.InDelta(t, 80.0, res.EstimatedGrossProfitUSD, 1e-9)
	require.NotNil(t, res.EstimatedGrossMarginPct)
	require.InDelta(t, 40.0, *res.EstimatedGrossMarginPct, 1e-9)
	// 免费补贴 = 免费用量补贴 + 充值赠送
	require.InDelta(t, 23.5, res.TodayFreeSubsidyCostUSD, 1e-9)
	require.Equal(t, "account_stats_cost_estimate", res.CostBasisNote)
}

func TestFinalizeBusinessOverview_ZeroConsumptionHasNilMargin(t *testing.T) {
	now := time.Date(2026, 12, 27, 15, 0, 0, 0, time.UTC)
	res := finalizeBusinessOverview(&DashboardBusinessOverview{
		TodayRechargeUSD:          100.0,
		TodayActualConsumptionUSD: 0,
		TodayAccountStatsCostUSD:  5.0,
	}, now)

	require.Nil(t, res.EstimatedGrossMarginPct)
	require.InDelta(t, -5.0, res.EstimatedGrossProfitUSD, 1e-9)
}

type delayedOverviewRepo struct {
	UsageLogRepository
	calls            atomic.Int32
	started, release chan struct{}
}

func (r *delayedOverviewRepo) GetBusinessOverview(ctx context.Context, start, end time.Time) (*DashboardBusinessOverview, error) {
	n := r.calls.Add(1)
	if n == 1 {
		close(r.started)
		select {
		case <-r.release:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	return &DashboardBusinessOverview{TodayRechargeOrders: int64(n)}, nil
}

func TestBusinessOverviewOlderResponseCannotReplaceNewerSnapshot(t *testing.T) {
	repo := &delayedOverviewRepo{started: make(chan struct{}), release: make(chan struct{})}
	svc := NewDashboardService(repo, nil, nil, nil)
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
	defer cancel()
	firstDone := make(chan error, 1)
	go func() { _, err := svc.GetBusinessOverview(ctx); firstDone <- err }()
	select {
	case <-repo.started:
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	latest, err := svc.GetBusinessOverview(ctx)
	require.NoError(t, err)
	close(repo.release)
	require.NoError(t, <-firstDone)
	cached, err := svc.GetBusinessOverview(ctx)
	require.NoError(t, err)
	require.EqualValues(t, 2, latest.TodayRechargeOrders)
	require.Equal(t, latest, cached)
	require.EqualValues(t, 2, repo.calls.Load())
}

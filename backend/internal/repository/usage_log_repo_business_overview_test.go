//go:build unit

package repository

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

func TestUsageLogRepositoryGetBusinessOverview_MergedCTEAndNo30DayCutoff(t *testing.T) {
	db, mock := newSQLMock(t)
	repo := newUsageLogRepositoryWithSQL(nil, db)

	todayStart := time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC)
	now := time.Date(2026, 12, 27, 15, 30, 0, 0, time.UTC)

	// 1. Usage query
	mock.ExpectQuery(`(?s)FROM usage_logs u.*WHERE u\.created_at >= \$1 AND u\.created_at <= \$2`).
		WithArgs(todayStart, now).
		WillReturnRows(sqlmock.NewRows([]string{
			"today_actual_consumption",
			"today_account_stats_cost",
			"today_free_usage_subsidy",
			"today_zero_billed_anomaly_cnt",
			"today_cost_inverted_loss",
		}).AddRow(12.5, 8.2, 0.5, int64(1), 0.15))

	// 2. Merged completed recharge + new paying users CTE query (single scan, exact completion time, no $3 cutoff)
	mock.ExpectQuery(`(?s)WITH today_completed AS.*FROM payment_orders\s+WHERE status = 'COMPLETED'.*\(completed_at >= \$1 AND completed_at <= \$2\).*today_payers AS.*WHERE NOT EXISTS.*prev\.completed_at < \$1`).
		WithArgs(todayStart, now).
		WillReturnRows(sqlmock.NewRows([]string{
			"today_recharge_usd",
			"today_recharge_orders",
			"today_recharge_bonus",
			"today_new_paying_users",
		}).AddRow(100.0, int64(3), 10.0, int64(2)))

	// 3. Pending fulfillment query
	mock.ExpectQuery(`(?s)FROM payment_orders\s+WHERE status IN \('PAID', 'RECHARGING'\)`).
		WillReturnRows(sqlmock.NewRows([]string{
			"pending_fulfillment_amount",
			"pending_fulfillment_orders",
		}).AddRow(25.0, int64(2)))

	got, err := repo.GetBusinessOverview(context.Background(), todayStart, now)
	require.NoError(t, err)
	require.InDelta(t, 12.5, got.TodayActualConsumptionUSD, 1e-9)
	require.InDelta(t, 8.2, got.TodayAccountStatsCostUSD, 1e-9)
	require.InDelta(t, 0.5, got.TodayFreeUsageSubsidyUSD, 1e-9)
	require.Equal(t, int64(1), got.TodayZeroBilledAnomalyCount)
	require.InDelta(t, 0.15, got.TodayCostInvertedLossUSD, 1e-9)
	require.InDelta(t, 100.0, got.TodayRechargeUSD, 1e-9)
	require.Equal(t, int64(3), got.TodayRechargeOrders)
	require.InDelta(t, 10.0, got.TodayRechargeBonusUSD, 1e-9)
	require.Equal(t, int64(2), got.TodayNewPayingUsers)
	require.InDelta(t, 25.0, got.PendingFulfillmentAmountUSD, 1e-9)
	require.Equal(t, int64(2), got.PendingFulfillmentOrderCount)
	require.NoError(t, mock.ExpectationsWereMet())
}

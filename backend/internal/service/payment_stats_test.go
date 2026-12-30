//go:build unit

package service

import (
	"testing"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/stretchr/testify/require"
)

func TestComputeBasicStatsGroupsAmountsByCurrency(t *testing.T) {
	t.Parallel()

	todayStart := time.Date(2026, time.July, 25, 0, 0, 0, 0, time.UTC)
	yesterday := todayStart.Add(-time.Hour)
	today := todayStart.Add(time.Hour)
	orders := []*dbent.PaymentOrder{
		paymentStatsTestOrder(1, "alice@example.com", "CNY", 10, &today),
		paymentStatsTestOrder(2, "bob@example.com", "USD", 10, &today),
		paymentStatsTestOrder(1, "alice@example.com", "CNY", 5, &yesterday),
	}

	stats := &DashboardStats{}
	computeBasicStats(stats, orders, todayStart)

	require.Equal(t, CurrencyAmounts{"CNY": 15, "USD": 10}, stats.TotalAmount)
	require.Equal(t, CurrencyAmounts{"CNY": 10, "USD": 10}, stats.TodayAmount)
	require.Equal(t, CurrencyAmounts{"CNY": 7.5, "USD": 10}, stats.AvgAmount)
	require.Equal(t, 3, stats.TotalCount)
	require.Equal(t, 2, stats.TodayCount)
}

func TestPaymentDashboardBreakdownsGroupAmountsAndRankingsByCurrency(t *testing.T) {
	t.Parallel()

	firstDay := time.Date(2026, time.July, 24, 12, 0, 0, 0, time.UTC)
	secondDay := firstDay.AddDate(0, 0, 1)
	orders := []*dbent.PaymentOrder{
		paymentStatsTestOrder(1, "alice@example.com", "CNY", 5.555, &firstDay),
		paymentStatsTestOrder(2, "bob@example.com", "CNY", 10, &firstDay),
		paymentStatsTestOrder(1, "alice@example.com", "USD", 20, &secondDay),
		paymentStatsTestOrder(2, "bob@example.com", "USD", 10, &secondDay),
	}
	orders[0].PaymentType = "stripe"
	orders[1].PaymentType = "stripe"
	orders[2].PaymentType = "stripe"
	orders[3].PaymentType = "alipay"

	daily := buildDailySeries(orders, firstDay, 2)
	require.Equal(t, []DailyStats{
		{Date: "2026-07-24", Amount: CurrencyAmounts{"CNY": 15.56}, Count: 2},
		{Date: "2026-07-25", Amount: CurrencyAmounts{"USD": 30}, Count: 2},
	}, daily)

	methods := buildMethodDistribution(orders)
	require.Equal(t, []PaymentMethodStat{
		{Type: "alipay", Amount: CurrencyAmounts{"USD": 10}, Count: 1},
		{Type: "stripe", Amount: CurrencyAmounts{"CNY": 15.56, "USD": 20}, Count: 3},
	}, methods)

	users := buildTopUsers(orders)
	require.Equal(t, TopUsersByCurrency{
		"CNY": {
			{UserID: 2, Email: "bob@example.com", Amount: 10},
			{UserID: 1, Email: "alice@example.com", Amount: 5.56},
		},
		"USD": {
			{UserID: 1, Email: "alice@example.com", Amount: 20},
			{UserID: 2, Email: "bob@example.com", Amount: 10},
		},
	}, users)
}

func TestPaymentDashboardCurrencyPrecision(t *testing.T) {
	t.Parallel()

	start := time.Date(2026, time.December, 30, 0, 0, 0, 0, time.UTC)
	orders := []*dbent.PaymentOrder{
		paymentStatsTestOrder(1, "a@example.com", "KWD", 10.125, &start),
		paymentStatsTestOrder(1, "a@example.com", "JPY", 10, &start),
		paymentStatsTestOrder(1, "a@example.com", "JPY", 11, &start),
		paymentStatsTestOrder(1, "a@example.com", "CNY", 1.01, &start),
		paymentStatsTestOrder(1, "a@example.com", "CNY", 1.00, &start),
	}
	var stats DashboardStats
	computeBasicStats(&stats, orders, start)
	want := CurrencyAmounts{"KWD": 10.125, "JPY": 21, "CNY": 2.01}
	require.Equal(t, want, stats.TotalAmount)
	require.Equal(t, want, stats.TodayAmount)
	require.Equal(t, CurrencyAmounts{"KWD": 10.125, "JPY": 11, "CNY": 1.01}, stats.AvgAmount)
	require.Equal(t, want, buildDailySeries(orders, start, 1)[0].Amount)
	require.Equal(t, want, buildMethodDistribution(orders)[0].Amount)
	for currency, users := range buildTopUsers(orders) {
		require.Equal(t, want[currency], users[0].Amount)
	}
}

func TestPaymentDashboardCalendarDays(t *testing.T) {
	t.Parallel()

	loc, err := time.LoadLocation("America/New_York")
	require.NoError(t, err)
	now := time.Date(2026, time.March, 9, 15, 0, 0, 0, loc)
	since, today := paymentDashboardDates(now, 1)
	require.Equal(t, today, since)
	require.Equal(t, time.Date(2026, time.March, 9, 0, 0, 0, 0, loc), today)
	since, _ = paymentDashboardDates(now, 2)
	require.Equal(t, 23*time.Hour, today.Sub(since))
	beforeMidnight := today.Add(-time.Second).UTC()
	midnight := today.UTC()
	orders := []*dbent.PaymentOrder{
		paymentStatsTestOrder(1, "a@example.com", "KWD", 10.125, &beforeMidnight),
		paymentStatsTestOrder(1, "a@example.com", "KWD", 1.125, &midnight),
	}
	require.Equal(t, []DailyStats{
		{Date: "2026-03-08", Amount: CurrencyAmounts{"KWD": 10.125}, Count: 1},
		{Date: "2026-03-09", Amount: CurrencyAmounts{"KWD": 1.125}, Count: 1},
	}, buildDailySeries(orders, since, 2))
}

func TestPaymentDashboardOneDayIncludesOnlyToday(t *testing.T) {
	ctx := t.Context()
	client := newPaymentConfigServiceTestClient(t)
	svc := &PaymentService{entClient: client}
	_, today := paymentDashboardDates(time.Now(), 1)
	for suffix, paidAt := range map[string]time.Time{
		"yesterday": today.Add(-time.Second),
		"today":     today,
		"tomorrow":  today.AddDate(0, 0, 1),
	} {
		order := createCompletedRefundableOrderForTest(t, ctx, client, "dashboard-"+suffix)
		err := order.Update().SetPaidAt(paidAt).SetPayAmount(10.125).
			SetProviderSnapshot(map[string]any{"currency": "KWD"}).Exec(ctx)
		require.NoError(t, err)
	}
	stats, err := svc.GetDashboardStats(ctx, 1)
	require.NoError(t, err)
	require.Equal(t, 1, stats.TotalCount)
	require.Equal(t, stats.TotalCount, stats.TodayCount)
	require.Equal(t, CurrencyAmounts{"KWD": 10.125}, stats.TotalAmount)
	require.Equal(t, []DailyStats{
		{Date: today.Format(time.DateOnly), Amount: stats.TotalAmount, Count: stats.TotalCount},
	}, stats.DailySeries)
}

func paymentStatsTestOrder(userID int64, email, currency string, amount float64, paidAt *time.Time) *dbent.PaymentOrder {
	return &dbent.PaymentOrder{
		UserID:           userID,
		UserEmail:        email,
		PayAmount:        amount,
		PaidAt:           paidAt,
		ProviderSnapshot: map[string]any{"currency": currency},
	}
}

func TestTopUsersSameAmountUsesAscendingID(t *testing.T) {
	var orders []*dbent.PaymentOrder
	for i := topUsersLimit + 1; i > 0; i-- {
		orders = append(orders, &dbent.PaymentOrder{UserID: int64(i), PayAmount: 10})
	}
	rows := buildTopUsers(orders)[PaymentOrderCurrency(orders[0])]
	require.Len(t, rows, topUsersLimit)
	for i, row := range rows {
		require.Equal(t, int64(i+1), row.UserID)
	}
}

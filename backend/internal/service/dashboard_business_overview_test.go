package service

import (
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

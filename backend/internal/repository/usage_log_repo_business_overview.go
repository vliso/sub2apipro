package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

// GetBusinessOverview 聚合今日经营分析核心数据（充值现金流、已确认消费、账号统计成本、免费补贴、异常漏收与待结算订单）。
func (r *usageLogRepository) GetBusinessOverview(ctx context.Context, todayStart, now time.Time) (*service.DashboardBusinessOverview, error) {
	if r == nil || r.sql == nil {
		return nil, fmt.Errorf("nil usage log repository")
	}

	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	out := &service.DashboardBusinessOverview{}

	// 1. 今日消费收入、账号统计成本、免费活动补贴成本、漏计费异常与倒挂差额
	usageQuery := `
		SELECT
			COALESCE(SUM(u.actual_cost), 0) AS today_actual_consumption,
			COALESCE(SUM(COALESCE(u.account_stats_cost, u.total_cost) * COALESCE(u.account_rate_multiplier, 1)), 0) AS today_account_stats_cost,
			COALESCE(SUM(CASE
				WHEN u.billing_type = 0 AND u.actual_cost <= 0 AND (u.total_cost > 0 OR COALESCE(u.account_stats_cost, 0) > 0)
				THEN COALESCE(u.account_stats_cost, u.total_cost) * COALESCE(u.account_rate_multiplier, 1)
				ELSE 0 END), 0) AS today_free_usage_subsidy,
			COALESCE(SUM(CASE
				WHEN (u.input_tokens + u.output_tokens + u.cache_creation_tokens + u.cache_read_tokens) > 0
				 AND u.total_cost <= 0
				 AND u.billing_type = 0
				 AND u.rate_multiplier > 0
				 AND COALESCE(g.rate_multiplier, 1) > 0
				THEN 1 ELSE 0 END), 0) AS today_zero_billed_anomaly_cnt,
			COALESCE(SUM(CASE
				WHEN u.billing_type = 0
				 AND u.actual_cost > 0
				 AND (COALESCE(u.account_stats_cost, u.total_cost) * COALESCE(u.account_rate_multiplier, 1)) > u.actual_cost + 0.000001
				THEN (COALESCE(u.account_stats_cost, u.total_cost) * COALESCE(u.account_rate_multiplier, 1)) - u.actual_cost
				ELSE 0 END), 0) AS today_cost_inverted_loss
		FROM usage_logs u
		LEFT JOIN groups g ON g.id = u.group_id
		WHERE u.created_at >= $1 AND u.created_at <= $2
	`
	if err := scanSingleRow(
		qCtx,
		r.sql,
		usageQuery,
		[]any{todayStart, now},
		&out.TodayActualConsumptionUSD,
		&out.TodayAccountStatsCostUSD,
		&out.TodayFreeUsageSubsidyUSD,
		&out.TodayZeroBilledAnomalyCount,
		&out.TodayCostInvertedLossUSD,
	); err != nil {
		return nil, fmt.Errorf("query today usage business overview: %w", err)
	}

	// 2. 今日充值资金流入、充值赠送额度、待结算金额（PAID/RECHARGING）与今日首次付费新增用户
	paymentQuery := `
		SELECT
			COALESCE(SUM(CASE WHEN status = 'COMPLETED' AND COALESCE(completed_at, paid_at, created_at) >= $1 AND COALESCE(completed_at, paid_at, created_at) <= $2 THEN GREATEST(amount - bonus_amount, 0) ELSE 0 END), 0) AS today_recharge_usd,
			COALESCE(SUM(CASE WHEN status = 'COMPLETED' AND COALESCE(completed_at, paid_at, created_at) >= $1 AND COALESCE(completed_at, paid_at, created_at) <= $2 THEN 1 ELSE 0 END), 0) AS today_recharge_orders,
			COALESCE(SUM(CASE WHEN status = 'COMPLETED' AND COALESCE(completed_at, paid_at, created_at) >= $1 AND COALESCE(completed_at, paid_at, created_at) <= $2 THEN bonus_amount ELSE 0 END), 0) AS today_recharge_bonus,
			COALESCE(SUM(CASE WHEN status IN ('PAID', 'RECHARGING') THEN amount ELSE 0 END), 0) AS pending_fulfillment_amount,
			COALESCE(SUM(CASE WHEN status IN ('PAID', 'RECHARGING') THEN 1 ELSE 0 END), 0) AS pending_fulfillment_orders
		FROM payment_orders
		WHERE status IN ('COMPLETED', 'PAID', 'RECHARGING')
	`
	if err := scanSingleRow(
		qCtx,
		r.sql,
		paymentQuery,
		[]any{todayStart, now},
		&out.TodayRechargeUSD,
		&out.TodayRechargeOrders,
		&out.TodayRechargeBonusUSD,
		&out.PendingFulfillmentAmountUSD,
		&out.PendingFulfillmentOrderCount,
	); err != nil && err != sql.ErrNoRows {
		return nil, fmt.Errorf("query payment business overview: %w", err)
	}

	// 3. 今日新增付费用户（历史上首笔 COMPLETED 订单落在今日的用户数）
	newPayingQuery := `
		SELECT COUNT(*)
		FROM (
			SELECT user_id, MIN(COALESCE(completed_at, paid_at, created_at)) AS first_paid_at
			FROM payment_orders
			WHERE status = 'COMPLETED'
			GROUP BY user_id
			HAVING MIN(COALESCE(completed_at, paid_at, created_at)) >= $1
			   AND MIN(COALESCE(completed_at, paid_at, created_at)) <= $2
		) first_payers
	`
	if err := scanSingleRow(
		qCtx,
		r.sql,
		newPayingQuery,
		[]any{todayStart, now},
		&out.TodayNewPayingUsers,
	); err != nil && err != sql.ErrNoRows {
		return nil, fmt.Errorf("query today new paying users: %w", err)
	}

	return out, nil
}

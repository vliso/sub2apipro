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

	// 2. 今日充值资金流入、充值赠送额度与今日新增付费用户（单次 CTE 扫描今日完成订单，避免重复过滤与口径漂移）
	completedAndNewPayingQuery := `
		WITH today_completed AS (
			SELECT user_id, amount, bonus_amount
			FROM payment_orders
			WHERE status = 'COMPLETED'
			  AND (
				(completed_at >= $1 AND completed_at <= $2)
				OR (completed_at IS NULL AND paid_at >= $1 AND paid_at <= $2)
				OR (completed_at IS NULL AND paid_at IS NULL AND created_at >= $1 AND created_at <= $2)
			  )
		),
		today_payers AS (
			SELECT DISTINCT user_id FROM today_completed
		)
		SELECT
			COALESCE((SELECT SUM(GREATEST(amount - bonus_amount, 0)) FROM today_completed), 0) AS today_recharge_usd,
			(SELECT COUNT(*) FROM today_completed) AS today_recharge_orders,
			COALESCE((SELECT SUM(bonus_amount) FROM today_completed), 0) AS today_recharge_bonus,
			(
				SELECT COUNT(*)
				FROM today_payers tp
				WHERE NOT EXISTS (
					SELECT 1
					FROM payment_orders prev
					WHERE prev.user_id = tp.user_id
					  AND prev.status = 'COMPLETED'
					  AND (
						prev.completed_at < $1
						OR (prev.completed_at IS NULL AND prev.paid_at < $1)
						OR (prev.completed_at IS NULL AND prev.paid_at IS NULL AND prev.created_at < $1)
					  )
				)
			) AS today_new_paying_users
	`
	if err := scanSingleRow(
		qCtx,
		r.sql,
		completedAndNewPayingQuery,
		[]any{todayStart, now},
		&out.TodayRechargeUSD,
		&out.TodayRechargeOrders,
		&out.TodayRechargeBonusUSD,
		&out.TodayNewPayingUsers,
	); err != nil && err != sql.ErrNoRows {
		return nil, fmt.Errorf("query today completed payment overview: %w", err)
	}

	// 3. 当前待结算订单（PAID / RECHARGING 小集合）
	pendingQuery := `
		SELECT
			COALESCE(SUM(amount), 0) AS pending_fulfillment_amount,
			COUNT(*) AS pending_fulfillment_orders
		FROM payment_orders
		WHERE status IN ('PAID', 'RECHARGING')
	`
	if err := scanSingleRow(
		qCtx,
		r.sql,
		pendingQuery,
		nil,
		&out.PendingFulfillmentAmountUSD,
		&out.PendingFulfillmentOrderCount,
	); err != nil && err != sql.ErrNoRows {
		return nil, fmt.Errorf("query pending payment overview: %w", err)
	}

	return out, nil
}

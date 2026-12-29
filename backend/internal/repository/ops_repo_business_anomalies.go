package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

// GetBusinessAnomalyStats 在限定时间窗口内聚合 P0/P1 商业与计费异常指标。
func (r *opsRepository) GetBusinessAnomalyStats(ctx context.Context, now time.Time) (*service.OpsBusinessAnomalyStats, error) {
	if r == nil || r.db == nil {
		return nil, fmt.Errorf("nil ops repository")
	}

	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	since24h := now.Add(-24 * time.Hour)
	baselineStart := now.Add(-8 * 24 * time.Hour)
	stuckBefore := now.Add(-5 * time.Minute)

	stats := &service.OpsBusinessAnomalyStats{}

	// 1 & 2. 未定价付费流量 + 收费低于账号统计成本（合并单次 24h usage_logs 扫描）
	usageAnomalyQuery := `
		SELECT
			COALESCE(SUM(CASE
				WHEN (u.input_tokens + u.output_tokens + u.cache_creation_tokens + u.cache_read_tokens) > 0
				 AND u.total_cost <= 0
				 AND u.billing_type = 0
				 AND u.rate_multiplier > 0
				 AND COALESCE(g.rate_multiplier, 1) > 0
				THEN 1 ELSE 0 END), 0) AS unpriced_cnt,
			COALESCE(MAX(CASE
				WHEN (u.input_tokens + u.output_tokens + u.cache_creation_tokens + u.cache_read_tokens) > 0
				 AND u.total_cost <= 0
				 AND u.billing_type = 0
				 AND u.rate_multiplier > 0
				 AND COALESCE(g.rate_multiplier, 1) > 0
				THEN COALESCE(NULLIF(u.requested_model, ''), u.model) ELSE NULL END), '') AS unpriced_model,
			COALESCE(SUM(CASE
				WHEN u.billing_type = 0
				 AND u.actual_cost > 0
				 AND (COALESCE(u.account_stats_cost, u.total_cost) * COALESCE(u.account_rate_multiplier, 1)) > u.actual_cost + 0.000001
				THEN 1 ELSE 0 END), 0) AS inverted_cnt,
			COALESCE(SUM(CASE
				WHEN u.billing_type = 0
				 AND u.actual_cost > 0
				 AND (COALESCE(u.account_stats_cost, u.total_cost) * COALESCE(u.account_rate_multiplier, 1)) > u.actual_cost + 0.000001
				THEN (COALESCE(u.account_stats_cost, u.total_cost) * COALESCE(u.account_rate_multiplier, 1)) - u.actual_cost
				ELSE 0 END), 0) AS inverted_loss,
			COALESCE(MAX(CASE
				WHEN u.billing_type = 0
				 AND u.actual_cost > 0
				 AND (COALESCE(u.account_stats_cost, u.total_cost) * COALESCE(u.account_rate_multiplier, 1)) > u.actual_cost + 0.000001
				THEN COALESCE(NULLIF(u.requested_model, ''), u.model) ELSE NULL END), '') AS inverted_model
		FROM usage_logs u
		LEFT JOIN groups g ON g.id = u.group_id
		WHERE u.created_at >= $1
	`
	if err := r.db.QueryRowContext(qCtx, usageAnomalyQuery, since24h).Scan(
		&stats.UnpricedUsageCount,
		&stats.UnpricedSampleModel,
		&stats.CostInvertedUsageCount,
		&stats.CostInvertedLossUSD,
		&stats.CostInvertedSampleModel,
	); err != nil {
		return nil, fmt.Errorf("query usage anomalies: %w", err)
	}

	// 3. 疑似重复扣款（24h 内同一 request_id 产生多条正余额扣费记录）
	dupQuery := `
		SELECT
			COUNT(*),
			COALESCE(MAX(request_id), '')
		FROM (
			SELECT request_id
			FROM usage_logs
			WHERE created_at >= $1
			  AND billing_type = 0
			  AND actual_cost > 0
			  AND request_id <> ''
			GROUP BY request_id
			HAVING COUNT(*) > 1
		) dup
	`
	if err := r.db.QueryRowContext(qCtx, dupQuery, since24h).Scan(
		&stats.DuplicateBillingCount,
		&stats.DuplicateBillingSampleRequestID,
	); err != nil {
		return nil, fmt.Errorf("query duplicate billing: %w", err)
	}

	// 4. 缓存命中率对比（近 24h vs 前 7 天基线，按计费口径 cache_read / total_input）
	// 优先查询小时预聚合表 usage_dashboard_hourly（8 天仅 ~192 行），无预聚合数据时再回退原始表；
	// 独立 2s 子超时，确保 P1 缓存基线查询抖动绝不阻断上方 P0 商业异常返回。
	cacheCtx, cacheCancel := context.WithTimeout(ctx, 2*time.Second)
	defer cacheCancel()

	cachePreaggQuery := `
		SELECT
			COALESCE(SUM(CASE WHEN bucket_start >= $2 THEN total_requests ELSE 0 END), 0) AS cur_samples,
			COALESCE(SUM(CASE WHEN bucket_start >= $2 THEN cache_read_tokens ELSE 0 END), 0) AS cur_read,
			COALESCE(SUM(CASE WHEN bucket_start >= $2 THEN (input_tokens + cache_creation_tokens + cache_read_tokens) ELSE 0 END), 0) AS cur_total,
			COALESCE(SUM(CASE WHEN bucket_start < $2 THEN total_requests ELSE 0 END), 0) AS base_samples,
			COALESCE(SUM(CASE WHEN bucket_start < $2 THEN cache_read_tokens ELSE 0 END), 0) AS base_read,
			COALESCE(SUM(CASE WHEN bucket_start < $2 THEN (input_tokens + cache_creation_tokens + cache_read_tokens) ELSE 0 END), 0) AS base_total
		FROM usage_dashboard_hourly
		WHERE bucket_start >= $1 AND bucket_start < $3
	`
	var curRead, curTotal, baseRead, baseTotal int64
	preaggErr := r.db.QueryRowContext(cacheCtx, cachePreaggQuery, baselineStart, since24h, now).Scan(
		&stats.CacheHitCurrentSamples,
		&curRead,
		&curTotal,
		&stats.CacheHitBaselineSamples,
		&baseRead,
		&baseTotal,
	)
	if preaggErr != nil || (stats.CacheHitCurrentSamples == 0 && stats.CacheHitBaselineSamples == 0) {
		cacheRawQuery := `
			SELECT
				COALESCE(SUM(CASE WHEN created_at >= $2 THEN 1 ELSE 0 END), 0) AS cur_samples,
				COALESCE(SUM(CASE WHEN created_at >= $2 THEN cache_read_tokens ELSE 0 END), 0) AS cur_read,
				COALESCE(SUM(CASE WHEN created_at >= $2 THEN (input_tokens + cache_creation_tokens + cache_read_tokens) ELSE 0 END), 0) AS cur_total,
				COALESCE(SUM(CASE WHEN created_at < $2 THEN 1 ELSE 0 END), 0) AS base_samples,
				COALESCE(SUM(CASE WHEN created_at < $2 THEN cache_read_tokens ELSE 0 END), 0) AS base_read,
				COALESCE(SUM(CASE WHEN created_at < $2 THEN (input_tokens + cache_creation_tokens + cache_read_tokens) ELSE 0 END), 0) AS base_total
			FROM usage_logs
			WHERE created_at >= $1 AND created_at < $3
		`
		if rawErr := r.db.QueryRowContext(cacheCtx, cacheRawQuery, baselineStart, since24h, now).Scan(
			&stats.CacheHitCurrentSamples,
			&curRead,
			&curTotal,
			&stats.CacheHitBaselineSamples,
			&baseRead,
			&baseTotal,
		); rawErr != nil {
			// P1 缓存基线查询超时或异常时降级为空样本，不阻断 P0 异常展示
			stats.CacheHitCurrentSamples = 0
			stats.CacheHitBaselineSamples = 0
			curRead, curTotal, baseRead, baseTotal = 0, 0, 0, 0
		}
	}
	if curTotal > 0 {
		stats.CacheHitCurrent24h = float64(curRead) / float64(curTotal)
	}
	if baseTotal > 0 {
		stats.CacheHitBaseline7d = float64(baseRead) / float64(baseTotal)
	}

	// 5. 待结算 / 支付已到账但超过 5 分钟未完成发货的订单积压
	pendingQuery := `
		SELECT
			COUNT(*),
			COALESCE(SUM(amount), 0)
		FROM payment_orders
		WHERE status IN ('PAID', 'RECHARGING')
		  AND COALESCE(paid_at, updated_at, created_at) < $1
	`
	if err := r.db.QueryRowContext(qCtx, pendingQuery, stuckBefore).Scan(
		&stats.PendingFulfillmentCount,
		&stats.PendingFulfillmentAmountUSD,
	); err != nil && err != sql.ErrNoRows {
		// 兼容未启用支付表或无记录场景：仅在真实 SQL 异常时返回错误
		return nil, fmt.Errorf("query pending fulfillment orders: %w", err)
	}

	return stats, nil
}

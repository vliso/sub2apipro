package service

import (
	"context"
	"fmt"
	"time"
)

const (
	opsBusinessAnomalyCacheTTL            = 20 * time.Second
	opsBusinessAnomalyQueryTimeout        = 6 * time.Second
	opsBusinessAnomalyWindowHours         = 24
	opsBusinessAnomalyMinCacheHitSamples  = 50
	opsBusinessAnomalyMinBaselineCacheHit = 0.15
	opsBusinessAnomalyCacheHitDropThresh  = 0.15
)

// OpsBusinessAnomalyStats 聚合自数据库的商业与计费异常原始信号。
type OpsBusinessAnomalyStats struct {
	UnpricedUsageCount              int64
	UnpricedSampleModel             string
	CostInvertedUsageCount          int64
	CostInvertedLossUSD             float64
	CostInvertedSampleModel         string
	DuplicateBillingCount           int64
	DuplicateBillingSampleRequestID string
	CacheHitCurrent24h              float64
	CacheHitCurrentSamples          int64
	CacheHitBaseline7d              float64
	CacheHitBaselineSamples         int64
	PendingFulfillmentCount         int64
	PendingFulfillmentAmountUSD     float64
}

// OpsBusinessAnomalyQuerier 可选仓储子接口（避免破坏既有 OpsRepository 单测 mock）。
type OpsBusinessAnomalyQuerier interface {
	GetBusinessAnomalyStats(ctx context.Context, now time.Time) (*OpsBusinessAnomalyStats, error)
}

// OpsBusinessAnomaly 单条商业运营 / 计费异常项。
type OpsBusinessAnomaly struct {
	Code           string            `json:"code"`
	Severity       string            `json:"severity"` // P0 | P1
	Active         bool              `json:"active"`
	Count          int64             `json:"count"`
	AmountUSD      *float64          `json:"amount_usd,omitempty"`
	SampleModel    string            `json:"sample_model,omitempty"`
	Detail         string            `json:"detail"`
	BasisNote      string            `json:"basis_note,omitempty"`
	DrilldownRoute string            `json:"drilldown_route"`
	DrilldownQuery map[string]string `json:"drilldown_query,omitempty"`
}

// OpsBusinessAnomaliesResponse GET /api/v1/admin/ops/business-anomalies 响应体。
type OpsBusinessAnomaliesResponse struct {
	CheckedAt   string               `json:"checked_at"`
	WindowHours int                  `json:"window_hours"`
	P0Count     int                  `json:"p0_count"`
	P1Count     int                  `json:"p1_count"`
	Items       []OpsBusinessAnomaly `json:"items"`
}

// SetPricingService 注入 PricingService 以感知 7 天全量核价逾期状态。
func (s *OpsService) SetPricingService(pricingService *PricingService) {
	if s == nil {
		return
	}
	s.pricingService = pricingService
}

func (s *OpsService) getCachedBusinessAnomalies(now time.Time) *OpsBusinessAnomaliesResponse {
	s.businessAnomalyCacheMu.Lock()
	defer s.businessAnomalyCacheMu.Unlock()
	if s.businessAnomalyCache != nil && now.Sub(s.businessAnomalyCacheAt) < opsBusinessAnomalyCacheTTL {
		return s.businessAnomalyCache
	}
	return nil
}

// GetBusinessAnomalies 返回 P0/P1 商业运营与计费异常汇总（带短 TTL 缓存防止面板高频轮询压库）。
// 返回值仅供只读序列化，调用方不得修改切片或 map 内容。
func (s *OpsService) GetBusinessAnomalies(ctx context.Context) (*OpsBusinessAnomaliesResponse, error) {
	if s == nil {
		return nil, fmt.Errorf("ops service is nil")
	}

	if cached := s.getCachedBusinessAnomalies(time.Now().UTC()); cached != nil {
		return cached, nil
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	ch := s.businessAnomalySF.DoChan("business_anomalies", func() (any, error) {
		queryAt := time.Now().UTC()
		if cached := s.getCachedBusinessAnomalies(queryAt); cached != nil {
			return cached, nil
		}

		stats := &OpsBusinessAnomalyStats{}
		if querier, ok := s.opsRepo.(OpsBusinessAnomalyQuerier); ok && querier != nil {
			// 剥离首个请求方的 cancel 信号，防止单个管理员切换页面中断同组并发 singleflight 查询。
			qCtx, qCancel := context.WithTimeout(context.WithoutCancel(ctx), opsBusinessAnomalyQueryTimeout)
			defer qCancel()
			var qErr error
			stats, qErr = querier.GetBusinessAnomalyStats(qCtx, queryAt)
			if qErr != nil {
				return nil, fmt.Errorf("query business anomaly stats: %w", qErr)
			}
			if stats == nil {
				stats = &OpsBusinessAnomalyStats{}
			}
		}

		var syncHealth *PricingSyncHealth
		if s.pricingService != nil {
			h := s.pricingService.GetSyncHealth()
			syncHealth = &h
		}

		completedAt := time.Now().UTC()
		resp := buildBusinessAnomaliesResponse(completedAt, stats, syncHealth)

		s.businessAnomalyCacheMu.Lock()
		s.businessAnomalyCache = resp
		s.businessAnomalyCacheAt = completedAt
		s.businessAnomalyCacheMu.Unlock()

		return resp, nil
	})

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case res := <-ch:
		if res.Err != nil {
			return nil, res.Err
		}
		resp, ok := res.Val.(*OpsBusinessAnomaliesResponse)
		if !ok {
			return nil, fmt.Errorf("unexpected business anomalies response type: %T", res.Val)
		}
		return resp, nil
	}
}

func buildBusinessAnomaliesResponse(
	now time.Time,
	stats *OpsBusinessAnomalyStats,
	syncHealth *PricingSyncHealth,
) *OpsBusinessAnomaliesResponse {
	if stats == nil {
		stats = &OpsBusinessAnomalyStats{}
	}

	items := make([]OpsBusinessAnomaly, 0, 6)

	// 1. P0: 未定价模型产生实际用量
	unpricedQuery := map[string]string{}
	if stats.UnpricedSampleModel != "" {
		unpricedQuery["model"] = stats.UnpricedSampleModel
	}
	unpricedDetail := "No unpriced paid token usage in the last 24h"
	if stats.UnpricedUsageCount > 0 {
		unpricedDetail = fmt.Sprintf("%d paid requests with tokens > 0 billed at $0 in last 24h", stats.UnpricedUsageCount)
		if stats.UnpricedSampleModel != "" {
			unpricedDetail += fmt.Sprintf(" (e.g. %s)", stats.UnpricedSampleModel)
		}
	}
	items = append(items, OpsBusinessAnomaly{
		Code:           "unpriced_usage",
		Severity:       "P0",
		Active:         stats.UnpricedUsageCount > 0,
		Count:          stats.UnpricedUsageCount,
		SampleModel:    stats.UnpricedSampleModel,
		Detail:         unpricedDetail,
		DrilldownRoute: "/admin/usage",
		DrilldownQuery: nonEmptyQuery(unpricedQuery),
	})

	// 2. P0: 模型实际收费低于账号统计成本
	invertedQuery := map[string]string{}
	if stats.CostInvertedSampleModel != "" {
		invertedQuery["model"] = stats.CostInvertedSampleModel
	}
	var invertedLossPtr *float64
	if stats.CostInvertedLossUSD > 0 {
		v := stats.CostInvertedLossUSD
		invertedLossPtr = &v
	}
	invertedDetail := "No cost-inverted balance requests detected in the last 24h"
	if stats.CostInvertedUsageCount > 0 {
		invertedDetail = fmt.Sprintf("%d requests where actual_cost < account_stats_cost in last 24h (est. diff $%.4f)",
			stats.CostInvertedUsageCount, stats.CostInvertedLossUSD)
		if stats.CostInvertedSampleModel != "" {
			invertedDetail += fmt.Sprintf(" (e.g. %s)", stats.CostInvertedSampleModel)
		}
	}
	items = append(items, OpsBusinessAnomaly{
		Code:           "cost_inverted_usage",
		Severity:       "P0",
		Active:         stats.CostInvertedUsageCount > 0,
		Count:          stats.CostInvertedUsageCount,
		AmountUSD:      invertedLossPtr,
		SampleModel:    stats.CostInvertedSampleModel,
		Detail:         invertedDetail,
		BasisNote:      "account_stats_cost_basis",
		DrilldownRoute: "/admin/usage",
		DrilldownQuery: nonEmptyQuery(invertedQuery),
	})

	// 3. P0: 疑似重复扣款（同一 request_id 多条正余额扣费）
	dupDetail := "No duplicate positive balance charges per request_id in the last 24h"
	if stats.DuplicateBillingCount > 0 {
		dupDetail = fmt.Sprintf("%d request_id(s) have multiple positive balance charges in last 24h", stats.DuplicateBillingCount)
		if stats.DuplicateBillingSampleRequestID != "" {
			dupDetail += fmt.Sprintf(" (e.g. %s)", stats.DuplicateBillingSampleRequestID)
		}
	}
	items = append(items, OpsBusinessAnomaly{
		Code:           "duplicate_billing",
		Severity:       "P0",
		Active:         stats.DuplicateBillingCount > 0,
		Count:          stats.DuplicateBillingCount,
		Detail:         dupDetail,
		DrilldownRoute: "/admin/usage",
	})

	// 4. P1: 模型定价超过 7 天未核验或同步连续失败
	pricingOverdue := false
	pricingCount := int64(0)
	pricingDetail := "Pricing catalog audit is within the 7-day cycle"
	if syncHealth != nil {
		if syncHealth.ConsecutiveSyncFailures >= 2 {
			pricingOverdue = true
			pricingCount = int64(syncHealth.ConsecutiveSyncFailures)
			pricingDetail = fmt.Sprintf("Pricing catalog sync failed %d consecutive times (%s)",
				syncHealth.ConsecutiveSyncFailures, syncHealth.LastSyncError)
		} else if syncHealth.WeeklyAuditOverdue {
			pricingOverdue = true
			pricingCount = 1
			if syncHealth.LastWeeklyAuditAt == nil {
				pricingDetail = "No completed 7-day full pricing audit recorded yet"
			} else {
				pricingDetail = fmt.Sprintf("Last full pricing audit was %s (>7 days ago)",
					syncHealth.LastWeeklyAuditAt.Format("2006-01-02"))
			}
		}
	}
	items = append(items, OpsBusinessAnomaly{
		Code:           "pricing_audit_overdue",
		Severity:       "P1",
		Active:         pricingOverdue,
		Count:          pricingCount,
		Detail:         pricingDetail,
		DrilldownRoute: "/admin/channels/pricing",
	})

	// 5. P1: 渠道缓存命中率异常下降（计费口径，需满足最小样本量防误报）
	cacheDropActive := false
	cacheDropCount := int64(0)
	cacheDetail := fmt.Sprintf("Insufficient samples for 24h vs 7d cache-read comparison (%d / %d reqs)",
		stats.CacheHitCurrentSamples, stats.CacheHitBaselineSamples)
	if stats.CacheHitCurrentSamples >= opsBusinessAnomalyMinCacheHitSamples &&
		stats.CacheHitBaselineSamples >= opsBusinessAnomalyMinCacheHitSamples {
		drop := stats.CacheHitBaseline7d - stats.CacheHitCurrent24h
		if stats.CacheHitBaseline7d >= opsBusinessAnomalyMinBaselineCacheHit && drop >= opsBusinessAnomalyCacheHitDropThresh {
			cacheDropActive = true
			cacheDropCount = 1
			cacheDetail = fmt.Sprintf("24h billing-basis cache read ratio dropped to %.1f%% vs 7d baseline %.1f%% (-%.1f pp)",
				stats.CacheHitCurrent24h*100, stats.CacheHitBaseline7d*100, drop*100)
		} else {
			cacheDetail = fmt.Sprintf("24h billing-basis cache read ratio %.1f%% vs 7d baseline %.1f%%",
				stats.CacheHitCurrent24h*100, stats.CacheHitBaseline7d*100)
		}
	}
	items = append(items, OpsBusinessAnomaly{
		Code:           "cache_hit_drop",
		Severity:       "P1",
		Active:         cacheDropActive,
		Count:          cacheDropCount,
		Detail:         cacheDetail,
		BasisNote:      "billing_cache_read_ratio",
		DrilldownRoute: "/admin/usage",
	})

	// 6. P1: 待结算 / 已支付未发货订单积压 (>5min)
	var pendingAmountPtr *float64
	if stats.PendingFulfillmentAmountUSD > 0 {
		v := stats.PendingFulfillmentAmountUSD
		pendingAmountPtr = &v
	}
	pendingDetail := "No PAID/RECHARGING orders stuck over 5 minutes"
	if stats.PendingFulfillmentCount > 0 {
		pendingDetail = fmt.Sprintf("%d paid order(s) stuck in PAID/RECHARGING over 5 minutes (total $%.2f)",
			stats.PendingFulfillmentCount, stats.PendingFulfillmentAmountUSD)
	}
	items = append(items, OpsBusinessAnomaly{
		Code:           "pending_fulfillment_backlog",
		Severity:       "P1",
		Active:         stats.PendingFulfillmentCount > 0,
		Count:          stats.PendingFulfillmentCount,
		AmountUSD:      pendingAmountPtr,
		Detail:         pendingDetail,
		DrilldownRoute: "/admin/orders",
		DrilldownQuery: map[string]string{"status": "PAID"},
	})

	p0Count := 0
	p1Count := 0
	for _, it := range items {
		if !it.Active {
			continue
		}
		if it.Severity == "P0" {
			p0Count++
		} else {
			p1Count++
		}
	}

	return &OpsBusinessAnomaliesResponse{
		CheckedAt:   now.Format(time.RFC3339),
		WindowHours: opsBusinessAnomalyWindowHours,
		P0Count:     p0Count,
		P1Count:     p1Count,
		Items:       items,
	}
}

func nonEmptyQuery(m map[string]string) map[string]string {
	if len(m) == 0 {
		return nil
	}
	return m
}

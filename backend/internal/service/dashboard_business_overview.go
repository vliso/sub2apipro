package service

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/timezone"
)

const dashboardBusinessOverviewCacheTTL = 20 * time.Second

// DashboardBusinessOverview 管理员首页「经营分析」面板聚合数据。
// 严格区分资金流入（充值）、已确认消费收入、账号统计成本估算与毛利，不混算现金流与利润。
type DashboardBusinessOverview struct {
	TodayRechargeUSD             float64  `json:"today_recharge_usd"`
	TodayRechargeOrders          int64    `json:"today_recharge_orders"`
	TodayActualConsumptionUSD    float64  `json:"today_actual_consumption_usd"`
	TodayAccountStatsCostUSD     float64  `json:"today_account_stats_cost_usd"`
	EstimatedGrossProfitUSD      float64  `json:"estimated_gross_profit_usd"`
	EstimatedGrossMarginPct      *float64 `json:"estimated_gross_margin_pct"` // 消费为 0 时返回 null
	TodayFreeUsageSubsidyUSD     float64  `json:"today_free_usage_subsidy_usd"`
	TodayRechargeBonusUSD        float64  `json:"today_recharge_bonus_usd"`
	TodayFreeSubsidyCostUSD      float64  `json:"today_free_subsidy_cost_usd"`
	TodayZeroBilledAnomalyCount  int64    `json:"today_zero_billed_anomaly_count"`
	TodayCostInvertedLossUSD     float64  `json:"today_cost_inverted_loss_usd"`
	PendingFulfillmentAmountUSD  float64  `json:"pending_fulfillment_amount_usd"`
	PendingFulfillmentOrderCount int64    `json:"pending_fulfillment_order_count"`
	TodayNewPayingUsers          int64    `json:"today_new_paying_users"`
	CostBasisNote                string   `json:"cost_basis_note"`
	GeneratedAt                  string   `json:"generated_at"`
}

// DashboardBusinessOverviewQuerier 可选仓储子接口（由 usageLogRepository 实现）。
type DashboardBusinessOverviewQuerier interface {
	GetBusinessOverview(ctx context.Context, todayStart, now time.Time) (*DashboardBusinessOverview, error)
}

// GetBusinessOverview 返回今日经营分析指标（带 20s 内存缓存）。
func (s *DashboardService) GetBusinessOverview(ctx context.Context) (*DashboardBusinessOverview, error) {
	if s == nil {
		return nil, fmt.Errorf("dashboard service is nil")
	}

	s.businessOverviewMu.Lock()
	now := timezone.Now()
	todayStart := timezone.StartOfDay(now)
	if s.businessOverviewCache != nil && !s.businessOverviewCacheAt.Before(todayStart) &&
		!s.businessOverviewCacheAt.After(now) &&
		now.Sub(s.businessOverviewCacheAt) < dashboardBusinessOverviewCacheTTL {
		cached := s.businessOverviewCache
		s.businessOverviewMu.Unlock()
		return cached, nil
	}
	s.businessOverviewStarted++
	request := s.businessOverviewStarted
	s.businessOverviewMu.Unlock()

	raw := &DashboardBusinessOverview{}
	if querier, ok := s.usageRepo.(DashboardBusinessOverviewQuerier); ok && querier != nil {
		var err error
		raw, err = querier.GetBusinessOverview(ctx, todayStart, now)
		if err != nil {
			return nil, fmt.Errorf("get business overview: %w", err)
		}
		if raw == nil {
			raw = &DashboardBusinessOverview{}
		}
	}

	overview := finalizeBusinessOverview(raw, now)

	s.businessOverviewMu.Lock()
	// A slower query may finish after a newer snapshot has been published.
	if request > s.businessOverviewPublished {
		s.businessOverviewPublished = request
		s.businessOverviewCache = overview
		s.businessOverviewCacheAt = now
	}
	latest := s.businessOverviewCache
	s.businessOverviewMu.Unlock()

	return latest, nil
}

func finalizeBusinessOverview(raw *DashboardBusinessOverview, now time.Time) *DashboardBusinessOverview {
	if raw == nil {
		raw = &DashboardBusinessOverview{}
	}
	out := *raw
	out.EstimatedGrossProfitUSD = out.TodayActualConsumptionUSD - out.TodayAccountStatsCostUSD
	if out.TodayActualConsumptionUSD > 0 {
		margin := (out.EstimatedGrossProfitUSD / out.TodayActualConsumptionUSD) * 100
		if !math.IsNaN(margin) && !math.IsInf(margin, 0) {
			rounded := math.Round(margin*100) / 100
			out.EstimatedGrossMarginPct = &rounded
		}
	} else {
		out.EstimatedGrossMarginPct = nil
	}
	out.TodayFreeSubsidyCostUSD = out.TodayFreeUsageSubsidyUSD + out.TodayRechargeBonusUSD
	out.CostBasisNote = "account_stats_cost_estimate"
	out.GeneratedAt = now.UTC().Format(time.RFC3339)
	return &out
}

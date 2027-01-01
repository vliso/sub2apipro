package service

import (
	"context"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/usagestats"
)

// AdminStatsRepository 只读管理端聚合结果，避免统计请求逐页读取并拼接明细。
type AdminStatsRepository interface {
	GetUserStatsAggregated(context.Context, int64, time.Time, time.Time) (*usagestats.UsageStats, error)
	GetGroupStats(context.Context, int64) (*AdminGroupStats, error)
	GetProxyStats(context.Context, *Proxy) (*AdminProxyStats, error)
}

// AdminGroupStats 的密钥数按当前绑定统计，用量按请求发生时记录的分组归属。
type AdminGroupStats struct {
	TotalAPIKeys  int64   `json:"total_api_keys"`
	ActiveAPIKeys int64   `json:"active_api_keys"`
	TotalRequests int64   `json:"total_requests"`
	TotalCost     float64 `json:"total_cost"`
}

// AdminProxyStats 的账号数来自数据库，流量样本来自本实例尚在缓存中的 HTTP 连接池。
// 已淘汰的池和 WebSocket 不在样本内，不能用当前账号绑定反推历史代理。
type AdminProxyStats struct {
	TotalAccounts  int64   `json:"total_accounts"`
	ActiveAccounts int64   `json:"active_accounts"`
	TotalRequests  int64   `json:"total_requests"`
	SuccessRate    float64 `json:"success_rate"`
	AverageLatency float64 `json:"average_latency"`
	SampleScope    string  `json:"sample_scope"`
}

func (s *adminServiceImpl) GetGroupStats(ctx context.Context, id int64) (*AdminGroupStats, error) {
	return s.statsRepo.GetGroupStats(ctx, id)
}

func (s *adminServiceImpl) GetProxyStats(ctx context.Context, id int64) (*AdminProxyStats, error) {
	// 以当前实际出口配置选择连接池，凭证只用于内部匹配，不进入统计响应。
	proxy, err := s.proxyRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return s.statsRepo.GetProxyStats(ctx, proxy)
}

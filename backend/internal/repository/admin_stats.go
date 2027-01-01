package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/usagestats"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

// 复用已有用户聚合查询，保证缓存 token 和标准费用口径与用量报表一致。
type userStatsReader interface {
	GetUserStatsAggregated(context.Context, int64, time.Time, time.Time) (*usagestats.UsageStats, error)
}

type adminStatsRepository struct {
	userStatsReader
	db       *sql.DB
	upstream service.HTTPUpstream
}

// NewAdminStatsRepository 共享网关已注入的 HTTP 客户端，不为查询触发代理探测。
func NewAdminStatsRepository(db *sql.DB, usage service.UsageLogRepository, upstream service.HTTPUpstream) service.AdminStatsRepository {
	return &adminStatsRepository{userStatsReader: usage, db: db, upstream: upstream}
}

func (r *adminStatsRepository) GetGroupStats(ctx context.Context, groupID int64) (*service.AdminGroupStats, error) {
	// 独立聚合两张表再合并单行结果，避免每条日志被关联的多个密钥重复放大。
	// 使用保留期内的原始日志，日汇总只保存实际扣款，无法还原标准费用。
	const query = `
		SELECT k.total, k.active, u.requests, u.cost
		FROM groups g
		CROSS JOIN (
			SELECT COUNT(*) AS total, COUNT(*) FILTER (WHERE status = $2) AS active
			FROM api_keys WHERE group_id = $1 AND deleted_at IS NULL
		) k
		CROSS JOIN (
			SELECT COUNT(*) AS requests, COALESCE(SUM(total_cost), 0) AS cost
			FROM usage_logs WHERE group_id = $1
		) u
		WHERE g.id = $1 AND g.deleted_at IS NULL`
	var stats service.AdminGroupStats
	err := r.db.QueryRowContext(ctx, query, groupID, service.StatusActive).Scan(
		&stats.TotalAPIKeys, &stats.ActiveAPIKeys, &stats.TotalRequests, &stats.TotalCost)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, service.ErrGroupNotFound
	}
	if err != nil {
		return nil, err
	}
	return &stats, nil
}

func (r *adminStatsRepository) GetProxyStats(ctx context.Context, proxy *service.Proxy) (*service.AdminProxyStats, error) {
	// 绑定状态与请求表现分开统计，切换代理时不会把账号的历史成功率移给新出口。
	const query = `
		SELECT COUNT(*), COUNT(*) FILTER (WHERE status = $2)
		FROM accounts WHERE proxy_id = $1 AND deleted_at IS NULL`
	stats := service.AdminProxyStats{SampleScope: "instance_cached_http_pools"}
	if err := r.db.QueryRowContext(ctx, query, proxy.ID, service.StatusActive).Scan(&stats.TotalAccounts, &stats.ActiveAccounts); err != nil {
		return nil, err
	}
	reader, ok := r.upstream.(interface {
		proxySamples(string) (proxySamples, error)
	})
	if !ok {
		return nil, errors.New("HTTP proxy statistics unavailable")
	}
	samples, err := reader.proxySamples(proxy.URL())
	if err != nil {
		return nil, err
	}
	stats.TotalRequests = samples.requests
	if samples.requests > 0 {
		stats.SuccessRate = float64(samples.successes) * 100 / float64(samples.requests)
		stats.AverageLatency = float64(samples.latency) / float64(time.Millisecond) / float64(samples.requests)
	}
	return &stats, nil
}

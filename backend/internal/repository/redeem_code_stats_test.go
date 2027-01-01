package repository

import (
	"context"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestRedeemCodeStats(t *testing.T) {
	// 使用内存数据库执行聚合 SQL，固定截止时间以覆盖到期日恰好相等的边界。
	_, client := newUserEntRepo(t)
	repo := &redeemCodeRepository{client: client}
	ctx := context.Background()
	now := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
	future := now.Add(time.Hour)
	past := now.Add(-time.Hour)
	empty, err := repo.AggregateRedeemCodes(ctx, now)
	require.NoError(t, err)
	require.Equal(t, service.RedeemCodeStats{ByType: map[string]int64{
		"balance": 0, "concurrency": 0, "subscription": 0, "invitation": 0, "trial": 0,
	}}, empty)

	// 已核销和禁用记录保留原状态，非货币类型、扣减记录与手动调账不能增加发放金额。
	err = repo.CreateBatch(ctx, []service.RedeemCode{
		{Code: "active", Type: service.RedeemTypeBalance, Status: service.StatusUnused, Value: 2.5},
		{Code: "future", Type: service.RedeemTypeSubscription, Status: service.StatusUnused, ExpiresAt: &future, Value: 30},
		{Code: "expired", Type: service.RedeemTypeInvitation, Status: service.StatusExpired},
		{Code: "boundary", Type: service.RedeemTypeBalance, Status: service.StatusUnused, ExpiresAt: &now, Value: 3},
		{Code: "used", Type: service.RedeemTypeBalance, Status: service.StatusUsed, ExpiresAt: &past, Value: 10.25},
		{Code: "deduct", Type: service.RedeemTypeBalance, Status: service.StatusUsed, Value: -5},
		{Code: "disabled", Type: service.RedeemTypeBalance, Status: service.StatusDisabled, ExpiresAt: &past, Value: 20},
		{Code: "limit", Type: service.RedeemTypeConcurrency, Status: service.StatusUsed, Value: 10},
		{Code: "adjustment", Type: service.AdjustmentTypeAdminBalance, Status: service.StatusUsed, Value: 100},
	})
	require.NoError(t, err)
	stats, err := repo.AggregateRedeemCodes(ctx, now)
	require.NoError(t, err)
	require.Equal(t, service.RedeemCodeStats{
		TotalCodes: 9, ActiveCodes: 2, UsedCodes: 4, ExpiredCodes: 2,
		TotalValue: 35.75, TotalValueDistributed: 10.25,
		ByType: map[string]int64{
			"balance": 5, "concurrency": 1, "subscription": 1, "invitation": 1, "trial": 0, "admin_balance": 1,
		},
	}, stats)
}

func TestRedeemCodeStatsService(t *testing.T) {
	// 走正式构造函数，验证旧服务字段兼容，并确保请求取消时不会返回空统计。
	_, client := newUserEntRepo(t)
	repo := NewRedeemCodeRepository(client)
	svc := service.NewRedeemService(repo, nil, nil, nil, nil, nil, nil, nil)
	ctx := context.Background()
	require.NoError(t, repo.Create(ctx, &service.RedeemCode{
		Code: "unused", Type: service.RedeemTypeBalance, Status: service.StatusUnused, Value: 5,
	}))
	stats, err := svc.GetStats(ctx)
	require.NoError(t, err)
	require.Equal(t, map[string]any{
		"total_codes": int64(1), "unused_codes": int64(1), "used_codes": int64(0), "total_value": 5.0,
	}, stats)

	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	stats, err = svc.GetStats(cancelled)
	require.ErrorIs(t, err, context.Canceled)
	require.Nil(t, stats)
}

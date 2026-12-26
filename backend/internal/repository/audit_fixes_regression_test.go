//go:build unit

package repository

import (
	"context"
	"math"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

func TestUsageBillingRepo_RejectsNegativeOrNonFiniteAmounts(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer func() { _ = db.Close() }()

	repo := &usageBillingRepository{db: db}

	// 单笔 Apply 传入 NaN 应在开启事务前即被拒绝
	_, err = repo.Apply(context.Background(), &service.UsageBillingCommand{
		RequestID:   "req-nan-1",
		UserID:      1,
		APIKeyID:    1,
		BalanceCost: math.NaN(),
	})
	require.ErrorIs(t, err, errUsageBillingBatchNonFiniteAmount)

	// 单笔 Apply 传入负数金额应被拒绝
	_, err = repo.Apply(context.Background(), &service.UsageBillingCommand{
		RequestID:   "req-neg-1",
		UserID:      1,
		APIKeyID:    1,
		BalanceCost: -1.0,
	})
	require.ErrorIs(t, err, errUsageBillingNegativeAmount)

	// 批量生图 Capture 传入负数 ActualAmount 应被拒绝，防止凭空加钱
	_, err = repo.CaptureBatchImageBalance(context.Background(), &service.BatchImageBalanceHoldCommand{
		RequestID:    "req-neg-capture",
		BatchID:      "batch-1",
		UserID:       1,
		APIKeyID:     1,
		HoldAmount:   10.0,
		ActualAmount: -5.0,
	})
	require.ErrorIs(t, err, errUsageBillingNegativeAmount)

	// 确认在开启事务前即已拦截，零 DB 交互
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestHasDuplicateSlots(t *testing.T) {
	require.False(t, hasDuplicateSlots([]int64{-3, -2, -1}))
	require.True(t, hasDuplicateSlots([]int64{10, 10, 20}))
	require.False(t, hasDuplicateSlots([]int64{1}))
}

func TestBillingCache_DeductUserBalance_CorruptedValueSafe(t *testing.T) {
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	defer func() { _ = rdb.Close() }()

	require.NoError(t, mr.Set(billingBalanceKey(42), "corrupted-not-a-number"))

	cache := NewBillingCache(rdb)
	err := cache.DeductUserBalance(context.Background(), 42, 1.5)
	require.NoError(t, err, "corrupted Redis balance value must not crash Lua script")
}

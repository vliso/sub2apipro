//go:build unit

package repository

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

func newMiniRedisCache(t *testing.T) (*billingCache, *miniredis.Miniredis) {
	t.Helper()
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	return &billingCache{rdb: rdb}, mr
}

func TestUserPlatformQuotaCache_GetMissReturnsNotFound(t *testing.T) {
	c, _ := newMiniRedisCache(t)
	entry, ok, err := c.GetUserPlatformQuotaCache(context.Background(), 1, "anthropic")
	if err != nil {
		t.Fatal(err)
	}
	if ok || entry != nil {
		t.Errorf("expected miss, got ok=%v entry=%v", ok, entry)
	}
}

func TestUserPlatformQuotaCache_SetThenGet(t *testing.T) {
	c, _ := newMiniRedisCache(t)
	ctx := context.Background()
	dailyLimit := 20.0
	ts := time.Date(2024, 5, 1, 0, 0, 0, 0, time.UTC)
	in := &service.UserPlatformQuotaCacheEntry{
		DailyUsageUSD:    1.5,
		WeeklyUsageUSD:   3.0,
		MonthlyUsageUSD:  10.0,
		Version:          7,
		SchemaVersion:    service.UserPlatformQuotaCacheSchemaV1,
		DailyLimitUSD:    &dailyLimit,
		DailyWindowStart: &ts,
	}
	if err := c.SetUserPlatformQuotaCache(ctx, 1, "openai", in, time.Minute); err != nil {
		t.Fatal(err)
	}
	got, ok, err := c.GetUserPlatformQuotaCache(ctx, 1, "openai")
	if err != nil || !ok {
		t.Fatalf("get: ok=%v err=%v", ok, err)
	}
	if got.DailyUsageUSD != 1.5 || got.WeeklyUsageUSD != 3.0 || got.MonthlyUsageUSD != 10.0 || got.Version != 7 {
		t.Errorf("got = %+v, want %+v", got, in)
	}
	if got.SchemaVersion != service.UserPlatformQuotaCacheSchemaV1 {
		t.Errorf("SchemaVersion = %d, want %d", got.SchemaVersion, service.UserPlatformQuotaCacheSchemaV1)
	}
	if got.DailyLimitUSD == nil || *got.DailyLimitUSD != dailyLimit {
		t.Errorf("DailyLimitUSD = %v, want %v", got.DailyLimitUSD, dailyLimit)
	}
	if got.DailyWindowStart == nil || !got.DailyWindowStart.Equal(ts) {
		t.Errorf("DailyWindowStart = %v, want %v", got.DailyWindowStart, ts)
	}
}

func TestUserPlatformQuotaCache_NilLimitSetThenGet(t *testing.T) {
	c, _ := newMiniRedisCache(t)
	ctx := context.Background()
	in := &service.UserPlatformQuotaCacheEntry{
		DailyUsageUSD: 1.0,
		SchemaVersion: service.UserPlatformQuotaCacheSchemaV1,
		// DailyLimitUSD nil → 无限额
	}
	if err := c.SetUserPlatformQuotaCache(ctx, 1, "openai", in, time.Minute); err != nil {
		t.Fatal(err)
	}
	got, ok, err := c.GetUserPlatformQuotaCache(ctx, 1, "openai")
	if err != nil || !ok {
		t.Fatalf("get: ok=%v err=%v", ok, err)
	}
	if got.DailyLimitUSD != nil {
		t.Errorf("DailyLimitUSD should be nil for unlimited, got %v", got.DailyLimitUSD)
	}
}

func TestUserPlatformQuotaCache_IncrMissIsNoop(t *testing.T) {
	c, _ := newMiniRedisCache(t)
	if err := c.IncrUserPlatformQuotaUsageCache(context.Background(), 1, "openai", 0.5, time.Minute, false); err != nil {
		t.Fatal(err)
	}
	_, ok, _ := c.GetUserPlatformQuotaCache(context.Background(), 1, "openai")
	if ok {
		t.Error("expected key absent after no-op incr")
	}
}

func TestUserPlatformQuotaCache_IncrHitAccumulates(t *testing.T) {
	c, _ := newMiniRedisCache(t)
	ctx := context.Background()
	// SchemaVersion 必须显式设为 V1,否则 Lua 脚本会因 schema 不匹配而 return 0,跳过累加。
	_ = c.SetUserPlatformQuotaCache(ctx, 1, "openai", &service.UserPlatformQuotaCacheEntry{
		Version:       1,
		SchemaVersion: service.UserPlatformQuotaCacheSchemaV1,
	}, time.Minute)
	if err := c.IncrUserPlatformQuotaUsageCache(ctx, 1, "openai", 0.5, time.Minute, false); err != nil {
		t.Fatal(err)
	}
	if err := c.IncrUserPlatformQuotaUsageCache(ctx, 1, "openai", 0.25, time.Minute, false); err != nil {
		t.Fatal(err)
	}
	got, _, _ := c.GetUserPlatformQuotaCache(ctx, 1, "openai")
	if got.DailyUsageUSD != 0.75 || got.WeeklyUsageUSD != 0.75 || got.MonthlyUsageUSD != 0.75 {
		t.Errorf("got %+v, want daily/weekly/monthly=0.75", got)
	}
	if got.Version != 3 {
		t.Errorf("version = %d, want 3 (initial 1 + 2 incr)", got.Version)
	}
}

func TestUserPlatformQuotaCache_Delete(t *testing.T) {
	c, _ := newMiniRedisCache(t)
	ctx := context.Background()
	_ = c.SetUserPlatformQuotaCache(ctx, 1, "openai", &service.UserPlatformQuotaCacheEntry{Version: 1}, time.Minute)
	if err := c.DeleteUserPlatformQuotaCache(ctx, 1, "openai"); err != nil {
		t.Fatal(err)
	}
	_, ok, _ := c.GetUserPlatformQuotaCache(ctx, 1, "openai")
	if ok {
		t.Error("expected miss after delete")
	}
}

func TestUserPlatformQuotaCache_ResetExpiredWindows_CASPreservesConcurrentIncr(t *testing.T) {
	c, _ := newMiniRedisCache(t)
	ctx := context.Background()
	dailyLimit := 10.0
	yesterday := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	today := time.Date(2026, 4, 2, 0, 0, 0, 0, time.UTC)
	thisWeek := time.Date(2026, 3, 30, 0, 0, 0, 0, time.UTC)

	if err := c.SetUserPlatformQuotaCache(ctx, 7, "openai", &service.UserPlatformQuotaCacheEntry{
		DailyUsageUSD:     8.0,
		WeeklyUsageUSD:    20.0,
		MonthlyUsageUSD:   30.0,
		DailyLimitUSD:     &dailyLimit,
		DailyWindowStart:  &yesterday,
		WeeklyWindowStart: &thisWeek,
		Version:           1,
		SchemaVersion:     service.UserPlatformQuotaCacheSchemaV1,
	}, time.Minute); err != nil {
		t.Fatal(err)
	}

	// Matching oldStart resets ONLY the expired daily window while keeping weekly/monthly usage and limits.
	if err := c.ResetExpiredUserPlatformQuotaWindows(
		ctx, 7, "openai",
		true, &yesterday, &today,
		false, nil, nil,
		false, nil, nil,
		time.Minute,
	); err != nil {
		t.Fatal(err)
	}
	got, ok, err := c.GetUserPlatformQuotaCache(ctx, 7, "openai")
	if err != nil || !ok {
		t.Fatalf("get after CAS reset: ok=%v err=%v", ok, err)
	}
	if got.DailyUsageUSD != 0 {
		t.Fatalf("DailyUsageUSD = %v, want 0", got.DailyUsageUSD)
	}
	if got.WeeklyUsageUSD != 20.0 || got.MonthlyUsageUSD != 30.0 {
		t.Fatalf("non-expired windows must be preserved: got weekly=%v monthly=%v", got.WeeklyUsageUSD, got.MonthlyUsageUSD)
	}
	if got.DailyWindowStart == nil || !got.DailyWindowStart.Equal(today) {
		t.Fatalf("DailyWindowStart = %v, want %v", got.DailyWindowStart, today)
	}

	// Simulate a concurrent request accruing usage in the new window.
	if err := c.IncrUserPlatformQuotaUsageCache(ctx, 7, "openai", 3.5, time.Minute, false); err != nil {
		t.Fatal(err)
	}

	// A second worker with stale OldStart=yesterday must NOT wipe out the new window's 3.5 usage!
	if err := c.ResetExpiredUserPlatformQuotaWindows(
		ctx, 7, "openai",
		true, &yesterday, &today,
		false, nil, nil,
		false, nil, nil,
		time.Minute,
	); err != nil {
		t.Fatal(err)
	}
	got, ok, err = c.GetUserPlatformQuotaCache(ctx, 7, "openai")
	if err != nil || !ok {
		t.Fatalf("get after stale CAS: ok=%v err=%v", ok, err)
	}
	if got.DailyUsageUSD != 3.5 {
		t.Fatalf("stale CAS must NOT zero concurrent usage: got %v, want 3.5", got.DailyUsageUSD)
	}
}

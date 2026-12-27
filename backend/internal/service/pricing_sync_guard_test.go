//go:build unit

package service

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

type sequencedPricingRemoteClient struct {
	hashes    []string
	hashErrs  []error
	bodies    []string
	bodyErrs  []error
	hashIdx   int
	bodyIdx   int
	hashCalls int
	bodyCalls int
}

func (c *sequencedPricingRemoteClient) FetchHashText(_ context.Context, _ string) (string, error) {
	c.hashCalls++
	idx := c.hashIdx
	if idx < len(c.hashes)-1 || idx < len(c.hashErrs)-1 {
		c.hashIdx++
	}
	if idx < len(c.hashErrs) && c.hashErrs[idx] != nil {
		return "", c.hashErrs[idx]
	}
	if idx < len(c.hashes) {
		return c.hashes[idx], nil
	}
	return "", errors.New("no hash configured")
}

func (c *sequencedPricingRemoteClient) FetchPricingJSON(_ context.Context, _ string) ([]byte, error) {
	c.bodyCalls++
	idx := c.bodyIdx
	if idx < len(c.bodies)-1 || idx < len(c.bodyErrs)-1 {
		c.bodyIdx++
	}
	if idx < len(c.bodyErrs) && c.bodyErrs[idx] != nil {
		return nil, c.bodyErrs[idx]
	}
	if idx < len(c.bodies) {
		return []byte(c.bodies[idx]), nil
	}
	return nil, errors.New("no body configured")
}

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return fmt.Sprintf("%x", sum)
}

func buildSyntheticCatalogJSON(count int) string {
	var b strings.Builder
	b.WriteString("{")
	for i := 0; i < count; i++ {
		if i > 0 {
			b.WriteString(",")
		}
		fmt.Fprintf(&b, `"model-%03d":{"input_cost_per_token":1e-6,"output_cost_per_token":3e-6,"mode":"chat"}`, i)
	}
	b.WriteString("}")
	return b.String()
}

func TestPricingSyncGuard_StrictHashMismatchRejectsAndPreservesOldSnapshot(t *testing.T) {
	oldBody := `{"stable-model":{"input_cost_per_token":2e-6,"output_cost_per_token":6e-6,"mode":"chat"}}`
	badBody := `{"bad-model":{"input_cost_per_token":9e-6,"output_cost_per_token":9e-6,"mode":"chat"}}`
	oldHash := sha256Hex(oldBody)
	wrongHash := sha256Hex("completely-different-content")

	remote := &sequencedPricingRemoteClient{
		hashes: []string{oldHash, wrongHash, wrongHash},
		bodies: []string{oldBody, badBody, badBody},
	}
	svc := NewPricingService(&config.Config{Pricing: config.PricingConfig{
		DataDir:          t.TempDir(),
		RemoteURL:        "https://example.com/pricing.json",
		HashURL:          "https://example.com/pricing.sha256",
		StrictHashVerify: true,
	}}, remote)

	// 首次同步一致，成功发布
	require.NoError(t, svc.ForceUpdate())
	require.NotNil(t, svc.GetModelPricing("stable-model"))
	require.Equal(t, 0, svc.GetSyncHealth().ConsecutiveSyncFailures)

	// 二次同步摘要不符且成对重试后仍不符 -> 拒绝发布并保留旧快照
	err := svc.ForceUpdate()
	require.Error(t, err)
	require.Contains(t, err.Error(), "hash mismatch persisted")
	require.NotNil(t, svc.GetModelPricing("stable-model"), "previous valid snapshot must be preserved")
	require.Nil(t, svc.GetModelPricing("bad-model"), "mismatched candidate must not be published")
	require.Equal(t, 1, svc.GetSyncHealth().ConsecutiveSyncFailures)
	require.NotEmpty(t, svc.GetSyncHealth().LastRejectedCandidateReason)
}

func TestPricingSyncGuard_StrictHashPairedRetryRecoversCleanly(t *testing.T) {
	staleBody := `{"v1":{"input_cost_per_token":1e-6,"output_cost_per_token":2e-6,"mode":"chat"}}`
	freshBody := `{"v2":{"input_cost_per_token":3e-6,"output_cost_per_token":9e-6,"mode":"chat"}}`
	freshHash := sha256Hex(freshBody)

	remote := &sequencedPricingRemoteClient{
		hashes: []string{freshHash, freshHash},
		bodies: []string{staleBody, freshBody},
	}
	svc := NewPricingService(&config.Config{Pricing: config.PricingConfig{
		DataDir:          t.TempDir(),
		RemoteURL:        "https://example.com/pricing.json",
		HashURL:          "https://example.com/pricing.sha256",
		StrictHashVerify: true,
	}}, remote)

	// 第一次 body 是旧版与 freshHash 不符，触发成对重试后拿到新版一致 -> 发布成功
	require.NoError(t, svc.ForceUpdate())
	require.Equal(t, 2, remote.bodyCalls)
	require.NotNil(t, svc.GetModelPricing("v2"))
	require.Nil(t, svc.GetModelPricing("v1"))
}

func TestPricingSyncGuard_RejectsEmptyAndAbnormallyShrunkCatalog(t *testing.T) {
	bigCatalog := buildSyntheticCatalogJSON(60)
	tinyCatalog := buildSyntheticCatalogJSON(10) // 60 -> 10 骤降 >50%

	remote := &sequencedPricingRemoteClient{
		hashes: []string{sha256Hex(bigCatalog), sha256Hex("{}"), sha256Hex(tinyCatalog)},
		bodies: []string{bigCatalog, "{}", tinyCatalog},
	}
	svc := NewPricingService(&config.Config{Pricing: config.PricingConfig{
		DataDir:          t.TempDir(),
		RemoteURL:        "https://example.com/pricing.json",
		HashURL:          "https://example.com/pricing.sha256",
		StrictHashVerify: true,
	}}, remote)

	require.NoError(t, svc.ForceUpdate())
	require.Equal(t, 60, svc.GetSyncHealth().ModelCount)

	// 空目录必须拒绝
	err := svc.ForceUpdate()
	require.Error(t, err)
	require.Contains(t, err.Error(), "no valid pricing entries")
	require.Equal(t, 60, svc.GetSyncHealth().ModelCount)

	// 骤降 >50% 必须拒绝并保留原 60 条
	err = svc.ForceUpdate()
	require.Error(t, err)
	require.Contains(t, err.Error(), "shrank abnormally")
	require.Equal(t, 60, svc.GetSyncHealth().ModelCount)
}

func TestPricingSyncGuard_WeeklyAuditPersistenceAnd168HourOverdueDetection(t *testing.T) {
	dataDir := t.TempDir()
	body := `{"gemini-4-neon":{"input_cost_per_token":3e-6,"output_cost_per_token":1.5e-5,"mode":"chat"}}`
	hash := sha256Hex(body)
	now := time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC)

	remote := &sequencedPricingRemoteClient{
		hashes: []string{hash, hash},
		bodies: []string{body, body},
	}
	svc := NewPricingService(&config.Config{Pricing: config.PricingConfig{
		DataDir:                  dataDir,
		RemoteURL:                "https://example.com/pricing.json",
		HashURL:                  "https://example.com/pricing.sha256",
		StrictHashVerify:         true,
		WeeklyAuditIntervalHours: 168,
	}}, remote)
	svc.nowFunc = func() time.Time { return now }

	require.NoError(t, svc.ForceUpdate())
	h1 := svc.GetSyncHealth()
	require.False(t, h1.WeeklyAuditOverdue)
	require.NotNil(t, h1.LastWeeklyAuditAt)

	// 模拟进程重启并推进时间至 169 小时后 -> 应从磁盘恢复元数据并判定周检逾期
	svcRestarted := NewPricingService(&config.Config{Pricing: config.PricingConfig{
		DataDir:                  dataDir,
		RemoteURL:                "https://example.com/pricing.json",
		HashURL:                  "https://example.com/pricing.sha256",
		StrictHashVerify:         true,
		WeeklyAuditIntervalHours: 168,
	}}, remote)
	later := now.Add(169 * time.Hour)
	svcRestarted.nowFunc = func() time.Time { return later }
	svcRestarted.loadSyncHealthMeta()

	require.True(t, svcRestarted.GetSyncHealth().WeeklyAuditOverdue, "169h elapsed should mark weekly audit overdue")

	// 执行周检补跑 -> 成功后刷新 LastWeeklyAuditAt，不再逾期
	svcRestarted.runWeeklyAuditIfDue(true)
	h2 := svcRestarted.GetSyncHealth()
	require.False(t, h2.WeeklyAuditOverdue)
	require.Equal(t, later, *h2.LastWeeklyAuditAt)
}

func TestPricingSyncGuard_RunManualAuditSync_PreservesIncreasesAheadOfDecreasesAndDeepCopiesHealth(t *testing.T) {
	// Build 60 models that decrease + 3 models that increase
	var oldB, newB strings.Builder
	oldB.WriteString("{")
	newB.WriteString("{")
	for i := 0; i < 60; i++ {
		if i > 0 {
			oldB.WriteString(",")
			newB.WriteString(",")
		}
		fmt.Fprintf(&oldB, `"drop-%03d":{"input_cost_per_token":5e-6,"output_cost_per_token":10e-6,"mode":"chat"}`, i)
		fmt.Fprintf(&newB, `"drop-%03d":{"input_cost_per_token":2e-6,"output_cost_per_token":4e-6,"mode":"chat"}`, i)
	}
	for i := 0; i < 3; i++ {
		fmt.Fprintf(&oldB, `,"hike-%02d":{"input_cost_per_token":1e-6,"output_cost_per_token":2e-6,"mode":"chat"}`, i)
		fmt.Fprintf(&newB, `,"hike-%02d":{"input_cost_per_token":4e-6,"output_cost_per_token":8e-6,"mode":"chat"}`, i)
	}
	oldB.WriteString("}")
	newB.WriteString("}")

	oldBody, newBody := oldB.String(), newB.String()
	remote := &sequencedPricingRemoteClient{
		hashes: []string{sha256Hex(oldBody), sha256Hex(newBody)},
		bodies: []string{oldBody, newBody},
	}
	svc := NewPricingService(&config.Config{Pricing: config.PricingConfig{
		DataDir:          t.TempDir(),
		RemoteURL:        "https://example.com/pricing.json",
		HashURL:          "https://example.com/pricing.sha256",
		StrictHashVerify: true,
	}}, remote)

	require.NoError(t, svc.ForceUpdate())
	res, err := svc.RunManualAuditSync()
	require.NoError(t, err)
	require.Equal(t, 3, res.PriceIncreaseCnt)
	require.Len(t, res.PriceChanges, 50)
	// First 3 entries MUST be the 3 price increases in deterministic sorted order
	require.Equal(t, []string{"hike-00", "hike-01", "hike-02"}, []string{
		res.PriceChanges[0].Model,
		res.PriceChanges[1].Model,
		res.PriceChanges[2].Model,
	})
	require.Equal(t, "increased", res.PriceChanges[0].Direction)

	// Deep copy check: mutating returned GetSyncHealth must not corrupt internal state
	h1 := svc.GetSyncHealth()
	require.Len(t, h1.LastAuditPriceChanges, 50)
	h1.LastAuditPriceChanges[0].Model = "mutated"
	*h1.LastWeeklyAuditAt = time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)

	h2 := svc.GetSyncHealth()
	require.Equal(t, "hike-00", h2.LastAuditPriceChanges[0].Model)
	require.NotEqual(t, 2000, h2.LastWeeklyAuditAt.Year())
}

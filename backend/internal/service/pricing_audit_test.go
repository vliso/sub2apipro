//go:build unit

package service

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

func newAuditCatalog(t *testing.T, bodies ...string) *PricingService {
	t.Helper()
	remote := &sequencedPricingRemoteClient{bodies: bodies}
	for _, body := range bodies {
		remote.hashes = append(remote.hashes, sha256Hex(body))
	}
	s := NewPricingService(&config.Config{Pricing: config.PricingConfig{
		DataDir: t.TempDir(), RemoteURL: "https://example.com/prices.json",
		HashURL: "https://example.com/prices.sha256", StrictHashVerify: true,
		WeeklyAuditIntervalHours: 168,
	}}, remote)
	require.NoError(t, s.ForceUpdate())
	return s
}

func TestPricingAuditNoSourceDoesNotClearFailure(t *testing.T) {
	for _, url := range []string{"", "  "} {
		s := NewPricingService(&config.Config{Pricing: config.PricingConfig{DataDir: t.TempDir(), RemoteURL: url}}, nil)
		s.recordSyncFailure("prior error", false)
		before := s.GetSyncHealth()
		result, err := s.RunManualAuditSync()
		require.Error(t, err)
		require.Nil(t, result)
		require.Equal(t, before, s.GetSyncHealth())
	}
}

func TestPricingAuditMissingLocalSourceAndLegacyEmptySuccess(t *testing.T) {
	s := newHotReloadPricingService(t, "", "")
	s.cfg.Pricing.OverrideFile = filepath.Join(s.cfg.Pricing.DataDir, "missing.json")
	fake := `{"model_count":0,"last_weekly_audit_at":"2099-01-01T00:00:00Z"}`
	require.NoError(t, os.WriteFile(s.getMetaFilePath(), []byte(fake), 0600))
	s.loadSyncHealthMeta()
	require.True(t, s.GetSyncHealth().WeeklyAuditOverdue)
	_, err := s.RunManualAuditSync()
	require.Error(t, err)
	require.Nil(t, s.GetSyncHealth().LastWeeklyAuditAt)
}

func TestPricingAuditEmptyLocalCandidateKeepsLastGoodCatalog(t *testing.T) {
	s := newHotReloadPricingService(t, "", "{}")
	require.NoError(t, os.WriteFile(s.getPricingFilePath(), []byte("{}"), 0600))
	_, err := s.RunManualAuditSync()
	require.Error(t, err)
	require.NotNil(t, s.GetModelPricing("remote-model"))
	require.True(t, s.GetSyncHealth().WeeklyAuditOverdue)
}

func TestPricingAuditWeeklyAfterRefreshAndRestart(t *testing.T) {
	const before = `{"alpha":{"input_cost_per_token":1e-6,"output_cost_per_token":4e-6}}`
	const after = `{"alpha":{"input_cost_per_token":2e-6,"output_cost_per_token":4e-6}}`
	s := newAuditCatalog(t, before, after)
	last := *s.GetSyncHealth().LastWeeklyAuditAt
	require.NoError(t, s.ForceUpdate()) // normal poll already published the new price
	require.Equal(t, last, *s.GetSyncHealth().LastWeeklyAuditAt)
	remote := s.remoteClient.(*sequencedPricingRemoteClient)
	restarted := NewPricingService(s.cfg, remote)
	restarted.loadSyncHealthMeta()
	require.NoError(t, restarted.loadPricingData(s.getPricingFilePath()))
	now := last.Add(168*time.Hour - time.Millisecond)
	restarted.nowFunc = func() time.Time { return now }
	restarted.runWeeklyAuditIfDue(true)
	require.Equal(t, 2, remote.bodyCalls)
	now = now.Add(time.Millisecond)
	restarted.runWeeklyAuditIfDue(true)
	require.Equal(t, 3, remote.bodyCalls)
	h := restarted.GetSyncHealth()
	require.False(t, h.WeeklyAuditOverdue)
	require.Len(t, h.LastAuditPriceChanges, 1)
	require.Equal(t, 1e-6, h.LastAuditPriceChanges[0].OldInputPrice)
	require.Equal(t, 2e-6, h.LastAuditPriceChanges[0].NewInputPrice)
	again := NewPricingService(s.cfg, remote)
	again.loadSyncHealthMeta()
	require.Equal(t, h.LastAuditPriceChanges, again.GetSyncHealth().LastAuditPriceChanges)
	result, err := restarted.RunManualAuditSync()
	require.NoError(t, err)
	require.Empty(t, result.PriceChanges)
}

func TestPricingAuditLocalHotReloadUsesAuditedRates(t *testing.T) {
	s := newHotReloadPricingService(t, "", `{"remote-model":{"cache_read_input_token_cost":1e-7}}`)
	_, err := s.RunManualAuditSync()
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(s.cfg.Pricing.OverrideFile, []byte(`{"remote-model":{"cache_read_input_token_cost":3e-7}}`), 0600))
	s.reloadIfCustomFilesChanged()
	result, err := s.RunManualAuditSync()
	require.NoError(t, err)
	require.True(t, result.RemoteSyncSkipped)
	require.Equal(t, 1, result.PriceIncreaseCnt)
}

func TestPricingAuditMixedRatesCountOnceAndIsolateResults(t *testing.T) {
	const before = `{"m":{"input_cost_per_token":1e-6,"cache_read_input_token_cost":1e-7,"output_cost_per_image":0.01}}`
	const after = `{"m":{"input_cost_per_token":0,"cache_read_input_token_cost":3e-7,"output_cost_per_image":0.02,"cache_creation_input_token_cost":2e-6}}`
	s := newAuditCatalog(t, before, after)
	result, err := s.RunManualAuditSync()
	require.NoError(t, err)
	require.Equal(t, 1, result.PriceIncreaseCnt)
	require.Len(t, result.PriceChanges, 1)
	require.Equal(t, "increased", result.PriceChanges[0].Direction)
	want := []PricingRateChange{
		{Field: "cache_read", Old: 1e-7, New: 3e-7, Direction: "increased"},
		{Field: "cache_write", New: 2e-6, Direction: "increased"},
		{Field: "input", Old: 1e-6, Direction: "decreased"},
		{Field: "per_image", Old: 0.01, New: 0.02, Direction: "increased"},
	}
	require.Equal(t, want, result.PriceChanges[0].RateChanges)
	result.PriceChanges[0].RateChanges[0].New = 0
	h := s.GetSyncHealth()
	require.Equal(t, want, h.LastAuditPriceChanges[0].RateChanges)
	h.LastAuditPriceChanges[0].RateChanges[0].New = 0
	require.Equal(t, want, s.GetSyncHealth().LastAuditPriceChanges[0].RateChanges)
}

func TestPricingAuditMetadataFailureDoesNotAdvanceBaseline(t *testing.T) {
	const before = `{"m":{"input_cost_per_token":1e-6}}`
	const after = `{"m":{"input_cost_per_token":3e-6}}`
	s := newAuditCatalog(t, before, after)
	last := *s.GetSyncHealth().LastWeeklyAuditAt
	s.nowFunc = func() time.Time { return last.Add(169 * time.Hour) }
	saved := filepath.Join(s.cfg.Pricing.DataDir, "saved-meta.json")
	require.NoError(t, os.Rename(s.getMetaFilePath(), saved))
	require.NoError(t, os.Mkdir(s.getMetaFilePath(), 0700))
	_, err := s.RunManualAuditSync()
	require.Error(t, err)
	h := s.GetSyncHealth()
	require.True(t, h.WeeklyAuditOverdue)
	require.NotEmpty(t, h.LastSyncError)
	require.Equal(t, last, *h.LastWeeklyAuditAt)
	require.NoError(t, os.Remove(s.getMetaFilePath()))
	result, err := s.RunManualAuditSync()
	require.NoError(t, err)
	require.Equal(t, 1, result.PriceIncreaseCnt)
}

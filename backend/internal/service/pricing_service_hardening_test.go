//go:build unit

package service

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

func TestPricingService_B04_FetchRemoteHashNilClientNoPanicAndIdempotentStop(t *testing.T) {
	dir := t.TempDir()
	localPricing := filepath.Join(dir, "model_pricing.json")
	require.NoError(t, os.WriteFile(localPricing, []byte(`{"gpt-5.4":{"input_cost_per_token":0.0000025,"output_cost_per_token":0.000015}}`), 0o600))

	cfg := &config.Config{
		Pricing: config.PricingConfig{
			DataDir:                  dir,
			RemoteURL:                "https://example.com/pricing.json",
			HashURL:                  "https://example.com/pricing.sha256",
			WeeklyAuditIntervalHours: 168,
		},
	}

	ps := NewPricingService(cfg, nil)
	require.NotPanics(t, func() {
		_, err := ps.fetchRemoteHash()
		require.Error(t, err)
		require.Contains(t, err.Error(), "remote client is unavailable")
	})

	require.NoError(t, ps.Initialize())
	require.NotPanics(t, func() {
		ps.Stop()
		ps.Stop() // Stop must be idempotent
	})
}

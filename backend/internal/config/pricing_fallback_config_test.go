package config

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoadPricingUnpricedFallbackDefaults(t *testing.T) {
	resetViperWithJWTSecret(t)

	cfg, err := Load()
	require.NoError(t, err)
	require.True(t, cfg.Pricing.UnpricedFallbackEnabled)
	require.InDelta(t, 3.0, cfg.Pricing.UnpricedFallbackInputPerMillion, 1e-9)
	require.InDelta(t, 15.0, cfg.Pricing.UnpricedFallbackOutputPerMillion, 1e-9)
	require.InDelta(t, 0.3, cfg.Pricing.UnpricedFallbackCacheReadPerMillion, 1e-9)
	require.InDelta(t, 3.75, cfg.Pricing.UnpricedFallbackCacheCreationPerMillion, 1e-9)
}

func TestValidatePricingUnpricedFallback(t *testing.T) {
	resetViperWithJWTSecret(t)
	baseCfg, err := Load()
	require.NoError(t, err)
	require.NoError(t, baseCfg.Validate())

	t.Run("negative rate rejected", func(t *testing.T) {
		cfg := *baseCfg
		cfg.Pricing.UnpricedFallbackInputPerMillion = -1
		require.ErrorContains(t, cfg.Validate(), "pricing.unpriced_fallback_input_per_million")
	})

	t.Run("NaN rate rejected", func(t *testing.T) {
		cfg := *baseCfg
		cfg.Pricing.UnpricedFallbackOutputPerMillion = math.NaN()
		require.ErrorContains(t, cfg.Validate(), "pricing.unpriced_fallback_output_per_million")
	})

	t.Run("Inf rate rejected", func(t *testing.T) {
		cfg := *baseCfg
		cfg.Pricing.UnpricedFallbackCacheReadPerMillion = math.Inf(1)
		require.ErrorContains(t, cfg.Validate(), "pricing.unpriced_fallback_cache_read_per_million")
	})

	t.Run("enabled with all zero rates rejected", func(t *testing.T) {
		cfg := *baseCfg
		cfg.Pricing.UnpricedFallbackEnabled = true
		cfg.Pricing.UnpricedFallbackInputPerMillion = 0
		cfg.Pricing.UnpricedFallbackOutputPerMillion = 0
		cfg.Pricing.UnpricedFallbackCacheReadPerMillion = 0
		cfg.Pricing.UnpricedFallbackCacheCreationPerMillion = 0
		require.ErrorContains(t, cfg.Validate(), "pricing.unpriced_fallback_*_per_million")
	})

	t.Run("disabled with all zero rates allowed", func(t *testing.T) {
		cfg := *baseCfg
		cfg.Pricing.UnpricedFallbackEnabled = false
		cfg.Pricing.UnpricedFallbackInputPerMillion = 0
		cfg.Pricing.UnpricedFallbackOutputPerMillion = 0
		cfg.Pricing.UnpricedFallbackCacheReadPerMillion = 0
		cfg.Pricing.UnpricedFallbackCacheCreationPerMillion = 0
		require.NoError(t, cfg.Validate())
	})
}

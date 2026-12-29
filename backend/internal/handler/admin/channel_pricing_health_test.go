package admin

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type stubPricingChannelRepo struct {
	channels []service.Channel
}

func (r *stubPricingChannelRepo) Create(context.Context, *service.Channel) error { return nil }
func (r *stubPricingChannelRepo) GetByID(context.Context, int64) (*service.Channel, error) {
	return nil, service.ErrChannelNotFound
}
func (r *stubPricingChannelRepo) Update(context.Context, *service.Channel) error { return nil }
func (r *stubPricingChannelRepo) Delete(context.Context, int64) error            { return nil }
func (r *stubPricingChannelRepo) List(context.Context, pagination.PaginationParams, string, string) ([]service.Channel, *pagination.PaginationResult, error) {
	return r.channels, &pagination.PaginationResult{Total: int64(len(r.channels))}, nil
}
func (r *stubPricingChannelRepo) ListAll(context.Context) ([]service.Channel, error) {
	return r.channels, nil
}
func (r *stubPricingChannelRepo) ExistsByName(context.Context, string) (bool, error) {
	return false, nil
}
func (r *stubPricingChannelRepo) ExistsByNameExcluding(context.Context, string, int64) (bool, error) {
	return false, nil
}
func (r *stubPricingChannelRepo) GetGroupIDs(context.Context, int64) ([]int64, error) {
	return nil, nil
}
func (r *stubPricingChannelRepo) SetGroupIDs(context.Context, int64, []int64) error { return nil }
func (r *stubPricingChannelRepo) GetChannelIDByGroupID(context.Context, int64) (int64, error) {
	return 0, nil
}
func (r *stubPricingChannelRepo) GetGroupsInOtherChannels(context.Context, int64, []int64) ([]int64, error) {
	return nil, nil
}
func (r *stubPricingChannelRepo) GetGroupPlatforms(context.Context, []int64) (map[int64]string, error) {
	return map[int64]string{}, nil
}
func (r *stubPricingChannelRepo) ListModelPricing(context.Context, int64) ([]service.ChannelModelPricing, error) {
	return nil, nil
}
func (r *stubPricingChannelRepo) CreateModelPricing(context.Context, *service.ChannelModelPricing) error {
	return nil
}
func (r *stubPricingChannelRepo) UpdateModelPricing(context.Context, *service.ChannelModelPricing) error {
	return nil
}
func (r *stubPricingChannelRepo) DeleteModelPricing(context.Context, int64) error { return nil }
func (r *stubPricingChannelRepo) ReplaceModelPricing(context.Context, int64, []service.ChannelModelPricing) error {
	return nil
}

type stubPricingRemoteClient struct {
	body []byte
}

func (c *stubPricingRemoteClient) FetchPricingJSON(context.Context, string) ([]byte, error) {
	return c.body, nil
}
func (c *stubPricingRemoteClient) FetchHashText(context.Context, string) (string, error) {
	sum := sha256.Sum256(c.body)
	return hex.EncodeToString(sum[:]), nil
}

func TestChannelHandler_GetPricingHealth_ClassifiesAnomalies(t *testing.T) {
	gin.SetMode(gin.TestMode)

	catalogBody := []byte(`{
		"gpt-5.4": {
			"input_cost_per_token": 0.0000025,
			"output_cost_per_token": 0.000015,
			"litellm_provider": "openai",
			"mode": "chat"
		},
		"claude-sonnet-4": {
			"input_cost_per_token": 0.000003,
			"output_cost_per_token": 0.000015,
			"litellm_provider": "anthropic",
			"mode": "chat"
		}
	}`)

	cfg := &config.Config{
		Pricing: config.PricingConfig{
			DataDir:                  t.TempDir(),
			RemoteURL:                "https://example.com/pricing.json",
			HashURL:                  "https://example.com/pricing.sha256",
			StrictHashVerify:         true,
			WeeklyAuditIntervalHours: 168,
		},
	}
	remote := &stubPricingRemoteClient{body: catalogBody}
	pricingSvc := service.NewPricingService(cfg, remote)
	require.NoError(t, pricingSvc.Initialize())
	t.Cleanup(func() { pricingSvc.Stop() })

	billingSvc := service.NewBillingService(cfg, pricingSvc)

	lowIn := 0.000001
	lowOut := 0.000005
	okIn := 0.000005
	okOut := 0.00002
	zero := 0.0

	repo := &stubPricingChannelRepo{
		channels: []service.Channel{
			{
				ID:     1,
				Name:   "Main OpenAI",
				Status: service.StatusActive,
				ModelPricing: []service.ChannelModelPricing{
					{
						Platform:    service.PlatformOpenAI,
						Models:      []string{"gpt-5.4"},
						BillingMode: service.BillingModeToken,
						InputPrice:  &lowIn,
						OutputPrice: &lowOut,
					},
					{
						Platform:    service.PlatformAnthropic,
						Models:      []string{"claude-sonnet-4"},
						BillingMode: service.BillingModeToken,
						InputPrice:  &okIn,
						OutputPrice: &okOut,
					},
					{
						Platform:    service.PlatformOpenAI,
						Models:      []string{"zero-rate-model"},
						BillingMode: service.BillingModeToken,
						InputPrice:  &zero,
						OutputPrice: &zero,
					},
				},
				ModelMapping: map[string]map[string]string{
					service.PlatformOpenAI: {
						"alias-unpriced": "completely-unknown-xyz-model",
					},
				},
			},
			{
				ID:     2,
				Name:   "Paused Channel",
				Status: service.StatusDisabled,
				ModelPricing: []service.ChannelModelPricing{
					{
						Platform:    service.PlatformAnthropic,
						Models:      []string{"claude-opus-4"},
						BillingMode: service.BillingModeToken,
						InputPrice:  &okIn,
						OutputPrice: &okOut,
					},
				},
			},
		},
	}

	channelSvc := service.NewChannelService(repo, nil, nil, pricingSvc, nil)
	handler := NewChannelHandler(channelSvc, billingSvc, pricingSvc)

	r := gin.New()
	r.GET("/api/v1/admin/channels/pricing/health", handler.GetPricingHealth)
	r.POST("/api/v1/admin/channels/pricing/audit-sync", handler.TriggerPricingAuditSync)

	// 1. Check GET /pricing/health
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/channels/pricing/health", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)

	var envelope struct {
		Code int                   `json:"code"`
		Data PricingHealthResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &envelope))
	require.Equal(t, 0, envelope.Code)
	require.Equal(t, 5, envelope.Data.Summary.DiscoveredModels)
	require.Equal(t, 1, envelope.Data.Summary.HealthyModels)
	require.Zero(t, envelope.Data.Summary.CostInvertedModels)
	require.Equal(t, 1, envelope.Data.Summary.BelowCatalogModels)
	var found bool
	for _, issue := range envelope.Data.Anomalies {
		if issue.IssueType == "below_catalog_price" {
			found = true
			require.Equal(t, "catalog_standard", issue.ReferenceSource)
		}
	}
	require.True(t, found)
	require.Equal(t, 1, envelope.Data.Summary.InvalidPricingModels)
	require.Equal(t, 1, envelope.Data.Summary.MissingPricingModels)
	require.Equal(t, 1, envelope.Data.Summary.DisabledModels)
	require.False(t, envelope.Data.SyncHealth.WeeklyAuditOverdue)

	// 2. Simulate upstream price increase and trigger manual audit sync
	remote.body = []byte(`{
		"gpt-5.4": {
			"input_cost_per_token": 0.000004,
			"output_cost_per_token": 0.00002,
			"litellm_provider": "openai",
			"mode": "chat"
		},
		"claude-sonnet-4": {
			"input_cost_per_token": 0.000003,
			"output_cost_per_token": 0.000015,
			"litellm_provider": "anthropic",
			"mode": "chat"
		}
	}`)
	syncReq := httptest.NewRequest(http.MethodPost, "/api/v1/admin/channels/pricing/audit-sync", nil)
	syncW := httptest.NewRecorder()
	r.ServeHTTP(syncW, syncReq)
	require.Equal(t, http.StatusOK, syncW.Code)

	var syncEnvelope struct {
		Code int `json:"code"`
		Data struct {
			Health      PricingHealthResponse          `json:"health"`
			AuditResult service.PricingAuditSyncResult `json:"audit_result"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(syncW.Body.Bytes(), &syncEnvelope))
	require.True(t, syncEnvelope.Data.AuditResult.Synced)
	require.Equal(t, 1, syncEnvelope.Data.AuditResult.PriceIncreaseCnt)
	require.Equal(t, 1, syncEnvelope.Data.Health.Summary.PriceIncreasedModels)

	// 3. Immediate second trigger hits cooldown (429)
	syncReq2 := httptest.NewRequest(http.MethodPost, "/api/v1/admin/channels/pricing/audit-sync", nil)
	syncW2 := httptest.NewRecorder()
	r.ServeHTTP(syncW2, syncReq2)
	require.Equal(t, http.StatusTooManyRequests, syncW2.Code)
}

func TestChannelHandler_CacheOnlyIncreaseReachesHealth(t *testing.T) {
	remote := &stubPricingRemoteClient{body: []byte(`{"model":{"input_cost_per_token":1e-6,"cache_read_input_token_cost":1e-7}}`)}
	pricing := service.NewPricingService(&config.Config{Pricing: config.PricingConfig{
		DataDir: t.TempDir(), RemoteURL: "https://example.com/prices.json",
	}}, remote)
	require.NoError(t, pricing.ForceUpdate())
	remote.body = []byte(`{"model":{"input_cost_per_token":1e-6,"cache_read_input_token_cost":3e-7}}`)
	r := gin.New()
	handler := NewChannelHandler(nil, nil, pricing)
	r.POST("/audit", handler.TriggerPricingAuditSync)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/audit", nil))
	require.Equal(t, http.StatusOK, w.Code)
	var response struct {
		Data struct {
			Health PricingHealthResponse `json:"health"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
	health := response.Data.Health
	require.Equal(t, 1, health.Summary.PriceIncreasedModels)
	require.Len(t, health.Anomalies, 1)
	require.Contains(t, health.Anomalies[0].Detail, "cache_read")
	require.Len(t, health.PriceChanges, 1)
	require.Equal(t, []service.PricingRateChange{{Field: "cache_read", Old: 1e-7, New: 3e-7, Direction: "increased"}}, health.PriceChanges[0].RateChanges)
	require.NotContains(t, w.Body.String(), "audited_rates")
}

func TestChannelHandler_AuditWithoutSourceCannotReturnSuccess(t *testing.T) {
	pricing := service.NewPricingService(&config.Config{Pricing: config.PricingConfig{DataDir: t.TempDir()}}, nil)
	r := gin.New()
	handler := NewChannelHandler(nil, nil, pricing)
	r.POST("/audit", handler.TriggerPricingAuditSync)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/audit", nil))
	require.Equal(t, http.StatusServiceUnavailable, w.Code)
	require.True(t, pricing.GetSyncHealth().WeeklyAuditOverdue)
}

func TestPricingHealthEffectiveRates(t *testing.T) {
	pos, zero := 0.00001, 0.0
	max := 100
	for _, tc := range []struct {
		name      string
		mode      service.BillingMode
		rate      *float64
		intervals []service.PricingInterval
		healthy   bool
	}{
		{"empty request tier", service.BillingModePerRequest, nil, []service.PricingInterval{{}}, false},
		{"inherited default", service.BillingModeImage, &pos, []service.PricingInterval{{}}, true},
		{"missing later tier", service.BillingModeVideo, nil, []service.PricingInterval{{PerRequestPrice: &pos}, {}}, false},
		{"later zero tier", service.BillingModeToken, &pos, []service.PricingInterval{{MinTokens: 100, InputPrice: &zero, OutputPrice: &zero}}, false},
		{"tier gap", service.BillingModeToken, nil, []service.PricingInterval{{MaxTokens: &max, InputPrice: &pos, OutputPrice: &pos}}, false},
		{"complete tiers", service.BillingModeToken, nil, []service.PricingInterval{{MaxTokens: &max, InputPrice: &pos, OutputPrice: &pos}, {MinTokens: 100, InputPrice: &pos, OutputPrice: &pos}}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := service.ChannelModelPricing{Platform: "gemini", Models: []string{"example"}, BillingMode: tc.mode, Intervals: tc.intervals}
			if tc.mode == service.BillingModeToken {
				p.InputPrice, p.OutputPrice = tc.rate, tc.rate
			} else {
				p.PerRequestPrice = tc.rate
			}
			ch := &service.Channel{Status: service.StatusActive, ModelPricing: []service.ChannelModelPricing{p}}
			var s PricingHealthSummary
			var a []PricingHealthAnomaly
			inspectChannelPricingHealth(ch, nil, &s, &a)
			require.Equal(t, tc.healthy, s.HealthyModels == 1)
			require.Equal(t, 1, s.HealthyModels+len(a))
		})
	}
}

func TestPricingHealthWildcardWithoutRates(t *testing.T) {
	ch := &service.Channel{Status: service.StatusActive,
		ModelPricing: []service.ChannelModelPricing{{Platform: "gemini", Models: []string{"gemini-*"}}},
		ModelMapping: map[string]map[string]string{"gemini": {"alias": "gemini-new", "alias2": "gemini-new"}}}
	var s PricingHealthSummary
	var a []PricingHealthAnomaly
	inspectChannelPricingHealth(ch, nil, &s, &a)
	require.Zero(t, s.HealthyModels)
	require.Equal(t, 2, s.DiscoveredModels)
	require.Len(t, a, 2)
	require.Equal(t, "unverified_pricing", a[0].IssueType)
	require.Equal(t, "gemini-new", a[1].Model)
	require.Equal(t, "missing_pricing", a[1].IssueType)
}

func TestPricingHealthAccountCostOnLaterTier(t *testing.T) {
	base, discounted := 0.00001, 0.000001
	p := service.ChannelModelPricing{Models: []string{"example"}, InputPrice: &base, OutputPrice: &base,
		Intervals: []service.PricingInterval{{MinTokens: 100, InputPrice: &discounted}}}
	ch := &service.Channel{
		Status: service.StatusActive, ModelPricing: []service.ChannelModelPricing{p},
		AccountStatsPricingRules: []service.AccountStatsPricingRule{
			{Pricing: []service.ChannelModelPricing{{Models: p.Models, InputPrice: &base}}},
			{Pricing: []service.ChannelModelPricing{{Models: p.Models, InputPrice: &discounted}}},
		},
	}
	var summary PricingHealthSummary
	var anomalies []PricingHealthAnomaly
	inspectChannelPricingHealth(ch, nil, &summary, &anomalies)
	require.Len(t, anomalies, 1)
	require.Equal(t, 1, summary.CostInvertedModels)
	require.Zero(t, summary.BelowCatalogModels)
	require.Equal(t, "account_stats_rule", anomalies[0].ReferenceSource)
	require.Equal(t, discounted, *anomalies[0].ChannelInputPrice)
	require.Equal(t, base, *anomalies[0].ReferenceInputPrice)
}

func TestPricingHealthNilCardAndImageCacheRates(t *testing.T) {
	// 1. ResolveChannelTokenRates must safely handle nil card without panic
	resolver := &service.ModelPricingResolver{}
	require.Nil(t, resolver.ResolveChannelTokenRates(nil, nil))

	// 2. Token-billed image model with positive ImageOutputPrice and zero text prices is valid (healthy)
	zero := 0.0
	imgOut := 0.00003
	neg := -0.000001
	pos := 0.000005

	ch := &service.Channel{
		Status: service.StatusActive,
		ModelPricing: []service.ChannelModelPricing{
			{
				Platform:         service.PlatformGemini,
				Models:           []string{"gemini-image-token"},
				BillingMode:      service.BillingModeToken,
				InputPrice:       &zero,
				OutputPrice:      &zero,
				ImageOutputPrice: &imgOut,
			},
			{
				Platform:       service.PlatformAnthropic,
				Models:         []string{"claude-neg-cache"},
				BillingMode:    service.BillingModeToken,
				InputPrice:     &pos,
				OutputPrice:    &pos,
				CacheReadPrice: &neg,
			},
		},
	}

	var summary PricingHealthSummary
	var anomalies []PricingHealthAnomaly
	inspectChannelPricingHealth(ch, nil, &summary, &anomalies)
	require.Equal(t, 2, summary.DiscoveredModels)
	require.Equal(t, 1, summary.HealthyModels)
	require.Equal(t, 1, summary.InvalidPricingModels)
	require.Len(t, anomalies, 1)
	require.Equal(t, "claude-neg-cache", anomalies[0].Model)
	require.Equal(t, "invalid_pricing", anomalies[0].IssueType)
	require.Equal(t, "P0", anomalies[0].Severity)
}

func TestChannelHandler_TriggerPricingAuditSync_RejectsInFlightConcurrentRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)

	cfg := &config.Config{
		Pricing: config.PricingConfig{
			DataDir:                  t.TempDir(),
			RemoteURL:                "https://example.com/pricing.json",
			HashURL:                  "https://example.com/pricing.sha256",
			StrictHashVerify:         true,
			WeeklyAuditIntervalHours: 168,
		},
	}
	remote := &stubPricingRemoteClient{body: []byte(`{"gpt-5.4":{"input_cost_per_token":0.000002,"output_cost_per_token":0.00001}}`)}
	pricingSvc := service.NewPricingService(cfg, remote)
	require.NoError(t, pricingSvc.Initialize())
	t.Cleanup(func() { pricingSvc.Stop() })

	handler := NewChannelHandler(nil, nil, pricingSvc)
	// Simulate an in-flight audit sync even if cooldown window has elapsed
	handler.auditSyncRunning.Store(true)

	r := gin.New()
	r.POST("/api/v1/admin/channels/pricing/audit-sync", handler.TriggerPricingAuditSync)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/channels/pricing/audit-sync", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusTooManyRequests, w.Code)
	require.Contains(t, w.Body.String(), "PRICING_AUDIT_IN_PROGRESS")
}

func TestChannelHandler_B09_DeterministicCatalogLookupAndImageModelSupport(t *testing.T) {
	cfg := &config.Config{
		Pricing: config.PricingConfig{
			DataDir: t.TempDir(),
		},
	}
	remote := &stubPricingRemoteClient{
		body: []byte(`{
			"gpt-5.4":{"input_cost_per_token":0.0000025,"output_cost_per_token":0.000015,"litellm_provider":"openai","mode":"chat"},
			"imagen-3":{"output_cost_per_image":0.03,"litellm_provider":"vertex_ai","mode":"image_generation"}
		}`),
	}
	cfg.Pricing.RemoteURL = "https://example.com/pricing.json"
	cfg.Pricing.HashURL = "https://example.com/pricing.sha256"
	pricingSvc := service.NewPricingService(cfg, remote)
	require.NoError(t, pricingSvc.Initialize())
	t.Cleanup(func() { pricingSvc.Stop() })

	billingSvc := service.NewBillingService(cfg, pricingSvc)
	repo := &stubPricingChannelRepo{
		channels: []service.Channel{
			{
				ID:     1,
				Name:   "test-ch",
				Status: service.StatusActive,
				ModelMapping: map[string]map[string]string{
					service.PlatformOpenAI: {
						"alias-unknown": "gpt-custom-unpriced-99",
					},
					service.PlatformGemini: {
						"alias-image": "imagen-3",
					},
				},
			},
		},
	}
	channelSvc := service.NewChannelService(repo, nil, nil, pricingSvc, nil)
	handler := NewChannelHandler(channelSvc, billingSvc, pricingSvc)

	resp, err := handler.buildPricingHealth(context.Background())
	require.NoError(t, err)
	require.Equal(t, 2, resp.Summary.DiscoveredModels)
	require.Equal(t, 1, resp.Summary.HealthyModels, "image-only catalog model imagen-3 must be treated as healthy")
	require.Equal(t, 1, resp.Summary.MissingPricingModels, "unknown mapped gpt-* model must not be masked by fuzzy fallback")
	require.Len(t, resp.Anomalies, 1)
	require.Equal(t, "gpt-custom-unpriced-99", resp.Anomalies[0].Model)
	require.Equal(t, "missing_pricing", resp.Anomalies[0].IssueType)
}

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
	require.Equal(t, 1, envelope.Data.Summary.CostInvertedModels)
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

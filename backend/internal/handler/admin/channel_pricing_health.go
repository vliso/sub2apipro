package admin

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

const pricingAuditSyncCooldown = 10 * time.Second

// PricingHealthAnomaly 描述单条渠道/模型定价健康异常或价格变动。
type PricingHealthAnomaly struct {
	Model                string   `json:"model"`
	ChannelID            int64    `json:"channel_id,omitempty"`
	ChannelName          string   `json:"channel_name,omitempty"`
	Platform             string   `json:"platform,omitempty"`
	IssueType            string   `json:"issue_type"` // missing_pricing | cost_inverted | invalid_pricing | disabled_channel | price_increased
	Severity             string   `json:"severity"`   // P0 | P1 | info
	Detail               string   `json:"detail"`
	ReferenceSource      string   `json:"reference_source,omitempty"` // account_stats_rule | catalog_standard | audit_diff
	ChannelInputPrice    *float64 `json:"channel_input_price,omitempty"`
	ChannelOutputPrice   *float64 `json:"channel_output_price,omitempty"`
	ReferenceInputPrice  *float64 `json:"reference_input_price,omitempty"`
	ReferenceOutputPrice *float64 `json:"reference_output_price,omitempty"`
}

// PricingHealthSummary 汇总渠道与全局价卡的健康指标。
type PricingHealthSummary struct {
	DiscoveredModels     int `json:"discovered_models"`
	CatalogModelCount    int `json:"catalog_model_count"`
	HealthyModels        int `json:"healthy_models"`
	MissingPricingModels int `json:"missing_pricing_models"`
	PriceIncreasedModels int `json:"price_increased_models"`
	ExpiredPricingModels int `json:"expired_pricing_models"`
	CostInvertedModels   int `json:"cost_inverted_models"`
	InvalidPricingModels int `json:"invalid_pricing_models"`
	DisabledModels       int `json:"disabled_models"`
}

// PricingHealthResponse GET /api/v1/admin/channels/pricing/health 响应体。
type PricingHealthResponse struct {
	Summary      PricingHealthSummary         `json:"summary"`
	SyncHealth   service.PricingSyncHealth    `json:"sync_health"`
	Anomalies    []PricingHealthAnomaly       `json:"anomalies"`
	PriceChanges []service.PricingPriceChange `json:"price_changes"`
	CheckedAt    string                       `json:"checked_at"`
}

// GetPricingHealth 返回渠道与模型定价健康检查汇总及异常清单。
// GET /api/v1/admin/channels/pricing/health
func (h *ChannelHandler) GetPricingHealth(c *gin.Context) {
	resp, err := h.buildPricingHealth(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, resp)
}

// TriggerPricingAuditSync 手动触发全量核价同步并返回刷新后的健康状态。
// POST /api/v1/admin/channels/pricing/audit-sync
func (h *ChannelHandler) TriggerPricingAuditSync(c *gin.Context) {
	if h.pricingService == nil {
		response.ErrorFrom(c, infraerrors.ServiceUnavailable("PRICING_SERVICE_UNAVAILABLE", "pricing service is unavailable"))
		return
	}

	nowNano := time.Now().UnixNano()
	lastNano := h.auditSyncLastAt.Load()
	if lastNano > 0 && time.Duration(nowNano-lastNano) < pricingAuditSyncCooldown {
		remain := (pricingAuditSyncCooldown - time.Duration(nowNano-lastNano)).Round(time.Second)
		if remain < time.Second {
			remain = time.Second
		}
		response.ErrorFrom(c, infraerrors.TooManyRequests(
			"PRICING_AUDIT_COOLDOWN",
			fmt.Sprintf("pricing audit sync was just triggered, please retry in %s", remain),
		))
		return
	}
	if !h.auditSyncLastAt.CompareAndSwap(lastNano, nowNano) {
		response.ErrorFrom(c, infraerrors.TooManyRequests(
			"PRICING_AUDIT_IN_PROGRESS",
			"pricing audit sync is already running",
		))
		return
	}

	auditResult, err := h.pricingService.RunManualAuditSync()
	if err != nil {
		// 同步失败时允许管理员稍后重试，重置冷却窗口避免卡死
		h.auditSyncLastAt.Store(0)
		response.ErrorFrom(c, infraerrors.ServiceUnavailable("PRICING_AUDIT_SYNC_FAILED", fmt.Sprintf("pricing audit sync failed: %v", err)))
		return
	}

	health, err := h.buildPricingHealth(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}

	response.Success(c, gin.H{
		"health":       health,
		"audit_result": auditResult,
	})
}

func (h *ChannelHandler) buildPricingHealth(ctx context.Context) (*PricingHealthResponse, error) {
	syncHealth := service.PricingSyncHealth{WeeklyAuditOverdue: true}
	if h.pricingService != nil {
		syncHealth = h.pricingService.GetSyncHealth()
	}

	var channels []service.Channel
	if h.channelService != nil {
		var err error
		channels, err = h.channelService.ListAll(ctx)
		if err != nil {
			return nil, err
		}
	}

	summary := PricingHealthSummary{
		CatalogModelCount: syncHealth.ModelCount,
	}
	anomalies := make([]PricingHealthAnomaly, 0)

	for i := range channels {
		ch := &channels[i]
		inspectChannelPricingHealth(ch, h.billingService, &summary, &anomalies)
	}

	// 汇总最近一次核价记录到的价格变动
	priceChanges := make([]service.PricingPriceChange, 0, len(syncHealth.LastAuditPriceChanges))
	for _, change := range syncHealth.LastAuditPriceChanges {
		priceChanges = append(priceChanges, change)
		if change.Direction == "increased" {
			summary.PriceIncreasedModels++
			oldIn, newIn := change.OldInputPrice, change.NewInputPrice
			oldOut, newOut := change.OldOutputPrice, change.NewOutputPrice
			anomalies = append(anomalies, PricingHealthAnomaly{
				Model:                change.Model,
				IssueType:            "price_increased",
				Severity:             "P1",
				Detail:               fmt.Sprintf("catalog rate increased: input %.6g -> %.6g, output %.6g -> %.6g", oldIn, newIn, oldOut, newOut),
				ReferenceSource:      "audit_diff",
				ChannelInputPrice:    &newIn,
				ChannelOutputPrice:   &newOut,
				ReferenceInputPrice:  &oldIn,
				ReferenceOutputPrice: &oldOut,
			})
		}
	}

	// 若未配置渠道模型，仍以目录模型数作为已发现基数；否则已发现模型 = 渠道覆盖模型数
	activeEvaluated := summary.HealthyModels + summary.MissingPricingModels + summary.CostInvertedModels + summary.InvalidPricingModels
	if summary.DiscoveredModels == 0 && syncHealth.ModelCount > 0 {
		summary.DiscoveredModels = syncHealth.ModelCount
		summary.HealthyModels = syncHealth.ModelCount
		activeEvaluated = syncHealth.ModelCount
	}
	if syncHealth.WeeklyAuditOverdue {
		if activeEvaluated > 0 {
			summary.ExpiredPricingModels = activeEvaluated
		} else if syncHealth.ModelCount > 0 {
			summary.ExpiredPricingModels = syncHealth.ModelCount
		}
	}

	sort.SliceStable(anomalies, func(i, j int) bool {
		pi := pricingAnomalySeverityRank(anomalies[i].Severity)
		pj := pricingAnomalySeverityRank(anomalies[j].Severity)
		if pi != pj {
			return pi < pj
		}
		if anomalies[i].ChannelID != anomalies[j].ChannelID {
			return anomalies[i].ChannelID < anomalies[j].ChannelID
		}
		return anomalies[i].Model < anomalies[j].Model
	})

	return &PricingHealthResponse{
		Summary:      summary,
		SyncHealth:   syncHealth,
		Anomalies:    anomalies,
		PriceChanges: priceChanges,
		CheckedAt:    time.Now().UTC().Format(time.RFC3339),
	}, nil
}

func inspectChannelPricingHealth(
	ch *service.Channel,
	billingService *service.BillingService,
	summary *PricingHealthSummary,
	anomalies *[]PricingHealthAnomaly,
) {
	if ch == nil {
		return
	}

	seen := make(map[string]struct{})
	wildcardPrefixes := make(map[string][]string) // platform -> lowercase prefixes

	// 收集渠道自定义的账号统计成本规则，用于识别真实采购倒挂
	type costRef struct {
		in  *float64
		out *float64
	}
	accountCostRules := make(map[string]costRef)
	for _, rule := range ch.AccountStatsPricingRules {
		for _, p := range rule.Pricing {
			platform := normalizePlatformName(p.Platform)
			for _, m := range p.Models {
				norm := strings.ToLower(strings.TrimSpace(m))
				if norm == "" || strings.HasSuffix(norm, "*") {
					continue
				}
				accountCostRules[platform+"::"+norm] = costRef{in: p.InputPrice, out: p.OutputPrice}
			}
		}
	}

	if ch.Status != service.StatusActive {
		for _, p := range ch.ModelPricing {
			platform := normalizePlatformName(p.Platform)
			for _, m := range p.Models {
				model := strings.TrimSpace(m)
				if model == "" {
					continue
				}
				key := platform + "::" + strings.ToLower(model)
				if _, ok := seen[key]; ok {
					continue
				}
				seen[key] = struct{}{}
				summary.DiscoveredModels++
				summary.DisabledModels++
				*anomalies = append(*anomalies, PricingHealthAnomaly{
					Model:       model,
					ChannelID:   ch.ID,
					ChannelName: ch.Name,
					Platform:    platform,
					IssueType:   "disabled_channel",
					Severity:    "info",
					Detail:      "channel is disabled; traffic routing paused",
				})
			}
		}
		return
	}

	// 1. 检查渠道显式配置的 ModelPricing
	for i := range ch.ModelPricing {
		p := &ch.ModelPricing[i]
		platform := normalizePlatformName(p.Platform)
		for _, rawModel := range p.Models {
			model := strings.TrimSpace(rawModel)
			if model == "" {
				continue
			}
			lower := strings.ToLower(model)
			isWildcard := strings.HasSuffix(lower, "*")
			if isWildcard {
				wildcardPrefixes[platform] = append(wildcardPrefixes[platform], strings.TrimSuffix(lower, "*"))
			}
			key := platform + "::" + lower
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			summary.DiscoveredModels++

			// 非 Token 计费模式校验
			if p.BillingMode == service.BillingModePerRequest || p.BillingMode == service.BillingModeImage || p.BillingMode == service.BillingModeVideo {
				hasPrice := (p.PerRequestPrice != nil && isFinitePositive(*p.PerRequestPrice)) || len(p.Intervals) > 0
				if !hasPrice {
					summary.InvalidPricingModels++
					*anomalies = append(*anomalies, PricingHealthAnomaly{
						Model:       model,
						ChannelID:   ch.ID,
						ChannelName: ch.Name,
						Platform:    platform,
						IssueType:   "invalid_pricing",
						Severity:    "P0",
						Detail:      fmt.Sprintf("%s billing mode is missing positive price or tiers", p.BillingMode),
					})
				} else {
					summary.HealthyModels++
				}
				continue
			}

			// Token 计费模式校验
			inPrice, outPrice, hasExplicitTokenRate := extractChannelTokenRates(p)
			if hasExplicitTokenRate {
				if !isFiniteNonNegativeFloat(inPrice) || !isFiniteNonNegativeFloat(outPrice) {
					summary.InvalidPricingModels++
					*anomalies = append(*anomalies, PricingHealthAnomaly{
						Model:       model,
						ChannelID:   ch.ID,
						ChannelName: ch.Name,
						Platform:    platform,
						IssueType:   "invalid_pricing",
						Severity:    "P0",
						Detail:      "channel pricing contains negative or non-finite rate",
					})
					continue
				}
				if inPrice == 0 && outPrice == 0 {
					summary.InvalidPricingModels++
					*anomalies = append(*anomalies, PricingHealthAnomaly{
						Model:              model,
						ChannelID:          ch.ID,
						ChannelName:        ch.Name,
						Platform:           platform,
						IssueType:          "invalid_pricing",
						Severity:           "P1",
						Detail:             "both input and output rates are 0 (verify whether intended as free)",
						ChannelInputPrice:  floatPtr(inPrice),
						ChannelOutputPrice: floatPtr(outPrice),
					})
					continue
				}
			} else if !isWildcard {
				// 规则未显式填单价，校验全局目录是否存在兜底定价
				if billingService == nil {
					summary.MissingPricingModels++
					*anomalies = append(*anomalies, PricingHealthAnomaly{
						Model:       model,
						ChannelID:   ch.ID,
						ChannelName: ch.Name,
						Platform:    platform,
						IssueType:   "missing_pricing",
						Severity:    "P0",
						Detail:      "no channel override price and billing catalog unavailable",
					})
					continue
				}
				catalogPricing, err := billingService.GetModelPricing(model)
				if err != nil || catalogPricing == nil || (catalogPricing.InputPricePerToken <= 0 && catalogPricing.OutputPricePerToken <= 0) {
					summary.MissingPricingModels++
					*anomalies = append(*anomalies, PricingHealthAnomaly{
						Model:       model,
						ChannelID:   ch.ID,
						ChannelName: ch.Name,
						Platform:    platform,
						IssueType:   "missing_pricing",
						Severity:    "P0",
						Detail:      "no channel override price and model missing from global pricing catalog",
					})
					continue
				}
				inPrice = catalogPricing.InputPricePerToken
				outPrice = catalogPricing.OutputPricePerToken
			}

			// 成本倒挂检查（仅针对非通配符模型）
			if !isWildcard {
				if ref, hasRule := accountCostRules[key]; hasRule {
					inverted, refIn, refOut := isRateInvertedAgainstPtrs(inPrice, outPrice, ref.in, ref.out)
					if inverted {
						summary.CostInvertedModels++
						*anomalies = append(*anomalies, PricingHealthAnomaly{
							Model:                model,
							ChannelID:            ch.ID,
							ChannelName:          ch.Name,
							Platform:             platform,
							IssueType:            "cost_inverted",
							Severity:             "P0",
							Detail:               "channel billing rate is lower than configured account stats cost rule",
							ReferenceSource:      "account_stats_rule",
							ChannelInputPrice:    floatPtr(inPrice),
							ChannelOutputPrice:   floatPtr(outPrice),
							ReferenceInputPrice:  refIn,
							ReferenceOutputPrice: refOut,
						})
						continue
					}
				} else if hasExplicitTokenRate && billingService != nil {
					if catalogPricing, err := billingService.GetModelPricing(model); err == nil && catalogPricing != nil {
						catIn := catalogPricing.InputPricePerToken
						catOut := catalogPricing.OutputPricePerToken
						if (catIn > 0 && inPrice+1e-15 < catIn) || (catOut > 0 && outPrice+1e-15 < catOut) {
							summary.CostInvertedModels++
							*anomalies = append(*anomalies, PricingHealthAnomaly{
								Model:                model,
								ChannelID:            ch.ID,
								ChannelName:          ch.Name,
								Platform:             platform,
								IssueType:            "cost_inverted",
								Severity:             "P1",
								Detail:               "channel custom rate is lower than standard catalog reference price",
								ReferenceSource:      "catalog_standard",
								ChannelInputPrice:    floatPtr(inPrice),
								ChannelOutputPrice:   floatPtr(outPrice),
								ReferenceInputPrice:  floatPtr(catIn),
								ReferenceOutputPrice: floatPtr(catOut),
							})
							continue
						}
					}
				}
			}

			summary.HealthyModels++
		}
	}

	// 2. 检查 ModelMapping 目标模型是否缺少有效定价
	for platformKey, mapping := range ch.ModelMapping {
		platform := normalizePlatformName(platformKey)
		for _, targetRaw := range mapping {
			target := strings.TrimSpace(targetRaw)
			if target == "" || strings.HasSuffix(target, "*") {
				continue
			}
			lower := strings.ToLower(target)
			key := platform + "::" + lower
			if _, ok := seen[key]; ok {
				continue
			}
			if coveredByWildcard(lower, wildcardPrefixes[platform]) {
				continue
			}
			seen[key] = struct{}{}
			summary.DiscoveredModels++

			if billingService == nil {
				summary.MissingPricingModels++
				*anomalies = append(*anomalies, PricingHealthAnomaly{
					Model:       target,
					ChannelID:   ch.ID,
					ChannelName: ch.Name,
					Platform:    platform,
					IssueType:   "missing_pricing",
					Severity:    "P0",
					Detail:      "mapped target model has no channel pricing and billing service unavailable",
				})
				continue
			}
			catalogPricing, err := billingService.GetModelPricing(target)
			if err != nil || catalogPricing == nil || (catalogPricing.InputPricePerToken <= 0 && catalogPricing.OutputPricePerToken <= 0) {
				summary.MissingPricingModels++
				*anomalies = append(*anomalies, PricingHealthAnomaly{
					Model:       target,
					ChannelID:   ch.ID,
					ChannelName: ch.Name,
					Platform:    platform,
					IssueType:   "missing_pricing",
					Severity:    "P0",
					Detail:      "mapped target model has no channel pricing and is absent from global pricing catalog",
				})
				continue
			}
			summary.HealthyModels++
		}
	}
}

func extractChannelTokenRates(p *service.ChannelModelPricing) (inRate, outRate float64, explicit bool) {
	if p == nil {
		return 0, 0, false
	}
	if p.InputPrice != nil || p.OutputPrice != nil {
		if p.InputPrice != nil {
			inRate = *p.InputPrice
		}
		if p.OutputPrice != nil {
			outRate = *p.OutputPrice
		}
		return inRate, outRate, true
	}
	for _, iv := range p.Intervals {
		if iv.InputPrice != nil || iv.OutputPrice != nil {
			if iv.InputPrice != nil {
				inRate = *iv.InputPrice
			}
			if iv.OutputPrice != nil {
				outRate = *iv.OutputPrice
			}
			return inRate, outRate, true
		}
	}
	return 0, 0, false
}

func isRateInvertedAgainstPtrs(inPrice, outPrice float64, refIn, refOut *float64) (bool, *float64, *float64) {
	const eps = 1e-15
	inverted := false
	if refIn != nil && *refIn > 0 && inPrice+eps < *refIn {
		inverted = true
	}
	if refOut != nil && *refOut > 0 && outPrice+eps < *refOut {
		inverted = true
	}
	return inverted, refIn, refOut
}

func coveredByWildcard(lowerModel string, prefixes []string) bool {
	for _, prefix := range prefixes {
		if strings.HasPrefix(lowerModel, prefix) {
			return true
		}
	}
	return false
}

func normalizePlatformName(platform string) string {
	p := strings.ToLower(strings.TrimSpace(platform))
	if p == "" {
		return service.PlatformAnthropic
	}
	return p
}

func pricingAnomalySeverityRank(sev string) int {
	switch sev {
	case "P0":
		return 0
	case "P1":
		return 1
	default:
		return 2
	}
}

func isFinitePositive(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0) && v > 0
}

func isFiniteNonNegativeFloat(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0) && v >= 0
}

func floatPtr(v float64) *float64 {
	x := v
	return &x
}

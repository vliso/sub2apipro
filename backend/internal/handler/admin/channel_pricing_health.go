package admin

import (
	"context"
	"fmt"
	"math"
	"slices"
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
	IssueType            string   `json:"issue_type"` // missing_pricing | unverified_pricing | below_catalog_price | cost_inverted | invalid_pricing | disabled_channel | price_increased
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
	BelowCatalogModels   int `json:"below_catalog_models"`
	UnverifiedModels     int `json:"unverified_models"`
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

	if !h.auditSyncRunning.CompareAndSwap(false, true) {
		response.ErrorFrom(c, infraerrors.TooManyRequests(
			"PRICING_AUDIT_IN_PROGRESS",
			"pricing audit sync is already running",
		))
		return
	}
	defer h.auditSyncRunning.Store(false)

	nowNano := time.Now().UnixNano()
	if lastNano := h.auditSyncLastAt.Load(); lastNano > 0 && time.Duration(nowNano-lastNano) < pricingAuditSyncCooldown {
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

	auditResult, err := h.pricingService.RunManualAuditSync()
	if err != nil {
		response.ErrorFrom(c, infraerrors.ServiceUnavailable("PRICING_AUDIT_SYNC_FAILED", fmt.Sprintf("pricing audit sync failed: %v", err)))
		return
	}
	h.auditSyncLastAt.Store(time.Now().UnixNano())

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

	catalogCache := make(map[string]*service.ModelPricing)
	lookupCatalog := func(model string) *service.ModelPricing {
		if h.billingService == nil {
			return nil
		}
		norm := strings.ToLower(strings.TrimSpace(model))
		if cached, ok := catalogCache[norm]; ok {
			return cached
		}
		if !h.billingService.HasIdentifiedPositiveTokenPricing(model) {
			catalogCache[norm] = nil
			return nil
		}
		p, _ := h.billingService.GetModelPricing(model)
		catalogCache[norm] = p
		return p
	}
	identifiedCache := make(map[string]bool)
	hasIdentifiedCatalog := func(model string) bool {
		norm := strings.ToLower(strings.TrimSpace(model))
		if cached, ok := identifiedCache[norm]; ok {
			return cached
		}
		matched := false
		if h.pricingService != nil {
			if p := h.pricingService.GetIdentifiedModelPricing(model); p != nil {
				if p.InputCostPerToken > 0 || p.OutputCostPerToken > 0 ||
					p.InputCostPerImageToken > 0 || p.OutputCostPerImageToken > 0 ||
					p.OutputCostPerImage > 0 {
					matched = true
				}
			}
		}
		if !matched && h.billingService != nil {
			matched = h.billingService.HasIdentifiedPositiveTokenPricing(model)
		}
		identifiedCache[norm] = matched
		return matched
	}

	for i := range channels {
		ch := &channels[i]
		inspectChannelPricingHealthWithIdentifiedLookup(ch, h.billingService != nil || h.pricingService != nil, lookupCatalog, hasIdentifiedCatalog, &summary, &anomalies)
	}

	// 汇总最近一次核价记录到的价格变动
	priceChanges := make([]service.PricingPriceChange, 0, len(syncHealth.LastAuditPriceChanges))
	for _, change := range syncHealth.LastAuditPriceChanges {
		priceChanges = append(priceChanges, change)
		if change.Direction == "increased" {
			summary.PriceIncreasedModels++
			oldIn, newIn := change.OldInputPrice, change.NewInputPrice
			oldOut, newOut := change.OldOutputPrice, change.NewOutputPrice
			detail := fmt.Sprintf("catalog rate increased: input %.6g -> %.6g, output %.6g -> %.6g", oldIn, newIn, oldOut, newOut)
			if len(change.RateChanges) > 0 {
				fields := make([]string, 0, len(change.RateChanges))
				for _, rate := range change.RateChanges {
					fields = append(fields, fmt.Sprintf("%s %.6g -> %.6g", rate.Field, rate.Old, rate.New))
				}
				detail = "catalog rate increased: " + strings.Join(fields, ", ")
			}
			anomalies = append(anomalies, PricingHealthAnomaly{
				Model:                change.Model,
				IssueType:            "price_increased",
				Severity:             "P1",
				Detail:               detail,
				ReferenceSource:      "audit_diff",
				ChannelInputPrice:    &newIn,
				ChannelOutputPrice:   &newOut,
				ReferenceInputPrice:  &oldIn,
				ReferenceOutputPrice: &oldOut,
			})
		}
	}

	// 若未配置渠道模型，仍以目录模型数作为已发现基数；否则已发现模型 = 渠道覆盖模型数
	activeEvaluated := summary.DiscoveredModels - summary.DisabledModels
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
	lookupCatalog := func(model string) *service.ModelPricing {
		if billingService == nil {
			return nil
		}
		p, _ := billingService.GetModelPricing(model)
		return p
	}
	inspectChannelPricingHealthWithLookup(ch, billingService != nil, lookupCatalog, summary, anomalies)
}

func inspectChannelPricingHealthWithLookup(
	ch *service.Channel,
	hasBillingService bool,
	lookupCatalog func(model string) *service.ModelPricing,
	summary *PricingHealthSummary,
	anomalies *[]PricingHealthAnomaly,
) {
	inspectChannelPricingHealthWithIdentifiedLookup(ch, hasBillingService, lookupCatalog, nil, summary, anomalies)
}

func inspectChannelPricingHealthWithIdentifiedLookup(
	ch *service.Channel,
	hasBillingService bool,
	lookupCatalog func(model string) *service.ModelPricing,
	hasIdentifiedCatalog func(model string) bool,
	summary *PricingHealthSummary,
	anomalies *[]PricingHealthAnomaly,
) {
	if ch == nil {
		return
	}

	seen := make(map[string]struct{})
	wildcardPrefixes := make(map[string][]string) // platform -> lowercase prefixes

	accountCostRules := make(map[string]costRef)
	for _, rule := range ch.AccountStatsPricingRules {
		for _, p := range rule.Pricing {
			platform := normalizePlatformName(p.Platform)
			for _, m := range p.Models {
				norm := strings.ToLower(strings.TrimSpace(m))
				if norm == "" || strings.HasSuffix(norm, "*") {
					continue
				}
				key := platform + "::" + norm
				if _, exists := accountCostRules[key]; !exists && (p.InputPrice != nil || p.OutputPrice != nil) {
					accountCostRules[key] = costRef{in: p.InputPrice, out: p.OutputPrice}
				}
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
			key := platform + "::" + lower
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			summary.DiscoveredModels++

			ref, hasRule := accountCostRules[key]
			issue := checkPricingCard(p, model, isWildcard, lookupCatalog, ref, hasRule)
			switch issue.IssueType {
			case "":
				summary.HealthyModels++
				if isWildcard {
					wildcardPrefixes[platform] = append(wildcardPrefixes[platform], strings.TrimSuffix(lower, "*"))
				}
				continue
			case "missing_pricing":
				summary.MissingPricingModels++
			case "invalid_pricing":
				summary.InvalidPricingModels++
			case "unverified_pricing":
				summary.UnverifiedModels++
			case "cost_inverted":
				summary.CostInvertedModels++
			case "below_catalog_price":
				summary.BelowCatalogModels++
			}
			issue.Model, issue.Platform = model, platform
			issue.ChannelID, issue.ChannelName = ch.ID, ch.Name
			*anomalies = append(*anomalies, issue)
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

			if !hasBillingService {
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
			var hasCatalogPricing bool
			if hasIdentifiedCatalog != nil {
				hasCatalogPricing = hasIdentifiedCatalog(target)
			} else {
				catalogPricing := lookupCatalog(target)
				hasCatalogPricing = catalogPricing != nil &&
					(catalogPricing.InputPricePerToken > 0 || catalogPricing.OutputPricePerToken > 0 || catalogPricing.ImageInputPricePerToken > 0 || catalogPricing.ImageOutputPricePerToken > 0)
			}
			if !hasCatalogPricing {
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

type costRef struct {
	in, out *float64
}

func validRequestRates(p *service.ChannelModelPricing) bool {
	if p.PerRequestPrice != nil && !isFinitePositive(*p.PerRequestPrice) {
		return false
	}
	for _, tier := range p.Intervals {
		price := tier.PerRequestPrice
		if price == nil {
			price = p.PerRequestPrice
		}
		if price == nil || !isFinitePositive(*price) {
			return false
		}
	}
	return p.PerRequestPrice != nil || len(p.Intervals) > 0
}

func checkPricingCard(p *service.ChannelModelPricing, model string, wildcard bool, lookupCatalog func(model string) *service.ModelPricing, ref costRef, hasRule bool) PricingHealthAnomaly {
	if err := service.ValidateIntervals(p.Intervals, p.BillingMode); err != nil {
		return PricingHealthAnomaly{IssueType: "invalid_pricing", Severity: "P0", Detail: err.Error()}
	}
	switch p.BillingMode {
	case service.BillingModePerRequest, service.BillingModeImage, service.BillingModeVideo:
		if !validRequestRates(p) {
			return PricingHealthAnomaly{IssueType: "invalid_pricing", Severity: "P0", Detail: fmt.Sprintf("%s billing mode is missing a positive default or tier price", p.BillingMode)}
		}
		return PricingHealthAnomaly{}
	}
	var catalog *service.ModelPricing
	if !wildcard && lookupCatalog != nil {
		catalog = lookupCatalog(model)
	}
	if !hasRule && catalog != nil {
		ref = costRef{&catalog.InputPricePerToken, &catalog.OutputPricePerToken}
	}
	resolver := &service.ModelPricingResolver{}
	resolved := resolver.ResolveChannelTokenRates(p, catalog)
	if resolved == nil {
		return PricingHealthAnomaly{IssueType: "missing_pricing", Severity: "P0", Detail: "pricing card is nil"}
	}
	// Prices are constant over (min, max]. Include gaps between tiers.
	probes := []int{1}
	for _, iv := range resolved.Intervals {
		if iv.MinTokens < math.MaxInt {
			probes = append(probes, iv.MinTokens+1)
		}
		if iv.MaxTokens != nil && *iv.MaxTokens < math.MaxInt {
			probes = append(probes, *iv.MaxTokens+1)
		}
	}
	var warning PricingHealthAnomaly
	slices.Sort(probes)
	for _, tokens := range slices.Compact(probes) {
		rate := resolver.GetIntervalPricing(resolved, tokens)
		if rate == nil {
			if wildcard {
				return PricingHealthAnomaly{IssueType: "unverified_pricing", Severity: "P1", Detail: "wildcard depends on concrete model pricing; verify mapped models individually"}
			}
			return PricingHealthAnomaly{IssueType: "missing_pricing", Severity: "P0", Detail: fmt.Sprintf("no channel or catalog rate for %d context tokens", tokens)}
		}
		in, out := rate.InputPricePerToken, rate.OutputPricePerToken
		imgIn, imgOut := rate.ImageInputPricePerToken, rate.ImageOutputPricePerToken
		if !isFiniteNonNegativeFloat(in) || !isFiniteNonNegativeFloat(out) ||
			!isFiniteNonNegativeFloat(imgIn) || !isFiniteNonNegativeFloat(imgOut) ||
			!isFiniteNonNegativeFloat(rate.CacheCreationPricePerToken) ||
			!isFiniteNonNegativeFloat(rate.CacheCreation5mPrice) ||
			!isFiniteNonNegativeFloat(rate.CacheCreation1hPrice) ||
			!isFiniteNonNegativeFloat(rate.CacheReadPricePerToken) {
			return PricingHealthAnomaly{IssueType: "invalid_pricing", Severity: "P0", Detail: fmt.Sprintf("invalid token rate at %d context tokens", tokens)}
		}
		if in == 0 && out == 0 && imgIn == 0 && imgOut == 0 {
			return PricingHealthAnomaly{IssueType: "invalid_pricing", Severity: "P1", Detail: fmt.Sprintf("all token rates are zero at %d context tokens; verify intentional free pricing", tokens)}
		}
		// Missing or invalid tiers take precedence over comparison warnings.
		if warning.IssueType == "" && ref.exceeds(in, out) {
			warning = PricingHealthAnomaly{
				IssueType: "below_catalog_price", Severity: "P1", ReferenceSource: "catalog_standard",
				Detail:            fmt.Sprintf("channel rate below catalog reference at %d context tokens", tokens),
				ChannelInputPrice: floatPtr(in), ChannelOutputPrice: floatPtr(out),
				ReferenceInputPrice: ref.in, ReferenceOutputPrice: ref.out,
			}
			if hasRule {
				warning.IssueType, warning.Severity, warning.ReferenceSource = "cost_inverted", "P0", "account_stats_rule"
				warning.Detail = fmt.Sprintf("channel rate below configured account stats rate at %d context tokens", tokens)
			}
		}
	}
	return warning
}

func (ref costRef) exceeds(inPrice, outPrice float64) bool {
	const eps = 1e-15
	return (ref.in != nil && *ref.in > 0 && inPrice+eps < *ref.in) ||
		(ref.out != nil && *ref.out > 0 && outPrice+eps < *ref.out)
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

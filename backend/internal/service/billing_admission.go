package service

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/gin-gonic/gin"
)

// BillingAdmissionAction 定义出站前计费准入的四种规范决策（对齐任务 02 B3）。
type BillingAdmissionAction string

const (
	BillingAdmissionPaidAllow       BillingAdmissionAction = "paid_allow"
	BillingAdmissionAuthorizedAllow BillingAdmissionAction = "authorized_allow"
	BillingAdmissionReject          BillingAdmissionAction = "reject"
	BillingAdmissionReroute         BillingAdmissionAction = "reroute"
)

// 稳定准入原因码（不泄露采购价与内部路由策略）。
const (
	BillingAdmissionReasonOK                 = "ok"
	BillingAdmissionReasonModelNotPriced     = "model_not_priced"
	BillingAdmissionReasonBillingUnavailable = "billing_unavailable"
	BillingAdmissionReasonInvalidPricing     = "invalid_pricing"
	BillingAdmissionReasonCostInverted       = "cost_inverted"
)

// BillingAdmissionInput 出站前计费准入决策输入。
type BillingAdmissionInput struct {
	Model                      string
	GroupID                    *int64
	Group                      *Group
	RateMultiplier             float64
	AuthorizedFree             bool
	ActiveSubscription         bool
	UpstreamInputCostPerToken  *float64
	UpstreamOutputCostPerToken *float64
	MinMarginRatio             float64 // 目标毛利率 g，要求 0 <= g < 1
}

// BillingAdmissionDecision 出站前计费准入决策结果。
type BillingAdmissionDecision struct {
	Action        BillingAdmissionAction
	ReasonCode    string
	HTTPStatus    int
	ClientMessage string
	PricingSource string
	Detail        string
}

// BillingAdmissionService 共享出站前计费准入决策组件。
type BillingAdmissionService struct {
	billingService *BillingService
	resolver       *ModelPricingResolver
}

// NewBillingAdmissionService 创建出站前计费准入决策服务。
func NewBillingAdmissionService(billingService *BillingService, resolver *ModelPricingResolver) *BillingAdmissionService {
	return &BillingAdmissionService{
		billingService: billingService,
		resolver:       resolver,
	}
}

// EvaluateTokenAdmission 在真实出站前校验最终出站模型是否具备有效、可计算且未倒挂的定价依据。
func (s *BillingAdmissionService) EvaluateTokenAdmission(ctx context.Context, in BillingAdmissionInput) BillingAdmissionDecision {
	model := strings.TrimSpace(in.Model)
	if model == "" {
		return BillingAdmissionDecision{
			Action:        BillingAdmissionReject,
			ReasonCode:    BillingAdmissionReasonModelNotPriced,
			HTTPStatus:    http.StatusBadRequest,
			ClientMessage: "model is required for billing admission",
			Detail:        "empty model",
		}
	}
	if s == nil || s.billingService == nil {
		return BillingAdmissionDecision{
			Action:        BillingAdmissionReject,
			ReasonCode:    BillingAdmissionReasonBillingUnavailable,
			HTTPStatus:    http.StatusServiceUnavailable,
			ClientMessage: "billing pricing service is temporarily unavailable",
			Detail:        "billing service is nil",
		}
	}

	groupID := in.GroupID
	if groupID == nil && in.Group != nil && in.Group.ID > 0 {
		gid := in.Group.ID
		groupID = &gid
	}

	var resolved *ResolvedPricing
	if s.resolver != nil {
		resolved = s.resolver.Resolve(ctx, PricingInput{
			Model:   model,
			GroupID: groupID,
			Group:   in.Group,
		})
	} else {
		p, err := s.billingService.GetModelPricing(model)
		if err == nil && p != nil {
			resolved = &ResolvedPricing{
				Mode:        BillingModeToken,
				BasePricing: p,
				Source:      PricingSourceLiteLLM,
			}
		} else {
			resolved = &ResolvedPricing{
				Mode:   BillingModeToken,
				Source: PricingSourceFallback,
			}
		}
	}

	// 非 Token 模式（按次 / 图片 / 视频）校验有效非负单价或分层（兼容 commit 3e243aeda 的显式 $0 免费分层，仍拒收 NaN/Inf/<0/空价分层）
	if resolved != nil && (resolved.Mode == BillingModePerRequest || resolved.Mode == BillingModeImage || resolved.Mode == BillingModeVideo) {
		if hasValidRequestModePricing(resolved, in.AuthorizedFree || in.ActiveSubscription) {
			if in.AuthorizedFree || in.ActiveSubscription {
				return BillingAdmissionDecision{
					Action:        BillingAdmissionAuthorizedAllow,
					ReasonCode:    BillingAdmissionReasonOK,
					HTTPStatus:    http.StatusOK,
					PricingSource: resolved.Source,
				}
			}
			return BillingAdmissionDecision{
				Action:        BillingAdmissionPaidAllow,
				ReasonCode:    BillingAdmissionReasonOK,
				HTTPStatus:    http.StatusOK,
				PricingSource: resolved.Source,
			}
		}
		reasonCode := BillingAdmissionReasonModelNotPriced
		if resolved.DefaultPerRequestPrice != 0 || len(resolved.RequestTiers) > 0 {
			reasonCode = BillingAdmissionReasonInvalidPricing
		}
		return BillingAdmissionDecision{
			Action:        BillingAdmissionReject,
			ReasonCode:    reasonCode,
			HTTPStatus:    http.StatusBadRequest,
			ClientMessage: fmt.Sprintf("model %q has invalid or missing request pricing (reason: %s)", model, reasonCode),
			PricingSource: resolved.Source,
			Detail:        "non-token mode missing valid finite positive price/tiers",
		}
	}

	// 若全局目录为空且无分组/渠道独立价卡，则判定为计费目录不可用 (503)
	if (resolved == nil || (resolved.Source != PricingSourceGroup && resolved.Source != PricingSourceChannel)) &&
		s.billingService.pricingService != nil && s.billingService.pricingService.modelCount() == 0 {
		return BillingAdmissionDecision{
			Action:        BillingAdmissionReject,
			ReasonCode:    BillingAdmissionReasonBillingUnavailable,
			HTTPStatus:    http.StatusServiceUnavailable,
			ClientMessage: "billing pricing catalog is temporarily unavailable",
			PricingSource: PricingSourceFallback,
			Detail:        "pricing catalog is empty",
		}
	}

	// 提取有效输入/输出单价（校验所有区间的 NaN/Inf/负数/意外全零，防止多区间首段绕过）
	inRate, outRate, hasPricing, invalidDetail := extractAndValidateTokenRates(resolved, in.AuthorizedFree || in.ActiveSubscription)
	if invalidDetail != "" {
		return BillingAdmissionDecision{
			Action:        BillingAdmissionReject,
			ReasonCode:    BillingAdmissionReasonInvalidPricing,
			HTTPStatus:    http.StatusBadRequest,
			ClientMessage: fmt.Sprintf("model %q has invalid pricing configuration", model),
			PricingSource: pricingSourceOf(resolved),
			Detail:        invalidDetail,
		}
	}
	if !hasPricing {
		return BillingAdmissionDecision{
			Action:        BillingAdmissionReject,
			ReasonCode:    BillingAdmissionReasonModelNotPriced,
			HTTPStatus:    http.StatusBadRequest,
			ClientMessage: fmt.Sprintf("model %q is not priced for billing (reason: %s)", model, BillingAdmissionReasonModelNotPriced),
			PricingSource: pricingSourceOf(resolved),
			Detail:        "no effective token pricing found",
		}
	}

	if !isFiniteNonNegative(inRate) || !isFiniteNonNegative(outRate) {
		return BillingAdmissionDecision{
			Action:        BillingAdmissionReject,
			ReasonCode:    BillingAdmissionReasonInvalidPricing,
			HTTPStatus:    http.StatusBadRequest,
			ClientMessage: fmt.Sprintf("model %q has invalid pricing configuration", model),
			PricingSource: pricingSourceOf(resolved),
			Detail:        fmt.Sprintf("non-finite or negative rates: in=%v out=%v", inRate, outRate),
		}
	}

	if inRate == 0 && outRate == 0 {
		if in.AuthorizedFree || in.ActiveSubscription {
			return BillingAdmissionDecision{
				Action:        BillingAdmissionAuthorizedAllow,
				ReasonCode:    BillingAdmissionReasonOK,
				HTTPStatus:    http.StatusOK,
				PricingSource: pricingSourceOf(resolved),
			}
		}
		return BillingAdmissionDecision{
			Action:        BillingAdmissionReject,
			ReasonCode:    BillingAdmissionReasonInvalidPricing,
			HTTPStatus:    http.StatusBadRequest,
			ClientMessage: fmt.Sprintf("model %q has zero pricing without free authorization", model),
			PricingSource: pricingSourceOf(resolved),
			Detail:        "unexpected zero input and output rate",
		}
	}

	// 若提供供应侧采购成本上界与目标毛利率，校验折后不倒挂：effective * (1 - g) >= cost
	if math.IsNaN(in.MinMarginRatio) || math.IsInf(in.MinMarginRatio, 0) || in.MinMarginRatio < 0 || in.MinMarginRatio >= 1 {
		return BillingAdmissionDecision{
			Action:        BillingAdmissionReject,
			ReasonCode:    BillingAdmissionReasonInvalidPricing,
			HTTPStatus:    http.StatusBadRequest,
			ClientMessage: "invalid margin policy configuration",
			Detail:        fmt.Sprintf("invalid min_margin_ratio=%v", in.MinMarginRatio),
		}
	}
	if math.IsNaN(in.RateMultiplier) || math.IsInf(in.RateMultiplier, 0) || in.RateMultiplier < 0 {
		return BillingAdmissionDecision{
			Action:        BillingAdmissionReject,
			ReasonCode:    BillingAdmissionReasonInvalidPricing,
			HTTPStatus:    http.StatusBadRequest,
			ClientMessage: "invalid rate multiplier configuration",
			Detail:        fmt.Sprintf("invalid rate_multiplier=%v", in.RateMultiplier),
		}
	}
	mult := in.RateMultiplier
	if mult == 0 && (in.Group == nil || in.Group.RateMultiplier > 0) {
		mult = 1.0
	}
	if !in.AuthorizedFree && !in.ActiveSubscription {
		if in.UpstreamInputCostPerToken != nil {
			cost := *in.UpstreamInputCostPerToken
			if !isFiniteNonNegative(cost) || inRate*mult*(1-in.MinMarginRatio)+1e-15 < cost {
				return BillingAdmissionDecision{
					Action:        BillingAdmissionReject,
					ReasonCode:    BillingAdmissionReasonCostInverted,
					HTTPStatus:    http.StatusBadRequest,
					ClientMessage: fmt.Sprintf("model %q is temporarily unavailable due to pricing policy", model),
					PricingSource: pricingSourceOf(resolved),
					Detail:        fmt.Sprintf("input cost inverted: effective=%.10f margin=%.4f cost=%.10f", inRate*mult, in.MinMarginRatio, cost),
				}
			}
		}
		if in.UpstreamOutputCostPerToken != nil {
			cost := *in.UpstreamOutputCostPerToken
			if !isFiniteNonNegative(cost) || outRate*mult*(1-in.MinMarginRatio)+1e-15 < cost {
				return BillingAdmissionDecision{
					Action:        BillingAdmissionReject,
					ReasonCode:    BillingAdmissionReasonCostInverted,
					HTTPStatus:    http.StatusBadRequest,
					ClientMessage: fmt.Sprintf("model %q is temporarily unavailable due to pricing policy", model),
					PricingSource: pricingSourceOf(resolved),
					Detail:        fmt.Sprintf("output cost inverted: effective=%.10f margin=%.4f cost=%.10f", outRate*mult, in.MinMarginRatio, cost),
				}
			}
		}
	}

	if in.AuthorizedFree || in.ActiveSubscription {
		return BillingAdmissionDecision{
			Action:        BillingAdmissionAuthorizedAllow,
			ReasonCode:    BillingAdmissionReasonOK,
			HTTPStatus:    http.StatusOK,
			PricingSource: pricingSourceOf(resolved),
		}
	}
	return BillingAdmissionDecision{
		Action:        BillingAdmissionPaidAllow,
		ReasonCode:    BillingAdmissionReasonOK,
		HTTPStatus:    http.StatusOK,
		PricingSource: pricingSourceOf(resolved),
	}
}

func hasValidRequestModePricing(resolved *ResolvedPricing, allowZero bool) bool {
	if resolved == nil || !isFiniteNonNegative(resolved.DefaultPerRequestPrice) {
		return false
	}
	hasPositive := isFinitePositive(resolved.DefaultPerRequestPrice)
	hasExplicitZero := false
	for _, tier := range resolved.RequestTiers {
		if tier.PerRequestPrice != nil {
			if !isFiniteNonNegative(*tier.PerRequestPrice) {
				return false
			}
			if *tier.PerRequestPrice > 0 {
				hasPositive = true
			} else {
				hasExplicitZero = true
			}
		} else if !isFinitePositive(resolved.DefaultPerRequestPrice) {
			return false
		}
	}
	return hasPositive || (hasExplicitZero && allowZero)
}

func extractAndValidateTokenRates(resolved *ResolvedPricing, allowZero bool) (inRate, outRate float64, ok bool, invalidDetail string) {
	if resolved == nil {
		return 0, 0, false, ""
	}
	baseIn, baseOut := 0.0, 0.0
	if resolved.BasePricing != nil {
		baseIn = resolved.BasePricing.InputPricePerToken
		baseOut = resolved.BasePricing.OutputPricePerToken
		if !isFiniteNonNegative(baseIn) || !isFiniteNonNegative(baseOut) {
			return 0, 0, false, fmt.Sprintf("base pricing has non-finite or negative rate: in=%v out=%v", baseIn, baseOut)
		}
	}
	if len(resolved.Intervals) > 0 {
		foundAny := false
		minIn, minOut := math.Inf(1), math.Inf(1)
		for idx, iv := range resolved.Intervals {
			if iv.InputMultiplier != nil && !isFiniteNonNegative(*iv.InputMultiplier) {
				return 0, 0, false, fmt.Sprintf("interval[%d] has non-finite or negative input_multiplier=%v", idx, *iv.InputMultiplier)
			}
			if iv.OutputMultiplier != nil && !isFiniteNonNegative(*iv.OutputMultiplier) {
				return 0, 0, false, fmt.Sprintf("interval[%d] has non-finite or negative output_multiplier=%v", idx, *iv.OutputMultiplier)
			}
			if iv.InputPrice == nil && iv.OutputPrice == nil && resolved.BasePricing == nil {
				continue
			}
			ivIn := baseIn
			if iv.InputPrice != nil {
				ivIn = *iv.InputPrice
			} else if iv.InputMultiplier != nil {
				ivIn = baseIn * *iv.InputMultiplier
			}
			ivOut := baseOut
			if iv.OutputPrice != nil {
				ivOut = *iv.OutputPrice
			} else if iv.OutputMultiplier != nil {
				ivOut = baseOut * *iv.OutputMultiplier
			}
			if !isFiniteNonNegative(ivIn) || !isFiniteNonNegative(ivOut) {
				return 0, 0, false, fmt.Sprintf("interval[%d] has non-finite or negative rate: in=%v out=%v", idx, ivIn, ivOut)
			}
			if !allowZero && ivIn == 0 && ivOut == 0 {
				return 0, 0, false, fmt.Sprintf("interval[%d] has zero input and output rate without free authorization", idx)
			}
			if !foundAny || ivIn < minIn {
				minIn = ivIn
			}
			if !foundAny || ivOut < minOut {
				minOut = ivOut
			}
			foundAny = true
		}
		if foundAny {
			if resolved.BasePricing != nil && FindMatchingInterval(resolved.Intervals, 0) == nil {
				if !allowZero && baseIn == 0 && baseOut == 0 {
					return 0, 0, false, "base fallback tier has zero input and output rate without free authorization"
				}
				if baseIn < minIn {
					minIn = baseIn
				}
				if baseOut < minOut {
					minOut = baseOut
				}
			}
			return minIn, minOut, true, ""
		}
	}
	if resolved.BasePricing != nil {
		return baseIn, baseOut, true, ""
	}
	return 0, 0, false, ""
}

func isFinitePositive(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0) && v > 0
}

func isFiniteNonNegative(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0) && v >= 0
}

func pricingSourceOf(resolved *ResolvedPricing) string {
	if resolved == nil {
		return ""
	}
	return resolved.Source
}

func (s *AntigravityGatewayService) checkAntigravityBillingAdmission(ctx context.Context, mappedModel string) (int, string, string, bool) {
	if s == nil || s.billingAdmission == nil {
		return http.StatusOK, "", "", true
	}
	group := ollamaCloudBillingGroupFromContext(ctx)
	var groupID *int64
	rateMultiplier := 1.0
	isSub := false
	if group != nil {
		gid := group.ID
		groupID = &gid
		if group.RateMultiplier >= 0 {
			rateMultiplier = group.RateMultiplier
		}
		isSub = group.IsSubscriptionType()
	}

	decision := s.billingAdmission.EvaluateTokenAdmission(ctx, BillingAdmissionInput{
		Model:              mappedModel,
		GroupID:            groupID,
		Group:              group,
		RateMultiplier:     rateMultiplier,
		ActiveSubscription: isSub,
	})
	if decision.Action == BillingAdmissionPaidAllow || decision.Action == BillingAdmissionAuthorizedAllow {
		return http.StatusOK, "", "", true
	}

	logger.LegacyPrintf("service.antigravity", "[BillingAdmission][REJECT] model=%s reason=%s source=%s detail=%s",
		mappedModel, decision.ReasonCode, decision.PricingSource, decision.Detail)

	status := decision.HTTPStatus
	if status == 0 {
		status = http.StatusBadRequest
	}
	errType := "invalid_request_error"
	if status == http.StatusServiceUnavailable {
		errType = "api_error"
	}
	msg := decision.ClientMessage
	if msg == "" {
		msg = fmt.Sprintf("model %q is not priced for billing (reason: %s)", mappedModel, decision.ReasonCode)
	}
	return status, errType, msg, false
}

// enforceAntigravityBillingAdmission 在反重力最终出站前执行定价准入守卫；
// 拒绝时写出 400 (model_not_priced) 或 503 (billing_unavailable)，确保上游 HTTP 调用次数为 0。
func (s *AntigravityGatewayService) enforceAntigravityBillingAdmission(ctx context.Context, c *gin.Context, mappedModel string) error {
	status, errType, msg, allowed := s.checkAntigravityBillingAdmission(ctx, mappedModel)
	if allowed {
		return nil
	}
	return s.writeAntigravityCompatError(c, status, errType, msg)
}

func (s *AntigravityGatewayService) enforceAntigravityClaudeBillingAdmission(ctx context.Context, c *gin.Context, mappedModel string) error {
	status, errType, msg, allowed := s.checkAntigravityBillingAdmission(ctx, mappedModel)
	if allowed {
		return nil
	}
	return s.writeClaudeError(c, status, errType, msg)
}

func (s *AntigravityGatewayService) enforceAntigravityGeminiBillingAdmission(ctx context.Context, c *gin.Context, mappedModel string) error {
	status, _, msg, allowed := s.checkAntigravityBillingAdmission(ctx, mappedModel)
	if allowed {
		return nil
	}
	return s.writeGoogleError(c, status, msg)
}

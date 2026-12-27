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

	// 非 Token 模式（按次 / 图片 / 视频）校验有效正单价或分层
	if resolved != nil && (resolved.Mode == BillingModePerRequest || resolved.Mode == BillingModeImage || resolved.Mode == BillingModeVideo) {
		if resolved.DefaultPerRequestPrice > 0 || len(resolved.RequestTiers) > 0 {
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
		return BillingAdmissionDecision{
			Action:        BillingAdmissionReject,
			ReasonCode:    BillingAdmissionReasonModelNotPriced,
			HTTPStatus:    http.StatusBadRequest,
			ClientMessage: fmt.Sprintf("model %q is not priced for billing (reason: %s)", model, BillingAdmissionReasonModelNotPriced),
			PricingSource: resolved.Source,
			Detail:        "non-token mode missing price/tiers",
		}
	}

	// 若全局目录为空且无分组/渠道独立价卡，则判定为计费目录不可用 (503)
	if (resolved == nil || (resolved.Source != PricingSourceGroup && resolved.Source != PricingSourceChannel)) &&
		s.billingService.pricingService != nil && s.billingService.pricingService.GetSyncHealth().ModelCount == 0 {
		return BillingAdmissionDecision{
			Action:        BillingAdmissionReject,
			ReasonCode:    BillingAdmissionReasonBillingUnavailable,
			HTTPStatus:    http.StatusServiceUnavailable,
			ClientMessage: "billing pricing catalog is temporarily unavailable",
			PricingSource: PricingSourceFallback,
			Detail:        "pricing catalog is empty",
		}
	}

	// 提取有效输入/输出单价（校验 NaN/Inf/负数/意外全零）
	inRate, outRate, hasPricing := extractEffectiveTokenRates(resolved)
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
	mult := in.RateMultiplier
	if mult <= 0 {
		mult = 1.0
	}
	if in.MinMarginRatio < 0 || in.MinMarginRatio >= 1 {
		return BillingAdmissionDecision{
			Action:        BillingAdmissionReject,
			ReasonCode:    BillingAdmissionReasonInvalidPricing,
			HTTPStatus:    http.StatusBadRequest,
			ClientMessage: "invalid margin policy configuration",
			Detail:        fmt.Sprintf("invalid min_margin_ratio=%v", in.MinMarginRatio),
		}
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

func extractEffectiveTokenRates(resolved *ResolvedPricing) (inRate, outRate float64, ok bool) {
	if resolved == nil {
		return 0, 0, false
	}
	if len(resolved.Intervals) > 0 {
		for _, iv := range resolved.Intervals {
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
	}
	if resolved.BasePricing != nil {
		return resolved.BasePricing.InputPricePerToken, resolved.BasePricing.OutputPricePerToken, true
	}
	return 0, 0, false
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

// enforceAntigravityBillingAdmission 在反重力最终出站前执行定价准入守卫；
// 拒绝时写出 400 (model_not_priced) 或 503 (billing_unavailable)，确保上游 HTTP 调用次数为 0。
func (s *AntigravityGatewayService) enforceAntigravityBillingAdmission(ctx context.Context, c *gin.Context, mappedModel string) error {
	if s == nil || s.billingAdmission == nil {
		return nil
	}
	group := ollamaCloudBillingGroupFromContext(ctx)
	var groupID *int64
	rateMultiplier := 1.0
	isSub := false
	if group != nil {
		gid := group.ID
		groupID = &gid
		if group.RateMultiplier > 0 {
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
		return nil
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
	return s.writeAntigravityCompatError(c, status, errType, msg)
}

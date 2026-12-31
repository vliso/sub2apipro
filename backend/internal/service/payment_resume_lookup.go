package service

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

const publicOrderReconcileCooldown = 3 * time.Second

func (s *PaymentService) allowPublicOrderUpstreamReconcile(orderID int64, now time.Time) bool {
	s.publicReconcileMu.Lock()
	defer s.publicReconcileMu.Unlock()
	if s.publicReconcileCooldown == nil {
		s.publicReconcileCooldown = make(map[int64]time.Time)
	}
	if len(s.publicReconcileCooldown) > 1024 {
		for id, until := range s.publicReconcileCooldown {
			if !now.Before(until) {
				delete(s.publicReconcileCooldown, id)
			}
		}
	}
	if until, ok := s.publicReconcileCooldown[orderID]; ok && now.Before(until) {
		return false
	}
	s.publicReconcileCooldown[orderID] = now.Add(publicOrderReconcileCooldown)
	return true
}

func (s *PaymentService) GetPublicOrderByResumeToken(ctx context.Context, token string) (*dbent.PaymentOrder, error) {
	claims, err := s.paymentResume().ParseToken(strings.TrimSpace(token))
	if err != nil {
		return nil, err
	}

	order, err := s.entClient.PaymentOrder.Get(ctx, claims.OrderID)
	if err != nil {
		if dbent.IsNotFound(err) {
			return nil, infraerrors.NotFound("NOT_FOUND", "order not found")
		}
		return nil, fmt.Errorf("get order by resume token: %w", err)
	}
	if claims.UserID > 0 && order.UserID != claims.UserID {
		return nil, invalidResumeTokenMatchError()
	}
	snapshot := psOrderProviderSnapshot(order)
	orderProviderInstanceID := strings.TrimSpace(psStringValue(order.ProviderInstanceID))
	orderProviderKey := strings.TrimSpace(psStringValue(order.ProviderKey))
	if snapshot != nil {
		if snapshot.ProviderInstanceID != "" {
			orderProviderInstanceID = snapshot.ProviderInstanceID
		}
		if snapshot.ProviderKey != "" {
			orderProviderKey = snapshot.ProviderKey
		}
	}
	if claims.ProviderInstanceID != "" && orderProviderInstanceID != claims.ProviderInstanceID {
		return nil, invalidResumeTokenMatchError()
	}
	if claims.ProviderKey != "" && !strings.EqualFold(orderProviderKey, claims.ProviderKey) {
		return nil, invalidResumeTokenMatchError()
	}
	if claims.PaymentType != "" && NormalizeVisibleMethod(order.PaymentType) != NormalizeVisibleMethod(claims.PaymentType) {
		return nil, invalidResumeTokenMatchError()
	}
	if order.Status == OrderStatusPending || order.Status == OrderStatusExpired {
		// 单飞合并同单并发查单 + 短冷却限流，防止单枚 resume_token 同步放大上游网关 QueryOrder 调用。
		key := strconv.FormatInt(order.ID, 10)
		resAny, _, _ := s.publicReconcileSF.Do(key, func() (any, error) {
			if !s.allowPublicOrderUpstreamReconcile(order.ID, time.Now()) {
				return "", nil
			}
			return s.reconcilePaid(ctx, order), nil
		})
		if result, ok := resAny.(string); ok && (result == checkPaidResultAlreadyPaid || result == checkPaidResultPaidUnfulfilled) {
			order, err = s.entClient.PaymentOrder.Get(ctx, order.ID)
			if err != nil {
				return nil, fmt.Errorf("reload order by resume token: %w", err)
			}
		}
	}

	return order, nil
}

func invalidResumeTokenMatchError() error {
	return infraerrors.BadRequest("INVALID_RESUME_TOKEN", "resume token does not match the payment order")
}

func (s *PaymentService) ParseWeChatPaymentResumeToken(token string) (*WeChatPaymentResumeClaims, error) {
	return s.paymentResume().ParseWeChatPaymentResumeToken(strings.TrimSpace(token))
}

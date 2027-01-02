package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/paymentauditlog"
	"github.com/Wei-Shaw/sub2api/ent/paymentorder"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/servertiming"
)

// --- Cancel & Expire ---

// Cancel rate limit configuration constants.
const (
	rateLimitUnitDay               = "day"
	rateLimitUnitMinute            = "minute"
	rateLimitUnitHour              = "hour"
	rateLimitModeFixed             = "fixed"
	checkPaidResultAlreadyPaid     = "already_paid"
	checkPaidResultPaidUnfulfilled = "paid_unfulfilled"
	checkPaidResultCancelled       = "cancelled"
	// checkPaidResultQueryFailed means the upstream status is unknown: the
	// order may already be paid, so expiry must not close it yet.
	checkPaidResultQueryFailed = "query_failed"

	pendingPaymentReconcileLimit = 20
	pendingPaymentCursorKey      = "payment_pending_reconcile_cursor"
	expireTimedOutBatchLimit     = 50
	expireSingleOrderTimeout     = 4 * time.Second
	expiredPaymentCursorKey      = "payment_expired_sweep_cursor"

	// paymentExpiryQueryRetryWindow bounds how long the expiry job keeps a
	// timed-out order pending while the upstream status query keeps failing.
	// After it the order expires anyway; a late success webhook still
	// recovers it.
	paymentExpiryQueryRetryWindow = time.Hour
)

type checkPaidOptions struct {
	cancelIfUnpaid bool
}

func (s *PaymentService) checkCancelRateLimit(ctx context.Context, userID int64, cfg *PaymentConfig) error {
	if !cfg.CancelRateLimitEnabled || cfg.CancelRateLimitMax <= 0 {
		return nil
	}
	windowStart := cancelRateLimitWindowStart(cfg)
	operator := fmt.Sprintf("user:%d", userID)
	count, err := s.entClient.PaymentAuditLog.Query().
		Where(
			paymentauditlog.ActionEQ("ORDER_CANCELLED"),
			paymentauditlog.OperatorEQ(operator),
			paymentauditlog.CreatedAtGTE(windowStart),
		).Count(ctx)
	if err != nil {
		slog.Error("check cancel rate limit failed", "userID", userID, "error", err)
		return nil // fail open
	}
	if count >= cfg.CancelRateLimitMax {
		return infraerrors.TooManyRequests("CANCEL_RATE_LIMITED", "cancel rate limited").
			WithMetadata(map[string]string{
				"max":    strconv.Itoa(cfg.CancelRateLimitMax),
				"window": strconv.Itoa(cfg.CancelRateLimitWindow),
				"unit":   cfg.CancelRateLimitUnit,
			})
	}
	return nil
}

func cancelRateLimitWindowStart(cfg *PaymentConfig) time.Time {
	now := time.Now()
	w := cfg.CancelRateLimitWindow
	if w <= 0 {
		w = 1
	}
	unit := cfg.CancelRateLimitUnit
	if unit == "" {
		unit = rateLimitUnitDay
	}
	if cfg.CancelRateLimitMode == rateLimitModeFixed {
		switch unit {
		case rateLimitUnitMinute:
			t := now.Truncate(time.Minute)
			return t.Add(-time.Duration(w-1) * time.Minute)
		case rateLimitUnitDay:
			y, m, d := now.Date()
			t := time.Date(y, m, d, 0, 0, 0, 0, now.Location())
			return t.AddDate(0, 0, -(w - 1))
		default: // hour
			t := now.Truncate(time.Hour)
			return t.Add(-time.Duration(w-1) * time.Hour)
		}
	}
	// rolling window
	switch unit {
	case rateLimitUnitMinute:
		return now.Add(-time.Duration(w) * time.Minute)
	case rateLimitUnitDay:
		return now.AddDate(0, 0, -w)
	default: // hour
		return now.Add(-time.Duration(w) * time.Hour)
	}
}

func orderReadError(err error) error {
	if dbent.IsNotFound(err) {
		return infraerrors.NotFound("NOT_FOUND", "order not found")
	}
	return fmt.Errorf("read order: %w", err)
}

func (s *PaymentService) CancelOrder(ctx context.Context, orderID, userID int64) (string, error) {
	o, err := s.entClient.PaymentOrder.Get(ctx, orderID)
	if err != nil {
		return "", orderReadError(err)
	}
	if o.UserID != userID {
		return "", infraerrors.Forbidden("FORBIDDEN", "no permission for this order")
	}
	if o.Status != OrderStatusPending {
		return "", infraerrors.BadRequest("INVALID_STATUS", "order cannot be cancelled in current status")
	}
	return s.cancelCore(ctx, o, OrderStatusCancelled, fmt.Sprintf("user:%d", userID), "user cancelled order")
}

func (s *PaymentService) AdminCancelOrder(ctx context.Context, orderID int64) (string, error) {
	o, err := s.entClient.PaymentOrder.Get(ctx, orderID)
	if err != nil {
		return "", orderReadError(err)
	}
	if o.Status != OrderStatusPending {
		return "", infraerrors.BadRequest("INVALID_STATUS", "order cannot be cancelled in current status")
	}
	return s.cancelCore(ctx, o, OrderStatusCancelled, "admin", "admin cancelled order")
}

// A webhook or another cancellation can finish while the provider request runs.
func (s *PaymentService) cancellationOutcome(ctx context.Context, id int64, fallback error) (string, error) {
	latest, err := s.entClient.PaymentOrder.Get(ctx, id)
	if err != nil {
		return "", orderReadError(err)
	}
	switch latest.Status {
	case OrderStatusPaid, OrderStatusRecharging, OrderStatusCompleted:
		return checkPaidResultAlreadyPaid, nil
	case OrderStatusCancelled:
		return checkPaidResultCancelled, nil
	}
	return "", fallback
}

func (s *PaymentService) cancelCore(ctx context.Context, o *dbent.PaymentOrder, fs, op, ad string) (string, error) {
	if o.PaymentTradeNo != "" || o.PaymentType != "" {
		switch s.checkPaid(ctx, o) {
		case checkPaidResultAlreadyPaid, checkPaidResultPaidUnfulfilled:
			return checkPaidResultAlreadyPaid, nil
		case checkPaidResultQueryFailed:
			if fs == OrderStatusExpired && time.Since(o.ExpiresAt) < paymentExpiryQueryRetryWindow {
				return checkPaidResultQueryFailed, nil
			}
			if fs == OrderStatusExpired {
				slog.WarnContext(ctx, "expiring order after payment verification retry window", "orderID", o.ID)
				ad = "order expired after verification retry window; reconciliation required"
			}
			if fs == OrderStatusCancelled {
				return s.cancellationOutcome(ctx, o.ID, infraerrors.ServiceUnavailable(
					"PAYMENT_STATUS_UNCONFIRMED",
					"unable to confirm payment status with provider, please retry cancellation later",
				))
			}
		}
	}
	c, err := s.entClient.PaymentOrder.Update().Where(paymentorder.IDEQ(o.ID), paymentorder.StatusEQ(OrderStatusPending)).SetStatus(fs).Save(ctx)
	if err != nil {
		return "", fmt.Errorf("update order status: %w", err)
	}
	if c == 0 {
		if fs == OrderStatusExpired {
			// A concurrent notification/cancellation already advanced the order.
			return "", nil
		}
		return s.cancellationOutcome(ctx, o.ID, infraerrors.Conflict("ORDER_STATUS_CHANGED", "order status has already changed"))
	}
	auditAction := "ORDER_CANCELLED"
	if fs == OrderStatusExpired {
		auditAction = "ORDER_EXPIRED"
	}
	s.writeAuditLog(ctx, o.ID, auditAction, op, map[string]any{"detail": ad})
	return checkPaidResultCancelled, nil
}

func (s *PaymentService) checkPaid(ctx context.Context, o *dbent.PaymentOrder) string {
	return s.checkPaidWithOptions(ctx, o, checkPaidOptions{cancelIfUnpaid: true})
}

func (s *PaymentService) reconcilePaid(ctx context.Context, o *dbent.PaymentOrder) string {
	return s.checkPaidWithOptions(ctx, o, checkPaidOptions{})
}

func (s *PaymentService) checkPaidWithOptions(ctx context.Context, o *dbent.PaymentOrder, opts checkPaidOptions) string {
	prov, err := s.getOrderProvider(ctx, o)
	if err != nil || prov == nil {
		return checkPaidResultQueryFailed
	}
	queryRef := paymentOrderQueryReference(o, prov)
	if queryRef == "" {
		return checkPaidResultQueryFailed
	}
	finishProviderCall := servertiming.ObserveDependency(ctx, "payment")
	resp, err := prov.QueryOrder(ctx, queryRef)
	finishProviderCall()
	if err != nil {
		if errors.Is(err, payment.ErrOrderNotFound) {
			// 上游明确确认从未创建该订单（常见于弹窗模式未打开收银台），可直接放行取消/过期。
			return ""
		}
		slog.Warn("query upstream failed", "orderID", o.ID, "error", err)
		return checkPaidResultQueryFailed
	}
	if resp == nil {
		return checkPaidResultQueryFailed
	}
	if resp.Status == payment.ProviderStatusPaid {
		if !isValidProviderAmount(resp.Amount) {
			s.writeAuditLog(ctx, o.ID, "PAYMENT_INVALID_AMOUNT", prov.ProviderKey(), map[string]any{
				"expected": o.PayAmount,
				"paid":     resp.Amount,
				"tradeNo":  resp.TradeNo,
				"queryRef": queryRef,
			})
			slog.Warn("query upstream returned invalid paid amount", "orderID", o.ID, "queryRef", queryRef, "paid", resp.Amount)
			retriedResp, retryOK := requeryPaidOrderOnce(ctx, prov, queryRef)
			if !retryOK {
				return checkPaidResultQueryFailed
			}
			resp = retriedResp
		}
		return s.handlePaidQueryOrderResponse(ctx, o, prov, queryRef, resp)
	}
	switch resp.Status {
	case payment.ProviderStatusFailed, payment.ProviderStatusRefunded:
		// These are terminal states. Closing again may return an already-closed error.
		return ""
	case payment.ProviderStatusPending:
	default:
		return checkPaidResultQueryFailed
	}
	if !opts.cancelIfUnpaid {
		return ""
	}
	if cp, ok := prov.(payment.CancelableProvider); ok {
		finishProviderCall := servertiming.ObserveDependency(ctx, "payment")
		closeErr := cp.CancelPayment(ctx, queryRef)
		finishProviderCall()
		if closeErr != nil {
			slog.WarnContext(ctx, "payment close unconfirmed", "event", "payment_close_unconfirmed", "orderID", o.ID, "provider", prov.ProviderKey(), "error", closeErr)
			// 关单失败时二次核对上游状态：若用户恰在关单瞬间完成支付，立即走履约返回 already_paid；
			// 若上游确认订单不存在或已关闭，允许本地继续完成取消。
			recheck, qErr := prov.QueryOrder(ctx, queryRef)
			if errors.Is(qErr, payment.ErrOrderNotFound) {
				return ""
			}
			if qErr == nil && recheck != nil {
				switch recheck.Status {
				case payment.ProviderStatusPaid:
					if isValidProviderAmount(recheck.Amount) {
						return s.handlePaidQueryOrderResponse(ctx, o, prov, queryRef, recheck)
					}
				case payment.ProviderStatusFailed, payment.ProviderStatusRefunded:
					return ""
				}
			}
			return checkPaidResultQueryFailed
		}
	}
	return ""
}

func (s *PaymentService) handlePaidQueryOrderResponse(ctx context.Context, o *dbent.PaymentOrder, prov payment.Provider, queryRef string, resp *payment.QueryOrderResponse) string {
	notificationTradeNo := o.PaymentTradeNo
	if upstreamTradeNo := strings.TrimSpace(resp.TradeNo); paymentOrderShouldPersistUpstreamTradeNo(queryRef, upstreamTradeNo, notificationTradeNo) {
		if _, updateErr := s.entClient.PaymentOrder.Update().
			Where(paymentorder.IDEQ(o.ID)).
			SetPaymentTradeNo(upstreamTradeNo).
			Save(ctx); updateErr != nil {
			slog.Error("persist upstream trade no during checkPaid failed", "orderID", o.ID, "tradeNo", upstreamTradeNo, "error", updateErr)
		} else {
			o.PaymentTradeNo = upstreamTradeNo
		}
		notificationTradeNo = upstreamTradeNo
	}
	if err := s.HandlePaymentNotification(ctx, &payment.PaymentNotification{TradeNo: notificationTradeNo, OrderID: o.OutTradeNo, Amount: resp.Amount, Status: payment.ProviderStatusSuccess, Metadata: resp.Metadata}, prov.ProviderKey()); err != nil {
		slog.Error("fulfillment failed during checkPaid", "orderID", o.ID, "error", err)
		return checkPaidResultPaidUnfulfilled
	}
	if !isSupportedPaymentOrderType(o.OrderType) {
		return checkPaidResultPaidUnfulfilled
	}
	return checkPaidResultAlreadyPaid
}

func requeryPaidOrderOnce(ctx context.Context, prov payment.Provider, queryRef string) (*payment.QueryOrderResponse, bool) {
	if prov == nil || strings.TrimSpace(queryRef) == "" {
		return nil, false
	}
	finishProviderCall := servertiming.ObserveDependency(ctx, "payment")
	resp, err := prov.QueryOrder(ctx, queryRef)
	finishProviderCall()
	if err != nil {
		slog.Warn("query upstream retry failed", "queryRef", queryRef, "error", err)
		return nil, false
	}
	if resp == nil || resp.Status != payment.ProviderStatusPaid || !isValidProviderAmount(resp.Amount) {
		return nil, false
	}
	return resp, true
}

func paymentOrderQueryReference(order *dbent.PaymentOrder, prov payment.Provider) string {
	if order == nil {
		return ""
	}

	providerKey := ""
	if prov != nil {
		providerKey = strings.TrimSpace(prov.ProviderKey())
	}
	if providerKey == "" {
		if snapshot := psOrderProviderSnapshot(order); snapshot != nil {
			providerKey = strings.TrimSpace(snapshot.ProviderKey)
		}
	}
	if providerKey == "" {
		providerKey = strings.TrimSpace(psStringValue(order.ProviderKey))
	}
	if providerKey == "" {
		providerKey = strings.TrimSpace(order.PaymentType)
	}

	switch payment.GetBasePaymentType(providerKey) {
	case payment.TypeAlipay, payment.TypeEasyPay, payment.TypeEasyPayV2, payment.TypeWxpay:
		return strings.TrimSpace(order.OutTradeNo)
	default:
		if tradeNo := strings.TrimSpace(order.PaymentTradeNo); tradeNo != "" {
			return tradeNo
		}
		return strings.TrimSpace(order.OutTradeNo)
	}
}

func paymentOrderShouldPersistUpstreamTradeNo(queryRef, upstreamTradeNo, currentTradeNo string) bool {
	upstreamTradeNo = strings.TrimSpace(upstreamTradeNo)
	if upstreamTradeNo == "" {
		return false
	}
	if strings.EqualFold(upstreamTradeNo, strings.TrimSpace(currentTradeNo)) {
		return false
	}
	if strings.EqualFold(upstreamTradeNo, strings.TrimSpace(queryRef)) {
		return false
	}
	return true
}

// VerifyOrderByOutTradeNo actively queries the upstream provider to check
// if a payment was made, and processes it if so. This handles the case where
// the provider's notify callback was missed (e.g. EasyPay popup mode).
func (s *PaymentService) VerifyOrderByOutTradeNo(ctx context.Context, outTradeNo string, userID int64) (*dbent.PaymentOrder, error) {
	outTradeNo, err := normalizeOrderLookupOutTradeNo(outTradeNo)
	if err != nil {
		return nil, err
	}
	o, err := s.entClient.PaymentOrder.Query().
		Where(paymentorder.OutTradeNo(outTradeNo)).
		Only(ctx)
	if err != nil {
		return nil, orderReadError(err)
	}
	if o.UserID != userID {
		return nil, infraerrors.Forbidden("FORBIDDEN", "no permission for this order")
	}
	// Verify orders that are still pending, recently expired, or recently cancelled
	if o.Status == OrderStatusPending || o.Status == OrderStatusExpired || o.Status == OrderStatusCancelled {
		result := s.reconcilePaid(ctx, o)
		if result == checkPaidResultAlreadyPaid || result == checkPaidResultPaidUnfulfilled {
			// Reload order to get updated status
			o, err = s.entClient.PaymentOrder.Get(ctx, o.ID)
			if err != nil {
				return nil, fmt.Errorf("reload order: %w", err)
			}
		}
	}
	return o, nil
}

// The leader can change between ticks. Freeze the creation cutoff at the start
// of each sweep and seek by immutable ID, including orders with tied timestamps.
type pendingPaymentCursor struct {
	Through time.Time
	ID      int64
}

func (s *PaymentService) loadPendingPaymentCursor(ctx context.Context) (pendingPaymentCursor, error) {
	if s.configService == nil || s.configService.settingRepo == nil {
		return s.reconcileCursor, nil
	}
	raw, err := s.configService.settingRepo.GetValue(ctx, pendingPaymentCursorKey)
	if err != nil && !errors.Is(err, ErrSettingNotFound) {
		return pendingPaymentCursor{}, fmt.Errorf("load pending payment cursor: %w", err)
	}
	var cursor pendingPaymentCursor
	if raw != "" && json.Unmarshal([]byte(raw), &cursor) != nil {
		slog.Warn("invalid pending payment cursor, restarting reconciliation")
		return pendingPaymentCursor{}, nil
	}
	return cursor, nil
}

func (s *PaymentService) savePendingPaymentCursor(ctx context.Context, cursor pendingPaymentCursor) error {
	if s.configService == nil || s.configService.settingRepo == nil {
		s.reconcileCursor = cursor
		return nil
	}
	raw, err := json.Marshal(cursor)
	if err != nil {
		return err
	}
	// Preserve attempted work even if a slow provider exhausted the query budget.
	saveCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
	defer cancel()
	if err := s.configService.settingRepo.Set(saveCtx, pendingPaymentCursorKey, string(raw)); err != nil {
		return fmt.Errorf("save pending payment cursor: %w", err)
	}
	return nil
}

// ReconcilePendingPaymentOrders actively checks recent pending Alipay and WeChat
// orders so missed provider notifications do not wait until order expiry to fulfill.
func (s *PaymentService) ReconcilePendingPaymentOrders(ctx context.Context) (int, error) {
	if !s.reconcileMu.TryLock() {
		return 0, nil
	}
	defer s.reconcileMu.Unlock()
	cursor, err := s.loadPendingPaymentCursor(ctx)
	if err != nil {
		return 0, err
	}
	now := time.Now()
	base := s.entClient.PaymentOrder.Query().
		Where(
			paymentorder.StatusEQ(OrderStatusPending),
			paymentorder.ExpiresAtGT(now),
			paymentorder.Or(
				paymentorder.PaymentTypeEQ(payment.TypeWxpay),
				paymentorder.PaymentTypeHasPrefix(payment.TypeWxpay+"_"),
				paymentorder.ProviderKeyEQ(payment.TypeWxpay),
				paymentorder.ProviderKeyHasPrefix(payment.TypeWxpay+"_"),
				paymentorder.PaymentTypeEQ(payment.TypeAlipay),
				paymentorder.PaymentTypeHasPrefix(payment.TypeAlipay+"_"),
				paymentorder.ProviderKeyEQ(payment.TypeAlipay),
				paymentorder.ProviderKeyHasPrefix(payment.TypeAlipay+"_"),
			),
		).
		Order(dbent.Asc(paymentorder.FieldID)).
		Limit(pendingPaymentReconcileLimit + 1)
	q := base.Clone()
	through := now
	if cursor.ID != 0 {
		through = cursor.Through
		q.Where(paymentorder.IDGT(cursor.ID))
	}
	orders, err := q.Where(paymentorder.CreatedAtLTE(through)).All(ctx)
	if err == nil && len(orders) == 0 && cursor.ID != 0 {
		// The unvisited tail may have completed or expired since the last tick.
		through = now
		orders, err = base.Where(paymentorder.CreatedAtLTE(through)).All(ctx)
	}
	if err != nil {
		return 0, fmt.Errorf("query pending payment orders: %w", err)
	}

	recovered, attempted := 0, 0
	for _, order := range orders[:min(len(orders), pendingPaymentReconcileLimit)] {
		if ctx.Err() != nil {
			break
		}
		if s.reconcilePaid(ctx, order) == checkPaidResultAlreadyPaid {
			recovered++
		}
		attempted++
	}
	var next pendingPaymentCursor
	if attempted < len(orders) {
		if attempted == 0 {
			return recovered, ctx.Err()
		}
		last := orders[attempted-1]
		next = pendingPaymentCursor{Through: through, ID: last.ID}
	}
	if next != cursor {
		err = s.savePendingPaymentCursor(ctx, next)
	}
	return recovered, errors.Join(ctx.Err(), err)
}

// VerifyOrderPublic returns the currently persisted public order state without
// triggering any upstream reconciliation. Signed resume-token recovery is the
// only public recovery path allowed to query upstream state.
func (s *PaymentService) VerifyOrderPublic(ctx context.Context, outTradeNo string) (*dbent.PaymentOrder, error) {
	outTradeNo, err := normalizeOrderLookupOutTradeNo(outTradeNo)
	if err != nil {
		return nil, err
	}
	o, err := s.entClient.PaymentOrder.Query().
		Where(paymentorder.OutTradeNo(outTradeNo)).
		Only(ctx)
	if err != nil {
		return nil, orderReadError(err)
	}
	return o, nil
}

func normalizeOrderLookupOutTradeNo(raw string) (string, error) {
	outTradeNo := strings.TrimSpace(raw)
	if outTradeNo == "" {
		return "", infraerrors.BadRequest("INVALID_OUT_TRADE_NO", "out_trade_no is required")
	}
	if len(outTradeNo) > 64 {
		return "", infraerrors.BadRequest("INVALID_OUT_TRADE_NO", "out_trade_no is invalid")
	}
	for _, ch := range outTradeNo {
		switch {
		case ch >= 'a' && ch <= 'z':
		case ch >= 'A' && ch <= 'Z':
		case ch >= '0' && ch <= '9':
		case ch == '_' || ch == '-':
		default:
			return "", infraerrors.BadRequest("INVALID_OUT_TRADE_NO", "out_trade_no is invalid")
		}
	}
	return outTradeNo, nil
}

func (s *PaymentService) loadExpiredOrderCursor(ctx context.Context) (int64, error) {
	if s.configService == nil || s.configService.settingRepo == nil {
		return s.expireCursor, nil
	}
	raw, err := s.configService.settingRepo.GetValue(ctx, expiredPaymentCursorKey)
	if err != nil && !errors.Is(err, ErrSettingNotFound) {
		return 0, fmt.Errorf("load expired payment cursor: %w", err)
	}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, nil
	}
	id, parseErr := strconv.ParseInt(raw, 10, 64)
	if parseErr != nil || id < 0 {
		slog.Warn("invalid expired payment cursor, restarting expiry sweep")
		return 0, nil
	}
	return id, nil
}

func (s *PaymentService) saveExpiredOrderCursor(ctx context.Context, cursorID int64) error {
	if s.configService == nil || s.configService.settingRepo == nil {
		s.expireCursor = cursorID
		return nil
	}
	saveCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
	defer cancel()
	if err := s.configService.settingRepo.Set(saveCtx, expiredPaymentCursorKey, strconv.FormatInt(cursorID, 10)); err != nil {
		return fmt.Errorf("save expired payment cursor: %w", err)
	}
	return nil
}

func (s *PaymentService) ExpireTimedOutOrders(ctx context.Context) (int, error) {
	if !s.expireMu.TryLock() {
		return 0, nil
	}
	defer s.expireMu.Unlock()

	cursorID, err := s.loadExpiredOrderCursor(ctx)
	if err != nil {
		return 0, err
	}
	now := time.Now()
	base := s.entClient.PaymentOrder.Query().
		Where(paymentorder.StatusEQ(OrderStatusPending), paymentorder.ExpiresAtLTE(now)).
		Order(dbent.Asc(paymentorder.FieldID)).
		Limit(expireTimedOutBatchLimit + 1)

	q := base.Clone()
	if cursorID > 0 {
		q = q.Where(paymentorder.IDGT(cursorID))
	}
	orders, err := q.All(ctx)
	if err == nil && len(orders) == 0 && cursorID > 0 {
		orders, err = base.All(ctx)
	}
	if err != nil {
		return 0, fmt.Errorf("query expired: %w", err)
	}
	n := 0
	failed := 0
	attempted := 0
	var firstErr error
	limit := min(len(orders), expireTimedOutBatchLimit)
	for _, o := range orders[:limit] {
		if ctx.Err() != nil {
			break
		}
		// Bound each upstream query so a slow/broken provider cannot starve healthy orders.
		orderCtx, cancel := context.WithTimeout(ctx, expireSingleOrderTimeout)
		// Check upstream payment status before expiring — the user may have
		// paid just before timeout and the webhook hasn't arrived yet.
		outcome, cErr := s.cancelCore(orderCtx, o, OrderStatusExpired, "system", "order expired")
		cancel()
		attempted++
		if cErr != nil {
			failed++
			if firstErr == nil {
				firstErr = fmt.Errorf("order %d: %w", o.ID, cErr)
			}
			continue
		}
		if outcome == checkPaidResultAlreadyPaid {
			slog.Info("order was paid during expiry", "orderID", o.ID)
			continue
		}
		if outcome == checkPaidResultQueryFailed {
			slog.Warn("upstream query failed, keeping order pending for the next expiry run", "orderID", o.ID)
			continue
		}
		if outcome == checkPaidResultCancelled {
			n++
		}
	}
	var nextCursor int64
	if attempted > 0 && attempted < len(orders) {
		nextCursor = orders[attempted-1].ID
	}
	var saveErr error
	if nextCursor != cursorID {
		saveErr = s.saveExpiredOrderCursor(ctx, nextCursor)
	}
	if failed > 0 {
		firstErr = fmt.Errorf("failed to expire %d orders: %w", failed, firstErr)
	}
	return n, errors.Join(ctx.Err(), firstErr, saveErr)
}

// getOrderProvider creates a provider using the order's original instance config.
// Falls back to registry lookup if instance ID is missing (legacy orders).
func (s *PaymentService) getOrderProvider(ctx context.Context, o *dbent.PaymentOrder) (payment.Provider, error) {
	inst, err := s.getOrderProviderInstance(ctx, o)
	if err != nil {
		return nil, fmt.Errorf("load order provider instance: %w", err)
	}
	if inst != nil {
		return s.createProviderFromInstance(ctx, inst)
	}
	if !paymentOrderAllowsRegistryFallback(o) {
		return nil, fmt.Errorf("order %d provider instance is unresolved", o.ID)
	}
	if s.registry == nil {
		return nil, fmt.Errorf("payment provider registry unavailable")
	}
	providerKey := paymentOrderFallbackProviderKey(s.registry, o)
	if providerKey == "" {
		return nil, fmt.Errorf("order %d provider fallback key is missing", o.ID)
	}
	if !s.webhookRegistryFallbackAllowed(ctx, providerKey) {
		return nil, fmt.Errorf("order %d provider fallback is ambiguous for %s", o.ID, providerKey)
	}
	s.EnsureProviders(ctx)
	return s.registry.GetProvider(o.PaymentType)
}

func paymentOrderAllowsRegistryFallback(order *dbent.PaymentOrder) bool {
	if order == nil {
		return false
	}
	if psOrderProviderSnapshot(order) != nil {
		return false
	}
	if strings.TrimSpace(psStringValue(order.ProviderInstanceID)) != "" {
		return false
	}
	if strings.TrimSpace(psStringValue(order.ProviderKey)) != "" {
		return false
	}
	return true
}

func paymentOrderFallbackProviderKey(registry *payment.Registry, order *dbent.PaymentOrder) string {
	if order == nil {
		return ""
	}
	if registry != nil {
		if key := strings.TrimSpace(registry.GetProviderKey(payment.PaymentType(order.PaymentType))); key != "" {
			return key
		}
	}
	return strings.TrimSpace(payment.GetBasePaymentType(strings.TrimSpace(order.PaymentType)))
}

func (s *PaymentService) createProviderFromInstance(ctx context.Context, inst *dbent.PaymentProviderInstance) (payment.Provider, error) {
	if inst == nil {
		return nil, fmt.Errorf("payment provider instance is missing")
	}
	if s.loadBalancer == nil {
		return nil, fmt.Errorf("payment provider configuration unavailable")
	}

	cfg, err := s.loadBalancer.GetInstanceConfig(ctx, int64(inst.ID))
	if err != nil {
		return nil, fmt.Errorf("load provider instance config: %w", err)
	}
	if inst.PaymentMode != "" {
		cfg["paymentMode"] = inst.PaymentMode
	}

	instID := strconv.FormatInt(int64(inst.ID), 10)
	prov, err := createPaymentProviderFromInstance(inst.ProviderKey, instID, cfg)
	if err != nil {
		return nil, fmt.Errorf("create provider from instance: %w", err)
	}
	return prov, nil
}

func psStringValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

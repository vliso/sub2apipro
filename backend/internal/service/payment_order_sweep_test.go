//go:build unit

package service

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/stretchr/testify/require"
)

type sweepPaymentProvider struct {
	paymentOrderLifecycleQueryProvider
	queries []string
	onQuery func()
}

func (p *sweepPaymentProvider) QueryOrder(ctx context.Context, ref string) (*payment.QueryOrderResponse, error) {
	p.queries = append(p.queries, ref)
	if p.onQuery != nil {
		p.onQuery()
	}
	return p.paymentOrderLifecycleQueryProvider.QueryOrder(ctx, ref)
}

func newPaymentSweep(t *testing.T, count int, expires time.Time) (*PaymentService, *sweepPaymentProvider, []*dbent.PaymentOrder) {
	t.Helper()
	ctx := context.Background()
	client := newPaymentOrderLifecycleTestClient(t)
	user, err := client.User.Create().SetEmail("sweep@example.com").SetPasswordHash("hash").SetUsername("sweep").Save(ctx)
	require.NoError(t, err)
	orders := make([]*dbent.PaymentOrder, count)
	created := expires.Add(-2 * time.Hour)
	for i := range orders {
		ref := fmt.Sprintf("sweep_%03d", i)
		orders[i], err = client.PaymentOrder.Create().
			SetUserID(user.ID).SetUserEmail(user.Email).SetUserName(user.Username).
			SetAmount(10).SetPayAmount(10).SetFeeRate(0).
			SetRechargeCode("recharge_" + ref).SetOutTradeNo(ref).
			SetPaymentType(payment.TypeAlipay).SetPaymentTradeNo("").
			SetOrderType(payment.OrderTypeBalance).SetStatus(OrderStatusPending).
			SetExpiresAt(expires).SetCreatedAt(created).
			SetClientIP("127.0.0.1").SetSrcHost("example.com").Save(ctx)
		require.NoError(t, err)
	}
	registry := payment.NewRegistry()
	prov := &sweepPaymentProvider{}
	prov.resp = &payment.QueryOrderResponse{Status: payment.ProviderStatusPending}
	registry.Register(prov)
	return &PaymentService{entClient: client, registry: registry, providersLoaded: true}, prov, orders
}

func TestReconcilePendingPaymentOrdersRotatesAcrossLeadersAndTiedTimestamps(t *testing.T) {
	ctx := context.Background()
	s, p, orders := newPaymentSweep(t, pendingPaymentReconcileLimit+1, time.Now().Add(time.Hour))
	s.configService = &PaymentConfigService{settingRepo: newMockSettingRepo()}
	_, err := s.ReconcilePendingPaymentOrders(ctx)
	require.NoError(t, err)
	require.Len(t, p.queries, pendingPaymentReconcileLimit)

	// Another instance wins the next election. It must visit the tail before wrapping.
	peer := &PaymentService{entClient: s.entClient, registry: s.registry, providersLoaded: true, configService: s.configService}
	_, err = peer.ReconcilePendingPaymentOrders(ctx)
	require.NoError(t, err)
	require.Len(t, p.queries, len(orders))
	for i, order := range orders {
		require.Equal(t, order.OutTradeNo, p.queries[i])
	}
	_, err = s.ReconcilePendingPaymentOrders(ctx)
	require.NoError(t, err)
	require.Len(t, p.queries, len(orders)+pendingPaymentReconcileLimit)
	require.Equal(t, orders[0].OutTradeNo, p.queries[len(orders)])
	require.Zero(t, p.cancelCalls)
}

func TestReconcilePendingPaymentOrdersResumesAfterInterruptedBatch(t *testing.T) {
	s, p, orders := newPaymentSweep(t, 3, time.Now().Add(time.Hour))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	p.onQuery = cancel
	_, err := s.ReconcilePendingPaymentOrders(ctx)
	require.ErrorIs(t, err, context.Canceled)
	require.Equal(t, []string{orders[0].OutTradeNo}, p.queries)
	p.onQuery = nil
	_, err = s.ReconcilePendingPaymentOrders(context.Background())
	require.NoError(t, err)
	require.Equal(t, []string{orders[0].OutTradeNo, orders[1].OutTradeNo, orders[2].OutTradeNo}, p.queries)
}

func TestReconcilePendingPaymentOrdersWrapsWhenUnvisitedTailDisappears(t *testing.T) {
	ctx := context.Background()
	s, p, orders := newPaymentSweep(t, pendingPaymentReconcileLimit+1, time.Now().Add(time.Hour))
	_, err := s.ReconcilePendingPaymentOrders(ctx)
	require.NoError(t, err)
	require.Len(t, p.queries, pendingPaymentReconcileLimit)
	err = orders[pendingPaymentReconcileLimit].Update().SetStatus(OrderStatusCompleted).Exec(ctx)
	require.NoError(t, err)
	p.queries = nil
	_, err = s.ReconcilePendingPaymentOrders(ctx)
	require.NoError(t, err)
	require.Len(t, p.queries, pendingPaymentReconcileLimit)
	require.Equal(t, orders[0].OutTradeNo, p.queries[0])
}

func TestExpireTimedOutOrdersReportsFailedWritesAndCountsOnlyTransitions(t *testing.T) {
	ctx := context.Background()
	s, _, _ := newPaymentSweep(t, 3, time.Now().Add(-time.Minute))
	failure := errors.New("update failed")
	calls := 0
	s.entClient.PaymentOrder.Use(func(next dbent.Mutator) dbent.Mutator {
		return dbent.MutateFunc(func(ctx context.Context, m dbent.Mutation) (dbent.Value, error) {
			calls++
			switch calls {
			case 1:
				return nil, failure
			case 2:
				return 0, nil // A concurrent notification already advanced the order.
			default:
				return next.Mutate(ctx, m)
			}
		})
	})
	expired, err := s.ExpireTimedOutOrders(ctx)
	require.ErrorIs(t, err, failure)
	require.Equal(t, 3, calls)
	require.Equal(t, 1, expired)
	logs, err := s.entClient.PaymentAuditLog.Query().All(ctx)
	require.NoError(t, err)
	require.Len(t, logs, 1)
	require.Equal(t, "ORDER_EXPIRED", logs[0].Action)
}

func TestExpireTimedOutOrdersRetriesUnavailableProviderAndInconclusiveResults(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		name  string
		setup func(*PaymentService, *sweepPaymentProvider)
	}{
		{"provider missing", func(s *PaymentService, _ *sweepPaymentProvider) { s.registry.Clear() }},
		{"nil response", func(_ *PaymentService, p *sweepPaymentProvider) { p.resp = nil }},
		{"empty status", func(_ *PaymentService, p *sweepPaymentProvider) { p.resp.Status = "" }},
		{"invalid paid amount after retry", func(_ *PaymentService, p *sweepPaymentProvider) { p.resp.Status = payment.ProviderStatusPaid }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, p, orders := newPaymentSweep(t, 1, time.Now().Add(-time.Minute))
			tc.setup(s, p)
			expired, err := s.ExpireTimedOutOrders(ctx)
			require.NoError(t, err)
			require.Zero(t, expired)
			require.Zero(t, p.cancelCalls)
			order, err := s.entClient.PaymentOrder.Get(ctx, orders[0].ID)
			require.NoError(t, err)
			require.Equal(t, OrderStatusPending, order.Status)
			// A later definitive pending result permits normal expiry.
			p.resp = &payment.QueryOrderResponse{Status: payment.ProviderStatusPending}
			s.registry.Register(p)
			expired, err = s.ExpireTimedOutOrders(ctx)
			require.NoError(t, err)
			require.Equal(t, 1, expired)
			require.Equal(t, 1, p.cancelCalls)
		})
	}
}

func TestExpireTimedOutOrdersMissingQueryReferenceHonorsRetryWindow(t *testing.T) {
	ctx := context.Background()
	s, p, orders := newPaymentSweep(t, 1, time.Now().Add(-time.Minute))
	require.NoError(t, orders[0].Update().SetOutTradeNo("").Exec(ctx))
	n, err := s.ExpireTimedOutOrders(ctx)
	require.NoError(t, err)
	require.Zero(t, n)
	require.NoError(t, orders[0].Update().SetExpiresAt(time.Now().Add(-paymentExpiryQueryRetryWindow)).Exec(ctx))
	n, err = s.ExpireTimedOutOrders(ctx)
	require.NoError(t, err)
	require.Equal(t, 1, n)
	require.Empty(t, p.queries)
	require.Zero(t, p.cancelCalls)
}

func TestCancelOrder_B01_RejectsWhenUpstreamQueryFailsAndReportsAlreadyPaidOnConcurrentRace(t *testing.T) {
	ctx := context.Background()
	s, p, orders := newPaymentSweep(t, 2, time.Now().Add(time.Hour))
	s.configService = &PaymentConfigService{settingRepo: newMockSettingRepo()}

	// 1. Upstream query failure must reject user cancellation instead of forcing CANCELLED
	p.resp = nil
	_, err := s.CancelOrder(ctx, orders[0].ID, orders[0].UserID)
	require.Error(t, err)
	require.Contains(t, err.Error(), "unable to confirm payment status")
	reloaded, getErr := s.entClient.PaymentOrder.Get(ctx, orders[0].ID)
	require.NoError(t, getErr)
	require.Equal(t, OrderStatusPending, reloaded.Status)

	// 2. Concurrent payment advancing order to COMPLETED between checkPaid and conditional UPDATE
	//    must return already_paid rather than falsely reporting cancelled.
	p.resp = &payment.QueryOrderResponse{Status: payment.ProviderStatusPending}
	p.onQuery = func() {
		_ = orders[1].Update().SetStatus(OrderStatusCompleted).Exec(ctx)
	}
	outcome, err := s.CancelOrder(ctx, orders[1].ID, orders[1].UserID)
	require.NoError(t, err)
	require.Equal(t, checkPaidResultAlreadyPaid, outcome)
}

func TestExpireTimedOutOrders_B02_RotatesCursorSoBrokenHeadDoesNotStarveTail(t *testing.T) {
	ctx := context.Background()
	s, p, orders := newPaymentSweep(t, expireTimedOutBatchLimit+2, time.Now().Add(-time.Minute))
	s.configService = &PaymentConfigService{settingRepo: newMockSettingRepo()}

	// First batch fails upstream queries (kept PENDING inside retry window); cursor must still advance!
	p.resp = nil
	expired, err := s.ExpireTimedOutOrders(ctx)
	require.NoError(t, err)
	require.Zero(t, expired)
	require.Len(t, p.queries, expireTimedOutBatchLimit)

	// Next tick visits the remaining tail orders instead of starving on the broken head batch.
	p.resp = &payment.QueryOrderResponse{Status: payment.ProviderStatusPending}
	p.queries = nil
	expired, err = s.ExpireTimedOutOrders(ctx)
	require.NoError(t, err)
	require.Equal(t, 2, expired)
	require.Equal(t, []string{orders[expireTimedOutBatchLimit].OutTradeNo, orders[expireTimedOutBatchLimit+1].OutTradeNo}, p.queries)
}

type failingCloseProvider struct {
	*sweepPaymentProvider
	onClose func()
}

func (p *failingCloseProvider) CancelPayment(context.Context, string) error {
	p.cancelCalls++
	if p.onClose != nil {
		p.onClose()
	}
	return errors.New("close unavailable")
}

func TestCancelOrderUnconfirmedClose(t *testing.T) {
	ctx := context.Background()
	s, p, orders := newPaymentSweep(t, 2, time.Now().Add(time.Hour))
	provider := &failingCloseProvider{sweepPaymentProvider: p}
	s.registry.Register(provider)
	result, err := s.CancelOrder(ctx, orders[0].ID, orders[0].UserID)
	require.Empty(t, result)
	require.Equal(t, 503, infraerrors.Code(err))
	require.Equal(t, "PAYMENT_STATUS_UNCONFIRMED", infraerrors.Reason(err))
	latest, err := s.entClient.PaymentOrder.Get(ctx, orders[0].ID)
	require.NoError(t, err)
	require.Equal(t, OrderStatusPending, latest.Status)
	provider.onClose = func() { require.NoError(t, orders[1].Update().SetStatus(OrderStatusCompleted).Exec(ctx)) }
	result, err = s.AdminCancelOrder(ctx, orders[1].ID)
	require.NoError(t, err)
	require.Equal(t, checkPaidResultAlreadyPaid, result)
	require.Equal(t, 2, p.cancelCalls)
	// A later retry sees the upstream order already closed.
	p.resp.Status = payment.ProviderStatusFailed
	result, err = s.CancelOrder(ctx, orders[0].ID, orders[0].UserID)
	require.NoError(t, err)
	require.Equal(t, checkPaidResultCancelled, result)
	require.Equal(t, 2, p.cancelCalls)
}

func TestExpireOrderUnconfirmedCloseRetryWindow(t *testing.T) {
	for _, age := range []time.Duration{time.Minute, 2 * time.Hour} {
		t.Run(age.String(), func(t *testing.T) {
			s, p, _ := newPaymentSweep(t, 1, time.Now().Add(-age))
			s.registry.Register(&failingCloseProvider{sweepPaymentProvider: p})
			n, err := s.ExpireTimedOutOrders(context.Background())
			require.NoError(t, err)
			require.Equal(t, age > paymentExpiryQueryRetryWindow, n == 1)
			require.Equal(t, 1, p.cancelCalls)
		})
	}
}

func TestPaymentOrderReadErrors(t *testing.T) {
	s, _, orders := newPaymentSweep(t, 1, time.Now().Add(time.Hour))
	o := orders[0]
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := s.CancelOrder(ctx, o.ID, o.UserID)
	require.ErrorIs(t, err, context.Canceled)
	_, err = s.AdminCancelOrder(ctx, o.ID)
	require.ErrorIs(t, err, context.Canceled)
	_, err = s.VerifyOrderByOutTradeNo(ctx, o.OutTradeNo, o.UserID)
	require.ErrorIs(t, err, context.Canceled)
	_, err = s.VerifyOrderPublic(ctx, o.OutTradeNo)
	require.ErrorIs(t, err, context.Canceled)
	_, err = s.GetOrder(ctx, o.ID, o.UserID)
	require.ErrorIs(t, err, context.Canceled)
	_, err = s.GetOrderByID(ctx, o.ID)
	require.ErrorIs(t, err, context.Canceled)
	_, err = s.validateRefundRequest(ctx, o.ID, o.UserID)
	require.ErrorIs(t, err, context.Canceled)
	_, err = s.QueryAndFinalizeRefund(ctx, o.ID)
	require.ErrorIs(t, err, context.Canceled)
	require.ErrorIs(t, s.ExecuteBalanceFulfillment(ctx, o.ID), context.Canceled)
	require.ErrorIs(t, s.ExecuteSubscriptionFulfillment(ctx, o.ID), context.Canceled)
	require.ErrorIs(t, s.RetryFulfillment(ctx, o.ID), context.Canceled)
	_, err = s.AdminCancelOrder(context.Background(), o.ID+1)
	require.Equal(t, 404, infraerrors.Code(err))
}

func TestCancelOrderSucceedsWhenUpstreamOrderNotFound(t *testing.T) {
	ctx := context.Background()
	s, p, orders := newPaymentSweep(t, 1, time.Now().Add(time.Hour))
	p.queryErr = fmt.Errorf("upstream: %w", payment.ErrOrderNotFound)

	result, err := s.CancelOrder(ctx, orders[0].ID, orders[0].UserID)
	require.NoError(t, err)
	require.Equal(t, checkPaidResultCancelled, result)
	require.Zero(t, p.cancelCalls)

	latest, err := s.entClient.PaymentOrder.Get(ctx, orders[0].ID)
	require.NoError(t, err)
	require.Equal(t, OrderStatusCancelled, latest.Status)
}

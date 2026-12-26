//go:build unit

package service

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"strconv"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func validEasyPayV2ProviderConfig(t *testing.T) map[string]string {
	t.Helper()

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	privDER, err := x509.MarshalPKCS8PrivateKey(key)
	require.NoError(t, err)
	pubDER, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	require.NoError(t, err)

	return map[string]string{
		"pid":               "10001",
		"apiBase":           "https://pay.example.com",
		"privateKey":        string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: privDER})),
		"platformPublicKey": string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pubDER})),
		"notifyUrl":         "https://merchant.example.com/api/v1/payment/webhook/easypay_v2",
		"returnUrl":         "https://merchant.example.com/payment/result",
	}
}

func TestEasyPayV2AndCoexistenceWithV1(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	client := newPaymentConfigServiceTestClient(t)
	svc := &PaymentConfigService{
		entClient:     client,
		encryptionKey: []byte("0123456789abcdef0123456789abcdef"),
	}

	v1, err := svc.CreateProviderInstance(ctx, CreateProviderInstanceRequest{
		ProviderKey:    payment.TypeEasyPay,
		Name:           "EasyPay V1 Primary",
		Config:         validEasyPayProviderConfig(t),
		SupportedTypes: []string{payment.TypeWxpay, payment.TypeAlipay},
		Enabled:        true,
		PaymentMode:    "qrcode",
		SortOrder:      0,
	})
	require.NoError(t, err)
	require.Equal(t, int64(1), int64(v1.ID))

	v2Cfg := validEasyPayV2ProviderConfig(t)
	v2Cfg["customMethods"] = `[{"type":"qqpay","upstreamType":"qqpay","displayName":"QQ 钱包"}]`
	v2, err := svc.CreateProviderInstance(ctx, CreateProviderInstanceRequest{
		ProviderKey:    payment.TypeEasyPayV2,
		Name:           "EasyPay V2 Backup",
		Config:         v2Cfg,
		SupportedTypes: []string{payment.TypeWxpay, payment.TypeAlipay, "qqpay"},
		Enabled:        true,
		PaymentMode:    "qrcode",
		SortOrder:      1,
	})
	require.NoError(t, err)
	require.Equal(t, int64(2), int64(v2.ID))

	// Both V1 and V2 coexist and MethodOptions strictly preserves provider sort_order without grouping by platform.
	limitsResp, err := svc.GetAvailableMethodLimits(ctx)
	require.NoError(t, err)
	require.Len(t, limitsResp.MethodOptions, 5)

	gotKeys := make([]string, 0, len(limitsResp.MethodOptions))
	for _, opt := range limitsResp.MethodOptions {
		gotKeys = append(gotKeys, opt.Key)
	}
	assert.Equal(t, []string{"1:wxpay", "1:alipay", "2:wxpay", "2:alipay", "2:qqpay"}, gotKeys)
	assert.Equal(t, "QQ 钱包", limitsResp.MethodOptions[4].DisplayName)

	// Reorder V2 ahead of V1 and confirm MethodOptions follows sort_order.
	zero := 0
	one := 1
	_, err = svc.UpdateProviderInstance(ctx, v2.ID, UpdateProviderInstanceRequest{SortOrder: &zero})
	require.NoError(t, err)
	_, err = svc.UpdateProviderInstance(ctx, v1.ID, UpdateProviderInstanceRequest{SortOrder: &one})
	require.NoError(t, err)

	limitsResp2, err := svc.GetAvailableMethodLimits(ctx)
	require.NoError(t, err)
	gotKeys2 := make([]string, 0, len(limitsResp2.MethodOptions))
	for _, opt := range limitsResp2.MethodOptions {
		gotKeys2 = append(gotKeys2, opt.Key)
	}
	assert.Equal(t, []string{"2:wxpay", "2:alipay", "2:qqpay", "1:wxpay", "1:alipay"}, gotKeys2)
}

func TestProviderRetirementKeepsHistoricalRefundBinding(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	client := newPaymentConfigServiceTestClient(t)
	svc := &PaymentConfigService{
		entClient:     client,
		encryptionKey: []byte("0123456789abcdef0123456789abcdef"),
	}

	p1, err := svc.CreateProviderInstance(ctx, CreateProviderInstanceRequest{
		ProviderKey:    payment.TypeEasyPay,
		Name:           "Provider 1",
		Config:         validEasyPayProviderConfig(t),
		SupportedTypes: []string{payment.TypeAlipay},
		Enabled:        true,
		SortOrder:      0,
	})
	require.NoError(t, err)
	require.Equal(t, int64(1), int64(p1.ID))

	p2, err := svc.CreateProviderInstance(ctx, CreateProviderInstanceRequest{
		ProviderKey:    payment.TypeEasyPayV2,
		Name:           "Provider 2",
		Config:         validEasyPayV2ProviderConfig(t),
		SupportedTypes: []string{payment.TypeWxpay},
		Enabled:        true,
		SortOrder:      1,
	})
	require.NoError(t, err)
	require.Equal(t, int64(2), int64(p2.ID))

	// Create a completed historical order referencing provider #2.
	user, err := client.User.Create().
		SetEmail("id-reset-test@example.com").
		SetPasswordHash("hash").
		SetUsername("id-reset-user").
		Save(ctx)
	require.NoError(t, err)

	order, err := client.PaymentOrder.Create().
		SetUserID(user.ID).
		SetUserEmail(user.Email).
		SetUserName(user.Username).
		SetAmount(10).
		SetPayAmount(10).
		SetFeeRate(0).
		SetRechargeCode("ID-RESET-ORDER-2").
		SetOutTradeNo("sub2_id_reset_order_2").
		SetPaymentType(payment.TypeWxpay).
		SetPaymentTradeNo("trade-2").
		SetOrderType(payment.OrderTypeBalance).
		SetStatus(OrderStatusCompleted).
		SetExpiresAt(time.Now().Add(time.Hour)).
		SetClientIP("127.0.0.1").
		SetSrcHost("api.example.com").
		SetProviderInstanceID(strconv.FormatInt(p2.ID, 10)).
		SetProviderKey(p2.ProviderKey).
		SetProviderSnapshot(map[string]any{"provider_instance_id": strconv.FormatInt(p2.ID, 10), "provider_key": p2.ProviderKey}).
		Save(ctx)
	require.NoError(t, err)

	// An in-progress order must keep the provider active and visible.
	require.NoError(t, client.PaymentOrder.UpdateOneID(order.ID).SetStatus(OrderStatusPending).Exec(ctx))
	require.Error(t, svc.DeleteProviderInstance(ctx, p2.ID))
	active, err := svc.ListProviderInstances(ctx)
	require.NoError(t, err)
	require.Len(t, active, 2)
	require.True(t, active[1].Enabled)
	// Older orders can carry only the immutable snapshot.
	require.NoError(t, client.PaymentOrder.UpdateOneID(order.ID).ClearProviderInstanceID().Exec(ctx))
	require.Error(t, svc.DeleteProviderInstance(ctx, p2.ID))
	require.NoError(t, client.PaymentOrder.UpdateOneID(order.ID).SetStatus(OrderStatusCompleted).Exec(ctx))

	// Retirement must keep the original provider for refunds.
	require.NoError(t, svc.DeleteProviderInstance(ctx, p2.ID))
	historical, err := client.PaymentOrder.Get(ctx, order.ID)
	require.NoError(t, err)
	ps := &PaymentService{entClient: client}
	inst, err := ps.getRefundOrderProviderInstance(ctx, historical)
	require.NoError(t, err)
	require.Equal(t, p2.ID, inst.ID)
	require.False(t, inst.Enabled)
	require.NotNil(t, inst.RetiredAt)
	enabled := true
	_, err = svc.UpdateProviderInstance(ctx, p2.ID, UpdateProviderInstanceRequest{Enabled: &enabled})
	require.Error(t, err)
	// Manual disable remains visible and reversible; retirement does not.
	disabled := false
	_, err = svc.UpdateProviderInstance(ctx, p1.ID, UpdateProviderInstanceRequest{Enabled: &disabled})
	require.NoError(t, err)
	listed, err := svc.ListProviderInstancesWithConfig(ctx)
	require.NoError(t, err)
	require.Len(t, listed, 1)
	require.Equal(t, p1.ID, listed[0].ID)
	require.False(t, listed[0].Enabled)
	_, err = svc.UpdateProviderInstance(ctx, p1.ID, UpdateProviderInstanceRequest{Enabled: &enabled})
	require.NoError(t, err)
	p2New, err := svc.CreateProviderInstance(ctx, CreateProviderInstanceRequest{
		ProviderKey:    payment.TypeEasyPayV2,
		Name:           "Provider 2 Recreated",
		Config:         validEasyPayV2ProviderConfig(t),
		SupportedTypes: []string{payment.TypeWxpay},
		Enabled:        true,
		SortOrder:      1,
	})
	require.NoError(t, err)
	assert.Greater(t, p2New.ID, p2.ID)

	// A provider without orders can be deleted, but its ID stays retired.
	require.NoError(t, svc.DeleteProviderInstance(ctx, p1.ID))
	_, err = client.PaymentProviderInstance.Get(ctx, p1.ID)
	require.Error(t, err)
	remaining, err := svc.ListProviderInstances(ctx)
	require.NoError(t, err)
	require.Len(t, remaining, 1)
	require.Equal(t, p2New.ID, remaining[0].ID)

	p1New, err := svc.CreateProviderInstance(ctx, CreateProviderInstanceRequest{
		ProviderKey:    payment.TypeEasyPay,
		Name:           "Provider 1 Recreated",
		Config:         validEasyPayProviderConfig(t),
		SupportedTypes: []string{payment.TypeAlipay},
		Enabled:        true,
		SortOrder:      0,
	})
	require.NoError(t, err)
	assert.Greater(t, p1New.ID, p2New.ID)
}

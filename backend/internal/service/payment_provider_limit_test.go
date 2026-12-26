//go:build unit

package service

import (
	"context"
	"strings"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/Wei-Shaw/sub2api/migrations"
	"github.com/stretchr/testify/require"
)

func TestProviderLimitConcurrentPostgres(t *testing.T) {
	_, db := scopedAdminAccountTestDB(t)
	_, err := db.Exec(`CREATE TABLE payment_provider_instances(
 id BIGSERIAL PRIMARY KEY,provider_key TEXT,name TEXT,config TEXT,supported_types TEXT,enabled BOOLEAN,payment_mode TEXT,sort_order INT,limits TEXT,refund_enabled BOOLEAN,allow_user_refund BOOLEAN,created_at TIMESTAMPTZ,updated_at TIMESTAMPTZ);
 INSERT INTO payment_provider_instances VALUES(1,'alipay','test','{}','alipay',true,'',0,'{"alipay":{"dailyLimit":100}}',false,false,now(),now());
 CREATE TABLE payment_orders(id BIGSERIAL PRIMARY KEY,provider_instance_id TEXT,payment_type TEXT,status TEXT,created_at TIMESTAMPTZ,pay_amount NUMERIC);`)
	require.NoError(t, err)
	migration, err := migrations.FS.ReadFile("260_payment_provider_retirement.sql")
	require.NoError(t, err)
	for range 2 {
		_, err = db.Exec(string(migration))
		require.NoError(t, err)
	}
	_, err = db.Exec("UPDATE payment_provider_instances SET retired_at = now() WHERE id = 1")
	require.Error(t, err, "an enabled instance must never be retired")
	client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	start := make(chan struct{})
	results := make(chan error, 8)
	allocate := func(pinned bool) error {
		tx, err := client.Tx(ctx)
		if err != nil {
			return err
		}
		defer func() { _ = tx.Rollback() }()
		req := CreateOrderRequest{PaymentType: payment.TypeAlipay}
		if pinned {
			req.ProviderInstanceID = 1
		}
		sel := &payment.InstanceSelection{InstanceID: "1", ProviderKey: payment.TypeAlipay}
		if err := checkOrderProviderLimits(ctx, tx, req, sel, 25); err != nil {
			return err
		}
		if _, err := tx.Client().ExecContext(ctx, `INSERT INTO payment_orders(provider_instance_id,payment_type,status,created_at,pay_amount) VALUES('1','alipay',$1,now(),25)`, OrderStatusPending); err != nil {
			return err
		}
		return tx.Commit()
	}
	for i := 0; i < 8; i++ {
		go func(pinned bool) { <-start; results <- allocate(pinned) }(i%2 == 0)
	}
	close(start)
	successes := 0
	for i := 0; i < 8; i++ {
		if err := <-results; err == nil {
			successes++
		} else if !strings.Contains(err.Error(), "no_available_instance") {
			t.Errorf("unexpected allocation error: %v", err)
		}
	}
	require.Equal(t, 4, successes)
	var total int
	require.NoError(t, db.QueryRow("SELECT SUM(pay_amount) FROM payment_orders").Scan(&total))
	require.Equal(t, 100, total)
	_, err = db.Exec("DROP TABLE payment_orders")
	require.NoError(t, err)
	require.ErrorContains(t, allocate(true), "sum provider daily usage")
}

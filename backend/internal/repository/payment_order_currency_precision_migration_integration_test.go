//go:build integration

package repository

import (
	"testing"

	dbmigrations "github.com/Wei-Shaw/sub2api/migrations"
	"github.com/stretchr/testify/require"
)

func TestMigration261PaymentOrderCurrencyPrecision(t *testing.T) {
	tx := testTx(t)
	ctx := t.Context()
	// A temporary table shadows the real one and isolates the legacy column definition.
	_, err := tx.ExecContext(ctx, `CREATE TEMP TABLE payment_orders (
		id INT PRIMARY KEY, pay_amount NUMERIC(20,2) NOT NULL
	) ON COMMIT DROP`)
	require.NoError(t, err)
	_, err = tx.ExecContext(ctx, `INSERT INTO payment_orders VALUES (1, 999999999999999999.99)`)
	require.NoError(t, err)

	migration, err := dbmigrations.FS.ReadFile("261_payment_order_currency_precision.sql")
	require.NoError(t, err)
	_, err = tx.ExecContext(ctx, string(migration))
	require.NoError(t, err)
	_, err = tx.ExecContext(ctx, `INSERT INTO payment_orders VALUES (2, 10.125)`)
	require.NoError(t, err)
	_, err = tx.ExecContext(ctx, string(migration))
	require.NoError(t, err)

	for id, expected := range map[int]string{1: "999999999999999999.990", 2: "10.125"} {
		var actual string
		require.NoError(t, tx.QueryRowContext(ctx, `SELECT pay_amount::text FROM payment_orders WHERE id = $1`, id).Scan(&actual))
		require.Equal(t, expected, actual)
	}
}

//go:build unit

package migrations

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPaymentOrderCurrencyPrecision(t *testing.T) {
	sql, err := FS.ReadFile("261_payment_order_currency_precision.sql")
	require.NoError(t, err)
	require.Contains(t, string(sql), "ALTER TABLE payment_orders ALTER COLUMN pay_amount TYPE NUMERIC(21,3)")
}

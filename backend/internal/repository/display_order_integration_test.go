//go:build integration

package repository

import (
	"context"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/google/uuid"
	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

func TestDisplayOrderFilteredPage(t *testing.T) {
	ctx := context.Background()
	r := NewDisplayOrderRepository(integrationDB)
	var ids []int64
	t.Cleanup(func() { _, _ = integrationDB.Exec("DELETE FROM channels WHERE id=ANY($1)", pq.Array(ids)) })
	for range 3 {
		var id int64
		require.NoError(t, integrationDB.QueryRow("INSERT INTO channels(name) VALUES($1) RETURNING id", uuid.NewString()).Scan(&id))
		ids = append(ids, id)
	}
	before := []int64{ids[2], ids[0]}
	after := []int64{ids[0], ids[2]}
	require.NoError(t, r.Reorder(ctx, "channels", before, after))
	var actual []int64
	require.NoError(t, integrationDB.QueryRow("SELECT array_agg(id ORDER BY COALESCE(display_order,-id),id) FROM channels WHERE id=ANY($1)", pq.Array(ids)).Scan(pq.Array(&actual)))
	require.Equal(t, ids, actual)
	require.ErrorIs(t, r.Reorder(ctx, "channels", before, after), service.ErrStaleOrder)
	require.ErrorIs(t, r.Reorder(ctx, "channels", after, []int64{ids[2], ids[2]}), service.ErrStaleOrder)
}

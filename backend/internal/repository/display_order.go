package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/lib/pq"
)

type displayOrderRepository struct{ db *sql.DB }

func NewDisplayOrderRepository(db *sql.DB) service.DisplayOrderRepository {
	return &displayOrderRepository{db}
}

// Only move rows between the original visible slots, including on filtered pages.
// The server owns the position values. Reject stale drags instead of overwriting them.
func (r *displayOrderRepository) Reorder(ctx context.Context, resource string, before, after []int64) error {
	column, position, filter := "display_order", "COALESCE(display_order,-id)", " AND deleted_at IS NULL"
	switch resource {
	case "groups":
		column, position = "sort_order", "sort_order"
	case "users", "proxies":
	case "channels":
		filter = ""
	default:
		return errors.New("unsupported display order")
	}
	if len(before) < 2 || len(before) > 1000 || len(before) != len(after) {
		return service.ErrStaleOrder
	}
	ids := slices.Clone(before)
	sorted := slices.Clone(after)
	slices.Sort(ids)
	slices.Sort(sorted)
	if ids[0] <= 0 || !slices.Equal(ids, sorted) || len(slices.Compact(ids)) != len(ids) {
		return service.ErrStaleOrder
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if resource == "groups" {
		// Existing groups (and new groups with default 0) may share a rank.
		_, err = tx.ExecContext(ctx, `WITH ranked AS (
   SELECT id, row_number() OVER (ORDER BY sort_order,id) AS rank
   FROM groups WHERE deleted_at IS NULL
  ) UPDATE groups g SET sort_order = r.rank FROM ranked r
  WHERE g.id = r.id AND g.sort_order <> r.rank`)
		if err != nil {
			return err
		}
	}
	query := fmt.Sprintf("SELECT id,%s FROM %s WHERE id=ANY($1)%s ORDER BY 2,id FOR UPDATE", position, resource, filter)
	rows, err := tx.QueryContext(ctx, query, pq.Array(ids))
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	slots := make([]int64, 0, len(ids))
	for rows.Next() {
		var id, slot int64
		if err := rows.Scan(&id, &slot); err != nil {
			return err
		}
		if len(slots) >= len(before) || before[len(slots)] != id {
			return service.ErrStaleOrder
		}
		slots = append(slots, slot)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if len(slots) != len(ids) {
		return service.ErrStaleOrder
	}
	update := fmt.Sprintf(`UPDATE %s t SET %s=ordered.pos
 FROM unnest($1::bigint[], $2::bigint[]) AS ordered(id,pos)
 WHERE t.id=ordered.id`, resource, column)
	if _, err = tx.ExecContext(ctx, update, pq.Array(after), pq.Array(slots)); err != nil {
		return err
	}
	return tx.Commit()
}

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
		// Lock in deterministic primary-key order before normalizing shared ranks to avoid deadlocks.
		if _, err = tx.ExecContext(ctx, `SELECT id FROM groups WHERE deleted_at IS NULL ORDER BY id FOR UPDATE`); err != nil {
			return err
		}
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
	if resource != "groups" && hasDuplicateSlots(slots) {
		whereClause := ""
		if filter != "" {
			whereClause = " WHERE deleted_at IS NULL"
		}
		lockAll := fmt.Sprintf("SELECT id FROM %s%s ORDER BY id FOR UPDATE", resource, whereClause)
		if _, err = tx.ExecContext(ctx, lockAll); err != nil {
			return err
		}
		normalizeSQL := fmt.Sprintf(`WITH ranked AS (
   SELECT id, row_number() OVER (ORDER BY %s, id) AS rank
   FROM %s%s
  ) UPDATE %s t SET %s = r.rank FROM ranked r
  WHERE t.id = r.id AND (t.%s IS NULL OR t.%s <> r.rank)`, position, resource, whereClause, resource, column, column, column)
		if _, err = tx.ExecContext(ctx, normalizeSQL); err != nil {
			return err
		}
		slots, err = reloadSlots(ctx, tx, query, ids, before)
		if err != nil {
			return err
		}
	}
	update := fmt.Sprintf(`UPDATE %s t SET %s=ordered.pos
 FROM unnest($1::bigint[], $2::bigint[]) AS ordered(id,pos)
 WHERE t.id=ordered.id`, resource, column)
	if _, err = tx.ExecContext(ctx, update, pq.Array(after), pq.Array(slots)); err != nil {
		return err
	}
	return tx.Commit()
}

func hasDuplicateSlots(slots []int64) bool {
	for i := 1; i < len(slots); i++ {
		if slots[i] == slots[i-1] {
			return true
		}
	}
	return false
}

func reloadSlots(ctx context.Context, tx *sql.Tx, query string, ids, before []int64) ([]int64, error) {
	rows, err := tx.QueryContext(ctx, query, pq.Array(ids))
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	slots := make([]int64, 0, len(ids))
	for rows.Next() {
		var id, slot int64
		if err := rows.Scan(&id, &slot); err != nil {
			return nil, err
		}
		if len(slots) >= len(before) || before[len(slots)] != id {
			return nil, service.ErrStaleOrder
		}
		slots = append(slots, slot)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(slots) != len(ids) {
		return nil, service.ErrStaleOrder
	}
	return slots, nil
}

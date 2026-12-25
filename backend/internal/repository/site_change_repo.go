package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/lib/pq"
)

const siteChangeAdvisoryLockKey int64 = 728194501

type siteChangeRepository struct {
	db *sql.DB
}

// NewSiteChangeRepository creates a PostgreSQL-backed SiteChangeRepository.
func NewSiteChangeRepository(db *sql.DB) service.SiteChangeRepository {
	return &siteChangeRepository{db: db}
}

func (r *siteChangeRepository) GetSnapshot(ctx context.Context) (string, []service.SiteCatalogSnapshotEntry, bool, error) {
	var fingerprint string
	var raw []byte
	err := r.db.QueryRowContext(
		ctx,
		`SELECT fingerprint, snapshot_json FROM model_catalog_snapshots WHERE id = 1`,
	).Scan(&fingerprint, &raw)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil, false, nil
	}
	if err != nil {
		return "", nil, false, err
	}
	var entries []service.SiteCatalogSnapshotEntry
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &entries); err != nil {
			return "", nil, false, fmt.Errorf("unmarshal catalog snapshot: %w", err)
		}
	}
	return fingerprint, entries, true, nil
}

func (r *siteChangeRepository) SaveSnapshotAndChanges(
	ctx context.Context,
	fingerprint string,
	entries []service.SiteCatalogSnapshotEntry,
	changes []service.SiteModelChange,
	retentionCutoff time.Time,
) error {
	rawSnapshot, err := json.Marshal(entries)
	if err != nil {
		return fmt.Errorf("marshal catalog snapshot: %w", err)
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	// Serialize concurrent snapshot writes across multi-replica deployments and skip duplicate batches.
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock($1)`, siteChangeAdvisoryLockKey); err != nil {
		return err
	}
	var currentFingerprint string
	err = tx.QueryRowContext(ctx, `SELECT fingerprint FROM model_catalog_snapshots WHERE id = 1`).Scan(&currentFingerprint)
	if err == nil && currentFingerprint == fingerprint {
		return tx.Commit()
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	_, err = tx.ExecContext(
		ctx,
		`INSERT INTO model_catalog_snapshots (id, fingerprint, snapshot_json, updated_at)
		 VALUES (1, $1, $2::jsonb, NOW())
		 ON CONFLICT (id) DO UPDATE
		   SET fingerprint = EXCLUDED.fingerprint,
		       snapshot_json = EXCLUDED.snapshot_json,
		       updated_at = EXCLUDED.updated_at`,
		fingerprint,
		string(rawSnapshot),
	)
	if err != nil {
		return err
	}

	if len(changes) > 0 {
		stmt, err := tx.PrepareContext(ctx, `
			INSERT INTO site_model_changes (
				batch_id, occurred_at, group_id, group_name, group_platform,
				is_exclusive, model_name, change_type, direction, billing_mode,
				old_pricing, new_pricing
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		`)
		if err != nil {
			return err
		}
		defer func() { _ = stmt.Close() }()

		for i := range changes {
			ch := &changes[i]
			var oldJSON, newJSON any
			if ch.OldPricing != nil {
				b, mErr := json.Marshal(ch.OldPricing)
				if mErr != nil {
					return mErr
				}
				oldJSON = string(b)
			}
			if ch.NewPricing != nil {
				b, mErr := json.Marshal(ch.NewPricing)
				if mErr != nil {
					return mErr
				}
				newJSON = string(b)
			}
			if _, err := stmt.ExecContext(
				ctx,
				ch.BatchID,
				ch.OccurredAt,
				ch.GroupID,
				ch.GroupName,
				ch.GroupPlatform,
				ch.IsExclusive,
				ch.ModelName,
				ch.ChangeType,
				ch.Direction,
				ch.BillingMode,
				oldJSON,
				newJSON,
			); err != nil {
				return err
			}
		}
	}

	if !retentionCutoff.IsZero() {
		if _, err := tx.ExecContext(
			ctx,
			`DELETE FROM site_model_changes WHERE occurred_at < $1`,
			retentionCutoff,
		); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *siteChangeRepository) ListChanges(ctx context.Context, filter service.SiteChangeListFilter) (service.SiteChangeListResult, error) {
	baseConds := make([]string, 0, 3)
	baseArgs := make([]any, 0, 3)
	argIdx := 1

	// Visibility filter mirroring ModelPlazaHandler.filterPlazaVisibleGroups using live group state
	// so turning a public group into exclusive (or deleting/disabling it) immediately hides historical rows.
	if !filter.Authenticated {
		baseConds = append(baseConds, "g.is_exclusive = FALSE")
	} else if filter.RestrictPublicGroups {
		if len(filter.AllowedGroupIDs) == 0 {
			baseConds = append(baseConds, "FALSE")
		} else {
			baseConds = append(baseConds, fmt.Sprintf("c.group_id = ANY($%d)", argIdx))
			baseArgs = append(baseArgs, pq.Array(filter.AllowedGroupIDs))
			argIdx++
		}
	} else {
		if len(filter.AllowedGroupIDs) == 0 {
			baseConds = append(baseConds, "g.is_exclusive = FALSE")
		} else {
			baseConds = append(baseConds, fmt.Sprintf("(g.is_exclusive = FALSE OR c.group_id = ANY($%d))", argIdx))
			baseArgs = append(baseArgs, pq.Array(filter.AllowedGroupIDs))
			argIdx++
		}
	}

	q := strings.TrimSpace(filter.Query)
	if q != "" {
		likePattern := "%" + escapeILIKE(q) + "%"
		baseConds = append(baseConds, fmt.Sprintf("(c.model_name ILIKE $%d ESCAPE '\\' OR c.group_name ILIKE $%d ESCAPE '\\')", argIdx, argIdx))
		baseArgs = append(baseArgs, likePattern)
		argIdx++
	}

	baseWhere := strings.Join(baseConds, " AND ")
	fromClause := `FROM site_model_changes c INNER JOIN groups g ON g.id = c.group_id AND g.deleted_at IS NULL AND g.status = 'active'`

	// 1. Fetch counts per change_type and latest occurred_at across visible + search-matched records.
	var counts service.SiteChangeCounts
	var latestOccurred sql.NullTime
	countSQL := fmt.Sprintf(`
		SELECT
			COUNT(*) AS total_all,
			COUNT(*) FILTER (WHERE c.change_type = 'added') AS total_added,
			COUNT(*) FILTER (WHERE c.change_type = 'removed') AS total_removed,
			COUNT(*) FILTER (WHERE c.change_type = 'price_changed') AS total_price_changed,
			MAX(c.occurred_at) AS latest_occurred_at
		%s
		WHERE %s
	`, fromClause, baseWhere)
	if err := r.db.QueryRowContext(ctx, countSQL, baseArgs...).Scan(
		&counts.All,
		&counts.Added,
		&counts.Removed,
		&counts.PriceChanged,
		&latestOccurred,
	); err != nil {
		return service.SiteChangeListResult{}, err
	}

	// 2. Apply optional change_type filter for paginated items.
	itemConds := append([]string(nil), baseConds...)
	itemArgs := append([]any(nil), baseArgs...)
	itemArgIdx := argIdx

	changeType := strings.TrimSpace(filter.ChangeType)
	var total int64
	switch changeType {
	case service.SiteChangeTypeAdded:
		itemConds = append(itemConds, fmt.Sprintf("c.change_type = $%d", itemArgIdx))
		itemArgs = append(itemArgs, service.SiteChangeTypeAdded)
		itemArgIdx++
		total = counts.Added
	case service.SiteChangeTypeRemoved:
		itemConds = append(itemConds, fmt.Sprintf("c.change_type = $%d", itemArgIdx))
		itemArgs = append(itemArgs, service.SiteChangeTypeRemoved)
		itemArgIdx++
		total = counts.Removed
	case service.SiteChangeTypePriceChanged:
		itemConds = append(itemConds, fmt.Sprintf("c.change_type = $%d", itemArgIdx))
		itemArgs = append(itemArgs, service.SiteChangeTypePriceChanged)
		itemArgIdx++
		total = counts.PriceChanged
	default:
		total = counts.All
	}

	offset := (filter.Page - 1) * filter.PageSize
	itemArgs = append(itemArgs, filter.PageSize, offset)

	querySQL := fmt.Sprintf(`
		SELECT
			c.id, c.batch_id, c.occurred_at, c.group_id, c.group_name, c.group_platform,
			g.is_exclusive, c.model_name, c.change_type, c.direction, c.billing_mode,
			c.old_pricing, c.new_pricing
		%s
		WHERE %s
		ORDER BY c.occurred_at DESC, c.group_id ASC, c.id DESC
		LIMIT $%d OFFSET $%d
	`, fromClause, strings.Join(itemConds, " AND "), itemArgIdx, itemArgIdx+1)

	rows, err := r.db.QueryContext(ctx, querySQL, itemArgs...)
	if err != nil {
		return service.SiteChangeListResult{}, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]service.SiteModelChange, 0, filter.PageSize)
	for rows.Next() {
		var item service.SiteModelChange
		var oldRaw, newRaw []byte
		if err := rows.Scan(
			&item.ID,
			&item.BatchID,
			&item.OccurredAt,
			&item.GroupID,
			&item.GroupName,
			&item.GroupPlatform,
			&item.IsExclusive,
			&item.ModelName,
			&item.ChangeType,
			&item.Direction,
			&item.BillingMode,
			&oldRaw,
			&newRaw,
		); err != nil {
			return service.SiteChangeListResult{}, err
		}
		if len(oldRaw) > 0 {
			var p service.SiteChangePricingSnapshot
			if err := json.Unmarshal(oldRaw, &p); err != nil {
				slog.WarnContext(ctx, "site_changes_unmarshal_old_pricing_failed", "id", item.ID, "error", err)
			} else {
				item.OldPricing = &p
			}
		}
		if len(newRaw) > 0 {
			var p service.SiteChangePricingSnapshot
			if err := json.Unmarshal(newRaw, &p); err != nil {
				slog.WarnContext(ctx, "site_changes_unmarshal_new_pricing_failed", "id", item.ID, "error", err)
			} else {
				item.NewPricing = &p
			}
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return service.SiteChangeListResult{}, err
	}

	var updatedAt *time.Time
	if latestOccurred.Valid {
		t := latestOccurred.Time.UTC()
		updatedAt = &t
	}

	return service.SiteChangeListResult{
		UpdatedAt: updatedAt,
		Counts:    counts,
		Items:     items,
		Total:     total,
		Page:      filter.Page,
		PageSize:  filter.PageSize,
	}, nil
}

func escapeILIKE(raw string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return r.Replace(raw)
}

func (r *siteChangeRepository) ClearChanges(
	ctx context.Context,
	cutoff *time.Time,
	changeType string,
	groupID int64,
	resetBaseline *service.SiteCatalogBaseline,
) (int64, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock($1)`, siteChangeAdvisoryLockKey); err != nil {
		return 0, err
	}

	conds := make([]string, 0, 3)
	args := make([]any, 0, 3)
	argIdx := 1
	if cutoff != nil {
		conds = append(conds, fmt.Sprintf("occurred_at < $%d", argIdx))
		args = append(args, *cutoff)
		argIdx++
	}
	if changeType != "" {
		conds = append(conds, fmt.Sprintf("change_type = $%d", argIdx))
		args = append(args, changeType)
		argIdx++
	}
	if groupID > 0 {
		conds = append(conds, fmt.Sprintf("group_id = $%d", argIdx))
		args = append(args, groupID)
	}

	deleteSQL := `DELETE FROM site_model_changes`
	if len(conds) > 0 {
		deleteSQL += ` WHERE ` + strings.Join(conds, " AND ")
	}

	res, err := tx.ExecContext(ctx, deleteSQL, args...)
	if err != nil {
		return 0, err
	}
	deleted, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}

	if resetBaseline != nil {
		rawSnapshot, mErr := json.Marshal(resetBaseline.Entries)
		if mErr != nil {
			return 0, fmt.Errorf("marshal baseline snapshot: %w", mErr)
		}
		_, err = tx.ExecContext(
			ctx,
			`INSERT INTO model_catalog_snapshots (id, fingerprint, snapshot_json, updated_at)
			 VALUES (1, $1, $2::jsonb, NOW())
			 ON CONFLICT (id) DO UPDATE
			   SET fingerprint = EXCLUDED.fingerprint,
			       snapshot_json = EXCLUDED.snapshot_json,
			       updated_at = EXCLUDED.updated_at`,
			resetBaseline.Fingerprint,
			string(rawSnapshot),
		)
		if err != nil {
			return 0, err
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return deleted, nil
}

func (r *siteChangeRepository) DeleteChangeByID(ctx context.Context, id int64) (bool, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock($1)`, siteChangeAdvisoryLockKey); err != nil {
		return false, err
	}

	res, err := tx.ExecContext(ctx, `DELETE FROM site_model_changes WHERE id = $1`, id)
	if err != nil {
		return false, err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return affected > 0, nil
}

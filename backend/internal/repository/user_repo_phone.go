package repository

import (
	"context"
	"fmt"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

var _ service.PhoneLookupRepository = (*userRepository)(nil)

func (r *userRepository) GetByPhone(ctx context.Context, phone string) (*service.User, error) {
	normalized := strings.TrimSpace(phone)
	if normalized == "" {
		return nil, service.ErrUserNotFound
	}
	exec := txAwareSQLExecutor(ctx, r.sql, r.client)
	if exec == nil {
		return nil, service.ErrServiceUnavailable
	}
	rows, err := exec.QueryContext(
		ctx,
		`SELECT id FROM users WHERE phone = $1 AND deleted_at IS NULL ORDER BY id ASC LIMIT 1`,
		normalized,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return nil, err
		}
		return nil, service.ErrUserNotFound
	}
	var userID int64
	if err := rows.Scan(&userID); err != nil {
		return nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	return r.GetByID(ctx, userID)
}

func (r *userRepository) SetPhone(ctx context.Context, userID int64, phone string) error {
	normalized := strings.TrimSpace(phone)
	if userID <= 0 || normalized == "" {
		return fmt.Errorf("invalid phone binding")
	}
	exec := txAwareSQLExecutor(ctx, r.sql, r.client)
	if exec == nil {
		return service.ErrServiceUnavailable
	}
	result, err := exec.ExecContext(
		ctx,
		`UPDATE users SET phone = $1, updated_at = NOW() WHERE id = $2 AND deleted_at IS NULL`,
		normalized,
		userID,
	)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count != 1 {
		return service.ErrUserNotFound
	}
	return nil
}

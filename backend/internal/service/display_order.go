package service

import (
	"context"
	"errors"
)

var ErrStaleOrder = errors.New("list changed, refresh and retry")

type DisplayOrderRepository interface {
	Reorder(ctx context.Context, resource string, before, after []int64) error
}

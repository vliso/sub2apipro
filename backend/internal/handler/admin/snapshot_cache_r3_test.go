//go:build unit

package admin

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestSnapshotCache_EnforcesMaxEntriesAndDetachesSingleflightContext(t *testing.T) {
	cache := newSnapshotCache(30 * time.Second)
	cache.maxEntries = 16
	for i := 0; i < 64; i++ {
		cache.Set(fmt.Sprintf("k-%d", i), i)
	}
	cache.mu.RLock()
	size := len(cache.items)
	cache.mu.RUnlock()
	require.LessOrEqual(t, size, 16)

	canceledCtx, cancel := context.WithCancel(context.Background())
	cancel()
	entry, hit, err := cache.GetOrLoadCtx(canceledCtx, "detached", func(loadCtx context.Context) (any, error) {
		require.NoError(t, loadCtx.Err(), "singleflight load context must not inherit caller cancellation")
		return "ok", nil
	})
	require.NoError(t, err)
	require.False(t, hit)
	require.Equal(t, "ok", entry.Payload)
}

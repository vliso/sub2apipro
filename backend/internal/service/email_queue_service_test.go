//go:build unit

package service

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/require"
)

// A cooldown hit exercises the real worker without generating codes or sending email.
type queueCooldownCache struct {
	EmailCache
	calls atomic.Int64
	block bool
}

func (c *queueCooldownCache) GetVerificationCode(ctx context.Context, _ string) (*VerificationCodeData, error) {
	c.calls.Add(1)
	if c.block {
		<-ctx.Done()
	}
	return &VerificationCodeData{CreatedAt: time.Now()}, nil
}

func TestEmailQueueConcurrentStopDrainsAcceptedTasks(t *testing.T) {
	cache := &queueCooldownCache{}
	q := NewEmailQueueService(&EmailService{cache: cache}, 2)
	require.NoError(t, q.EnqueueVerifyCode("first@example.invalid", "test"))
	start := make(chan struct{})
	var wg sync.WaitGroup
	var accepted atomic.Int64
	for range 30 {
		wg.Go(func() {
			<-start
			err := q.EnqueueVerifyCode("test@example.invalid", "test")
			switch err {
			case nil:
				accepted.Add(1)
			case errEmailQueueStopped:
			default:
				t.Errorf("unexpected enqueue error: %v", err)
			}
		})
	}
	for range 3 {
		wg.Go(func() {
			<-start
			q.Stop()
		})
	}
	close(start)
	wg.Wait()
	require.Equal(t, 1+accepted.Load(), cache.calls.Load())
	require.ErrorIs(t, q.EnqueueVerifyCode("test@example.invalid", "test"), errEmailQueueStopped)
	require.ErrorIs(t, q.EnqueuePasswordReset("test@example.invalid", "test", ""), errEmailQueueStopped)
	require.Empty(t, q.taskChan)
}

func TestEmailQueueFullAndDrainTimeout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cache := &queueCooldownCache{block: true}
		q := NewEmailQueueService(&EmailService{cache: cache}, 1)
		require.NoError(t, q.EnqueueVerifyCode("first@example.invalid", "test"))
		synctest.Wait()
		for range cap(q.taskChan) {
			require.NoError(t, q.EnqueueVerifyCode("test@example.invalid", "test"))
		}
		require.ErrorIs(t, q.EnqueuePasswordReset("test@example.invalid", "test", ""), errEmailQueueFull)
		started := time.Now()
		q.Stop()
		require.Equal(t, emailQueueDrainTimeout, time.Since(started))
		synctest.Wait()
		require.Equal(t, int64(1), cache.calls.Load())
		require.Empty(t, q.taskChan)
	})
}

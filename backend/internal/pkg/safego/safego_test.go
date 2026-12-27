//go:build unit

package safego

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestGo_RecoversPanicWithoutCrashing(t *testing.T) {
	done := make(chan struct{})
	Go("test_panic", func() {
		defer close(done)
		panic("boom")
	})

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("goroutine did not finish")
	}
	require.True(t, true)
}

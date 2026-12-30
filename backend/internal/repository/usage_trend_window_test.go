package repository

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestWholeTrendBuckets(t *testing.T) {
	start := time.Date(2026, 9, 12, 12, 0, 0, 0, time.UTC)
	end := start.Add(24 * time.Hour)
	require.True(t, wholeTrendBuckets(start, end, "hour"))
	require.False(t, wholeTrendBuckets(start, end, "day"))
	require.False(t, wholeTrendBuckets(start.Add(time.Millisecond), end, "hour"))
	require.False(t, wholeTrendBuckets(start, end.Add(time.Minute), "hour"))
}

package handler

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestDisplayRates(t *testing.T) {
	now := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	good := `{"date":"2026-12-14","usd":{"usd":1,"eur":0.88,"gbp":0.8,"jpy":151.1,"krw":1440,"hkd":7.8,"twd":30,"sgd":1.3,"rub":80,"vnd":26000}}`
	data, err := parseRates(strings.NewReader(good), now)
	require.NoError(t, err)
	require.Equal(t, 151.1, data.Rates["JPY"])
	for _, bad := range []string{strings.Replace(good, "151.1", "0", 1), strings.Replace(good, "12-14", "11-14", 1), "{}"} {
		_, err = parseRates(strings.NewReader(bad), now)
		require.Error(t, err)
	}
	var cache rateCache
	calls := 0
	fetch := func(time.Time) (displayRates, error) {
		calls++
		if calls == 1 {
			return data, nil
		}
		return displayRates{}, errors.New("offline")
	}
	require.Equal(t, data, cache.get(now, fetch))
	require.Equal(t, data, cache.get(now.Add(time.Hour), fetch))
	require.Equal(t, 1, calls)
	require.Equal(t, data, cache.get(now.Add(7*time.Hour), fetch))
	require.Equal(t, 2, calls)
	require.Nil(t, cache.get(now.Add(8*24*time.Hour), fetch).Rates)
}

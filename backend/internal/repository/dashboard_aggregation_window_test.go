//go:build unit

package repository

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

func TestDashboardAggregationBucketBounds(t *testing.T) {
	for _, tc := range []struct {
		zone  string
		date  string
		hours int
	}{
		{"America/New_York", "2026-03-08", 23},
		{"America/New_York", "2026-11-01", 25},
		{"Asia/Shanghai", "2026-06-01", 24},
		{"Asia/Kathmandu", "2026-06-01", 24},
	} {
		t.Run(tc.zone+"/"+tc.date, func(t *testing.T) {
			loc, err := time.LoadLocation(tc.zone)
			require.NoError(t, err)
			day, err := time.ParseInLocation(time.DateOnly, tc.date, loc)
			require.NoError(t, err)
			noon := time.Date(day.Year(), day.Month(), day.Day(), 12, 0, 0, 0, loc)
			next := day.AddDate(0, 0, 1)
			h0, h1, d0, d1 := dashboardBucketBounds(noon.Add(time.Minute).UTC(), noon.Add(time.Hour), loc)
			require.Equal(t, noon, h0)
			require.Equal(t, noon.Add(time.Hour), h1)
			require.Equal(t, day, d0)
			require.Equal(t, next, d1)
			require.Equal(t, time.Duration(tc.hours)*time.Hour, d1.Sub(d0))
			_, h1, _, d1 = dashboardBucketBounds(noon, next.UTC(), loc)
			require.Equal(t, next, h1)
			require.Equal(t, next, d1)
		})
	}
}

func TestDashboardAggregationRecomputeRestoresEntireDay(t *testing.T) {
	const zone = "Asia/Shanghai"
	useGroupUsageRepositoryTestTimezone(t, zone)
	db, mock := newSQLMock(t)
	start := time.Date(2026, 8, 1, 3, 0, 0, 0, time.UTC)
	end := start.Add(time.Hour)
	loc, err := time.LoadLocation(zone)
	require.NoError(t, err)
	d0 := time.Date(2026, 8, 1, 0, 0, 0, 0, loc)
	d1 := d0.AddDate(0, 0, 1)
	h0, h1 := start.In(loc), end.In(loc)
	ok := sqlmock.NewResult(0, 1)
	mock.ExpectExec(groupRollupInvalidateSQL).WithArgs(start, zone).WillReturnResult(ok)
	mock.ExpectBegin()
	mock.ExpectExec("DELETE FROM usage_dashboard_hourly WHERE").WithArgs(h0, h1).WillReturnResult(ok)
	mock.ExpectExec("DELETE FROM usage_dashboard_hourly_users WHERE").WithArgs(h0, h1).WillReturnResult(ok)
	mock.ExpectExec("DELETE FROM usage_dashboard_daily WHERE").WithArgs(d0, d1).WillReturnResult(ok)
	mock.ExpectExec("DELETE FROM usage_dashboard_daily_users WHERE").WithArgs(d0, d1).WillReturnResult(ok)
	mock.ExpectExec("INSERT INTO usage_dashboard_hourly_users").WithArgs(h0, h1, zone).WillReturnResult(ok)
	mock.ExpectExec("INSERT INTO usage_dashboard_daily_users").WithArgs(d0, d1, zone).WillReturnResult(ok)
	mock.ExpectExec("INSERT INTO usage_dashboard_hourly").WithArgs(h0, h1, zone).WillReturnResult(ok)
	mock.ExpectExec("INSERT INTO usage_dashboard_daily").WithArgs(d0, d1, d0, d1, zone).WillReturnResult(ok)
	mock.ExpectCommit()
	repo := newDashboardAggregationRepositoryWithSQL(db)
	require.NoError(t, repo.RecomputeRange(context.Background(), start, end))
	require.NoError(t, mock.ExpectationsWereMet())
}

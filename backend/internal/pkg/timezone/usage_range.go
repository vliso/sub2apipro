package timezone

import (
	"fmt"
	"time"
)

// UsageRange returns half-open bounds. An explicit RFC3339 pair takes
// precedence over calendar labels. Missing date bounds remain unbounded.
func UsageRange(startDate, endDate, startTime, endTime, userTZ string) (*time.Time, *time.Time, error) {
	if startTime != "" || endTime != "" {
		start, err := time.Parse(time.RFC3339Nano, startTime)
		if err != nil {
			return nil, nil, fmt.Errorf("Invalid start_time, use RFC3339")
		}
		end, err := time.Parse(time.RFC3339Nano, endTime)
		if err != nil || !end.After(start) {
			return nil, nil, fmt.Errorf("end_time must be an RFC3339 timestamp after start_time")
		}
		loc := NowInUserLocation(userTZ).Location()
		start, end = start.In(loc), end.In(loc)
		return &start, &end, nil
	}
	var start, end *time.Time
	if startDate != "" {
		t, err := ParseInUserLocation("2006-01-02", startDate, userTZ)
		if err != nil {
			return nil, nil, fmt.Errorf("Invalid start_date format, use YYYY-MM-DD")
		}
		start = &t
	}
	if endDate != "" {
		t, err := ParseInUserLocation("2006-01-02", endDate, userTZ)
		if err != nil {
			return nil, nil, fmt.Errorf("Invalid end_date format, use YYYY-MM-DD")
		}
		t = t.AddDate(0, 0, 1)
		end = &t
	}
	return start, end, nil
}

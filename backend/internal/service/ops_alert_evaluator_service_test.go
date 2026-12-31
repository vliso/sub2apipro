//go:build unit

package service

import (
	"context"
	"reflect"
	"strings"
	"testing"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/stretchr/testify/require"
)

var _ OpsRepository = (*stubOpsRepo)(nil)

type stubOpsRepo struct {
	OpsRepository
	overview *OpsDashboardOverview
	err      error
}

func (s *stubOpsRepo) GetDashboardOverview(ctx context.Context, filter *OpsDashboardFilter) (*OpsDashboardOverview, error) {
	if s.err != nil {
		return nil, s.err
	}
	if s.overview != nil {
		return s.overview, nil
	}
	return &OpsDashboardOverview{}, nil
}

func TestComputeGroupAvailableRatio(t *testing.T) {
	t.Parallel()

	t.Run("正常情况: 10个账号, 8个可用 = 80%", func(t *testing.T) {
		t.Parallel()

		got := computeGroupAvailableRatio(&GroupAvailability{
			TotalAccounts:  10,
			AvailableCount: 8,
		})
		require.InDelta(t, 80.0, got, 0.0001)
	})

	t.Run("边界情况: TotalAccounts = 0 应返回 0", func(t *testing.T) {
		t.Parallel()

		got := computeGroupAvailableRatio(&GroupAvailability{
			TotalAccounts:  0,
			AvailableCount: 8,
		})
		require.Equal(t, 0.0, got)
	})

	t.Run("边界情况: AvailableCount = 0 应返回 0%", func(t *testing.T) {
		t.Parallel()

		got := computeGroupAvailableRatio(&GroupAvailability{
			TotalAccounts:  10,
			AvailableCount: 0,
		})
		require.Equal(t, 0.0, got)
	})
}

func TestCountAccountsByCondition(t *testing.T) {
	t.Parallel()

	t.Run("测试限流账号统计: acc.IsRateLimited", func(t *testing.T) {
		t.Parallel()

		accounts := map[int64]*AccountAvailability{
			1: {IsRateLimited: true},
			2: {IsRateLimited: false},
			3: {IsRateLimited: true},
		}

		got := countAccountsByCondition(accounts, func(acc *AccountAvailability) bool {
			return acc.IsRateLimited
		})
		require.Equal(t, int64(2), got)
	})

	t.Run("测试错误账号统计（排除临时不可调度）: acc.HasError && acc.TempUnschedulableUntil == nil", func(t *testing.T) {
		t.Parallel()

		until := time.Now().UTC().Add(5 * time.Minute)
		accounts := map[int64]*AccountAvailability{
			1: {HasError: true},
			2: {HasError: true, TempUnschedulableUntil: &until},
			3: {HasError: false},
		}

		got := countAccountsByCondition(accounts, func(acc *AccountAvailability) bool {
			return acc.HasError && acc.TempUnschedulableUntil == nil
		})
		require.Equal(t, int64(1), got)
	})

	t.Run("边界情况: 空 map 应返回 0", func(t *testing.T) {
		t.Parallel()

		got := countAccountsByCondition(map[int64]*AccountAvailability{}, func(acc *AccountAvailability) bool {
			return acc.IsRateLimited
		})
		require.Equal(t, int64(0), got)
	})
}

// TestComputeRuleMetric_AccountTempUnscheduledCount verifies the new
// account_temp_unscheduled_count metric counts accounts currently in the
// temp-unscheduled window and ignores those whose window has expired or
// were never temp-unscheduled.
func TestComputeRuleMetric_AccountTempUnscheduledCount(t *testing.T) {
	t.Parallel()

	now := time.Now().UTC()
	futureUntil := now.Add(5 * time.Minute)
	pastUntil := now.Add(-1 * time.Minute)

	availability := &OpsAccountAvailability{
		Accounts: map[int64]*AccountAvailability{
			// currently temp-unscheduled (window active)
			1: {TempUnschedulableUntil: &futureUntil},
			2: {TempUnschedulableUntil: &futureUntil},
			// temp-unsched window already expired → should NOT count
			3: {TempUnschedulableUntil: &pastUntil},
			// never temp-unscheduled
			4: {HasError: true},
			5: {IsRateLimited: true},
		},
	}

	opsService := &OpsService{
		getAccountAvailability: func(_ context.Context, _ string, _ *int64) (*OpsAccountAvailability, error) {
			return availability, nil
		},
	}
	svc := &OpsAlertEvaluatorService{
		opsService: opsService,
		opsRepo:    &stubOpsRepo{},
	}

	rule := &OpsAlertRule{MetricType: "account_temp_unscheduled_count"}
	val, ok := svc.computeRuleMetric(context.Background(), rule, nil,
		now.Add(-5*time.Minute), now, "", nil)

	require.True(t, ok)
	require.InDelta(t, 2.0, val, 0.0001, "only 2 accounts have an active temp-unsched window")
}

func TestComputeRuleMetricNewIndicators(t *testing.T) {
	t.Parallel()

	groupID := int64(101)
	platform := "openai"

	availability := &OpsAccountAvailability{
		Group: &GroupAvailability{
			GroupID:        groupID,
			TotalAccounts:  10,
			AvailableCount: 8,
		},
		Accounts: map[int64]*AccountAvailability{
			1: {IsRateLimited: true},
			2: {IsRateLimited: true},
			3: {HasError: true},
			4: {HasError: true, TempUnschedulableUntil: timePtr(time.Now().UTC().Add(2 * time.Minute))},
			5: {HasError: false, IsRateLimited: false},
		},
	}

	opsService := &OpsService{
		getAccountAvailability: func(_ context.Context, _ string, _ *int64) (*OpsAccountAvailability, error) {
			return availability, nil
		},
	}

	svc := &OpsAlertEvaluatorService{
		opsService: opsService,
		opsRepo:    &stubOpsRepo{overview: &OpsDashboardOverview{}},
	}

	start := time.Now().UTC().Add(-5 * time.Minute)
	end := time.Now().UTC()
	ctx := context.Background()

	tests := []struct {
		name       string
		metricType string
		groupID    *int64
		wantValue  float64
		wantOK     bool
	}{
		{
			name:       "group_available_accounts",
			metricType: "group_available_accounts",
			groupID:    &groupID,
			wantValue:  8,
			wantOK:     true,
		},
		{
			name:       "group_available_ratio",
			metricType: "group_available_ratio",
			groupID:    &groupID,
			wantValue:  80.0,
			wantOK:     true,
		},
		{
			name:       "account_rate_limited_count",
			metricType: "account_rate_limited_count",
			groupID:    nil,
			wantValue:  2,
			wantOK:     true,
		},
		{
			name:       "account_error_count",
			metricType: "account_error_count",
			groupID:    nil,
			wantValue:  1,
			wantOK:     true,
		},
		{
			name:       "group_available_accounts without group_id returns false",
			metricType: "group_available_accounts",
			groupID:    nil,
			wantValue:  0,
			wantOK:     false,
		},
		{
			name:       "group_available_ratio without group_id returns false",
			metricType: "group_available_ratio",
			groupID:    nil,
			wantValue:  0,
			wantOK:     false,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			rule := &OpsAlertRule{
				MetricType: tt.metricType,
			}
			gotValue, gotOK := svc.computeRuleMetric(ctx, rule, nil, start, end, platform, tt.groupID)
			require.Equal(t, tt.wantOK, gotOK)
			if !tt.wantOK {
				return
			}
			require.InDelta(t, tt.wantValue, gotValue, 0.0001)
		})
	}
}

type rateAlertTestRepo struct {
	opsRepoMock
	rule              *OpsAlertRule
	overview          *OpsDashboardOverview
	active            *OpsAlertEvent
	created, resolved int
}

func (r *rateAlertTestRepo) ListAlertRules(context.Context) ([]*OpsAlertRule, error) {
	return []*OpsAlertRule{r.rule}, nil
}
func (r *rateAlertTestRepo) GetDashboardOverview(context.Context, *OpsDashboardFilter) (*OpsDashboardOverview, error) {
	return r.overview, nil
}
func (r *rateAlertTestRepo) GetActiveAlertEvent(context.Context, int64) (*OpsAlertEvent, error) {
	return r.active, nil
}
func (r *rateAlertTestRepo) CreateAlertEvent(_ context.Context, e *OpsAlertEvent) (*OpsAlertEvent, error) {
	r.active = e
	r.created++
	return e, nil
}
func (r *rateAlertTestRepo) UpdateAlertEventStatus(_ context.Context, _ int64, status string, _ *time.Time) error {
	if status == OpsAlertStatusResolved {
		r.resolved++
		r.active = nil
	}
	return nil
}

func TestOpsRateAlertLifecycle(t *testing.T) {
	repo := &rateAlertTestRepo{
		rule:     &OpsAlertRule{ID: 1, Enabled: true, MetricType: "error_rate", Operator: ">", Threshold: 5, SustainedMinutes: 2, WindowMinutes: 5},
		overview: &OpsDashboardOverview{RequestCountSLA: 4, ErrorRate: 0.5},
	}
	svc := NewOpsAlertEvaluatorService(nil, repo, nil, nil, nil, nil)
	tick := func() { svc.evaluateOnce(time.Minute) }
	tick()
	require.Nil(t, repo.active)
	tick()
	require.Equal(t, 1, repo.created)
	repo.overview.RequestCountSLA = 0
	tick()
	require.NotNil(t, repo.active, "missing data is not recovery")
	repo.overview.RequestCountSLA = 4
	tick()
	require.Zero(t, repo.resolved, "a fresh breach after a data gap must not resolve an active incident")
	svc = NewOpsAlertEvaluatorService(nil, repo, nil, nil, nil, nil)
	tick()
	require.Zero(t, repo.resolved, "leader change must not resolve a breach")
	require.Equal(t, 1, repo.created)
	repo.overview.ErrorRate = 0
	tick()
	require.Equal(t, 1, repo.resolved)
}

func TestOpsRateAlertSampleFloor(t *testing.T) {
	overview := &OpsDashboardOverview{RequestCountSLA: 1, RequestCountTotal: 100, ErrorRate: 1}
	svc := &OpsAlertEvaluatorService{opsRepo: &stubOpsRepo{overview: overview}}
	for _, metric := range []string{"error_rate", "success_rate", "upstream_error_rate"} {
		rule := &OpsAlertRule{MetricType: metric}
		evaluate := func() bool {
			_, ok := svc.computeRuleMetric(context.Background(), rule, nil, time.Time{}, time.Now(), "", nil)
			return ok
		}
		overview.RequestCountSLA = 1
		require.True(t, evaluate(), "preserve existing low volume rules")
		rule.Filters = map[string]any{"min_requests": float64(4)}
		require.False(t, evaluate(), "business limits do not count towards the SLA sample")
		overview.RequestCountSLA = 4
		require.True(t, evaluate())
	}
}

type silencedRuleRepo struct {
	opsRepoMock
	filters map[string]any
	silence *OpsAlertSilence
	event   *OpsAlertEvent
	fired   int
}

func (r *silencedRuleRepo) ListAlertRules(context.Context) ([]*OpsAlertRule, error) {
	return []*OpsAlertRule{{ID: 1, Enabled: true, MetricType: "cpu_usage_percent", Operator: ">", Threshold: 80, Filters: r.filters}}, nil
}

func (r *silencedRuleRepo) GetLatestSystemMetrics(context.Context, int) (*OpsSystemMetricsSnapshot, error) {
	return &OpsSystemMetricsSnapshot{CPUUsagePercent: float64Ptr(95)}, nil
}

func (r *silencedRuleRepo) CreateAlertSilence(_ context.Context, input *OpsAlertSilence) (*OpsAlertSilence, error) {
	r.silence = input
	return input, nil
}

func (r *silencedRuleRepo) IsAlertSilenced(_ context.Context, ruleID int64, platform string, groupID *int64, region *string, _ time.Time) (bool, error) {
	return r.silence != nil && r.silence.RuleID == ruleID && r.silence.Platform == platform &&
		reflect.DeepEqual(r.silence.GroupID, groupID) && reflect.DeepEqual(r.silence.Region, region), nil
}

func (r *silencedRuleRepo) CreateAlertEvent(_ context.Context, event *OpsAlertEvent) (*OpsAlertEvent, error) {
	r.fired++
	r.event = event
	return event, nil
}

func TestOpsAlertEvaluator_RegionChangeAfterEvent(t *testing.T) {
	repo := &silencedRuleRepo{filters: map[string]any{"region": " west "}}
	ops := NewOpsService(repo, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
	NewOpsAlertEvaluatorService(ops, repo, nil, nil, nil, nil).evaluateOnce(time.Minute)
	require.NotNil(t, repo.event)
	repo.filters["region"] = "east"
	require.Equal(t, map[string]any{"region": "west"}, repo.event.Dimensions)
	region := repo.event.Dimensions["region"].(string)
	input := &OpsAlertSilence{RuleID: repo.event.RuleID, Until: time.Now().Add(time.Hour), Region: &region}
	_, err := ops.CreateAlertSilence(context.Background(), input)
	require.Equal(t, 409, infraerrors.Code(err))
	require.Nil(t, repo.silence)

	// Legacy events did not carry the region.
	input.Region = nil
	created, err := ops.CreateAlertSilence(context.Background(), input)
	require.NoError(t, err)
	require.Equal(t, "east", *created.Region)
}

func TestOpsAlertEvaluator_SilencedRuleDoesNotFire(t *testing.T) {
	for name, filters := range map[string]map[string]any{
		"no filters": nil, "platform": {"platform": PlatformOpenAI}, "group": {"group_id": 11.0}, "region": {"region": "west"},
	} {
		t.Run(name, func(t *testing.T) {
			repo := &silencedRuleRepo{filters: filters}
			ops := NewOpsService(repo, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
			evaluate := func() int {
				repo.fired = 0
				NewOpsAlertEvaluatorService(ops, repo, nil, nil, nil, nil).evaluateOnce(time.Minute)
				return repo.fired
			}
			require.Equal(t, 1, evaluate())
			_, err := ops.CreateAlertSilence(context.Background(), &OpsAlertSilence{RuleID: 1, Until: time.Now().Add(time.Hour)})
			require.NoError(t, err)
			require.Zero(t, evaluate())
		})
	}
}

func TestOpsService_CreateAlertSilence_Scope(t *testing.T) {
	filters := map[string]any{"platform": PlatformOpenAI, "group_id": 11.0, "region": "west"}
	group, oldGroup := int64(11), int64(12)
	region, oldRegion, blank := " west ", "east", " "
	for _, tc := range []struct {
		name     string
		filters  map[string]any
		input    OpsAlertSilence
		conflict bool
	}{
		{"global", nil, OpsAlertSilence{}, false},
		{"empty fields", filters, OpsAlertSilence{Platform: " ", Region: &blank}, false},
		{"event without region", filters, OpsAlertSilence{Platform: PlatformOpenAI, GroupID: &group}, false},
		{"matching", filters, OpsAlertSilence{Platform: " " + PlatformOpenAI, GroupID: &group, Region: &region}, false},
		{"changed platform", filters, OpsAlertSilence{Platform: PlatformGemini}, true},
		{"changed group", filters, OpsAlertSilence{GroupID: &oldGroup}, true},
		{"changed region", filters, OpsAlertSilence{Region: &oldRegion}, true},
		{"removed platform", nil, OpsAlertSilence{Platform: PlatformOpenAI}, true},
		{"removed group", nil, OpsAlertSilence{GroupID: &group}, true},
		{"removed region", nil, OpsAlertSilence{Region: &region}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &silencedRuleRepo{filters: tc.filters}
			ops := NewOpsService(repo, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
			input := tc.input
			input.RuleID, input.Until = 1, time.Now().Add(time.Hour)
			before := input
			created, err := ops.CreateAlertSilence(context.Background(), &input)
			require.Equal(t, before, input)
			if tc.conflict {
				require.Equal(t, 409, infraerrors.Code(err))
				require.Equal(t, "OPS_ALERT_RULE_SCOPE_CHANGED", infraerrors.Reason(err))
				require.Nil(t, repo.silence)
				return
			}
			require.NoError(t, err)
			require.NotNil(t, created)
			if tc.filters != nil {
				west := "west"
				before.Platform, before.GroupID, before.Region = PlatformOpenAI, &group, &west
			}
			require.Equal(t, &before, repo.silence)
		})
	}
}

func TestOpsService_CreateAlertSilence_RuleScopeTooLong(t *testing.T) {
	for _, field := range []string{"platform", "region"} {
		t.Run(field, func(t *testing.T) {
			silence := func(length int) error {
				repo := &silencedRuleRepo{filters: map[string]any{field: strings.Repeat("é", length)}}
				ops := NewOpsService(repo, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
				_, err := ops.CreateAlertSilence(context.Background(), &OpsAlertSilence{RuleID: 1, Until: time.Now().Add(time.Hour)})
				return err
			}
			require.NoError(t, silence(64))
			err := silence(65)
			require.Equal(t, 400, infraerrors.Code(err))
			require.Equal(t, "OPS_ALERT_RULE_SCOPE_TOO_LONG", infraerrors.Reason(err))
		})
	}
}

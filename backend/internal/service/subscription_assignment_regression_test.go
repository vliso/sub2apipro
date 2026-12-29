//go:build unit

package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestAssignSubscriptionConcurrentRenewalReusesCurrentTerm(t *testing.T) {
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	repo := &lockingRenewalRepo{
		stale:   UserSubscription{ID: 7, UserID: 11, GroupID: 13, ExpiresAt: now.Add(-time.Hour), Status: SubscriptionStatusExpired},
		current: UserSubscription{ID: 7, UserID: 11, GroupID: 13, StartsAt: now, ExpiresAt: now.AddDate(0, 0, 5), Status: SubscriptionStatusActive},
	}
	svc := NewSubscriptionService(&subscriptionGroupRepoStub{group: &Group{ID: 13, SubscriptionType: SubscriptionTypeSubscription}}, repo, nil, nil, nil)
	svc.now = func() time.Time { return now }
	sub, err := svc.AssignSubscription(context.Background(), &AssignSubscriptionInput{UserID: 11, GroupID: 13, ValidityDays: 5})
	require.NoError(t, err)
	require.Equal(t, now.AddDate(0, 0, 5), sub.ExpiresAt)
}

type subscriptionLookupErrorRepo struct {
	userSubRepoNoop
	creates int
}

func (r *subscriptionLookupErrorRepo) GetByUserIDAndGroupID(context.Context, int64, int64) (*UserSubscription, error) {
	return nil, context.DeadlineExceeded
}

func (r *subscriptionLookupErrorRepo) Create(context.Context, *UserSubscription) error {
	r.creates++
	return errors.New("unexpected create")
}

func (r *subscriptionLookupErrorRepo) GetByIDForUpdate(context.Context, int64) (*UserSubscription, error) {
	return nil, context.DeadlineExceeded
}

func TestAssignOrExtendSubscriptionLookupFailure(t *testing.T) {
	repo := &subscriptionLookupErrorRepo{}
	svc := NewSubscriptionService(&subscriptionGroupRepoStub{group: &Group{ID: 13, SubscriptionType: SubscriptionTypeSubscription}}, repo, nil, nil, nil)
	_, _, err := svc.AssignOrExtendSubscription(context.Background(), &AssignSubscriptionInput{UserID: 11, GroupID: 13, ValidityDays: 5})
	require.Zero(t, repo.creates)
	require.ErrorIs(t, err, context.DeadlineExceeded)
}

func TestExtendSubscriptionPreservesLockError(t *testing.T) {
	svc := NewSubscriptionService(nil, &subscriptionLookupErrorRepo{}, nil, nil, nil)
	_, err := svc.ExtendSubscription(context.Background(), 7, 5)
	require.ErrorIs(t, err, context.DeadlineExceeded)
}

func TestValidateAndCheckLimitsPartialWindows(t *testing.T) {
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	stub := &resetQuotaUserSubRepoStub{sub: &UserSubscription{ID: 7, UserID: 11, GroupID: 13, StartsAt: now, ExpiresAt: now.AddDate(0, 0, 90), Status: SubscriptionStatusActive}}
	svc := newResetQuotaSvc(stub)
	svc.now = func() time.Time { return now }
	sub, err := svc.AdminResetQuota(context.Background(), 7, true, false, false)
	require.NoError(t, err)
	limit := 10.0
	maintenance, err := svc.ValidateAndCheckLimits(sub, &Group{WeeklyLimitUSD: &limit, MonthlyLimitUSD: &limit})
	require.NoError(t, err)
	require.True(t, maintenance)
	require.False(t, sub.IsWindowActivated())
	noActivation, err := svc.ValidateAndCheckLimits(sub, &Group{DailyLimitUSD: &limit})
	require.NoError(t, err)
	require.False(t, noActivation, "unconfigured quotas should not trigger maintenance")
}

func TestBulkAssignSubscriptionDeduplicatesUsers(t *testing.T) {
	repo := newSubscriptionUserSubRepoStub()
	svc := NewSubscriptionService(&subscriptionGroupRepoStub{group: &Group{ID: 13, SubscriptionType: SubscriptionTypeSubscription}}, repo, nil, nil, nil)
	res, err := svc.BulkAssignSubscription(context.Background(), &BulkAssignSubscriptionInput{UserIDs: []int64{11, 11}, GroupID: 13, ValidityDays: 5})
	require.NoError(t, err)
	t.Logf("success=%d created=%d reused=%d statuses=%v", res.SuccessCount, res.CreatedCount, res.ReusedCount, res.Statuses)
	require.Equal(t, 1, res.SuccessCount)
	require.Equal(t, "created", res.Statuses[11])
}

func TestAssignSubscriptionConcurrentRenewalRejectsConflict(t *testing.T) {
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name  string
		days  int
		notes string
	}{
		{"different duration", 3, "before"},
		{"different notes", 5, "new"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			active := UserSubscription{ID: 7, UserID: 11, GroupID: 13, StartsAt: now, ExpiresAt: now.AddDate(0, 0, 5), Status: SubscriptionStatusActive, Notes: "before"}
			repo := &lockingRenewalRepo{
				stale:   UserSubscription{ID: 7, UserID: 11, GroupID: 13, ExpiresAt: now.Add(-time.Hour), Status: SubscriptionStatusExpired},
				current: active,
			}
			svc := NewSubscriptionService(&subscriptionGroupRepoStub{group: &Group{ID: 13, SubscriptionType: SubscriptionTypeSubscription}}, repo, nil, nil, nil)
			svc.now = func() time.Time { return now }
			_, err := svc.AssignSubscription(context.Background(), &AssignSubscriptionInput{UserID: 11, GroupID: 13, ValidityDays: tc.days, Notes: tc.notes})
			require.ErrorIs(t, err, ErrSubscriptionAssignConflict)
			require.Equal(t, active, repo.current)
		})
	}
}

// Race between the initial lookup and INSERT, with the winning row visible
// on the second lookup. The loser must never attempt another INSERT.
type concurrentAssignmentRepo struct {
	*subscriptionUserSubRepoStub
	winner   UserSubscription
	attempts int
}

func (r *concurrentAssignmentRepo) Create(context.Context, *UserSubscription) error {
	r.attempts++
	r.seed(&r.winner)
	return ErrSubscriptionAlreadyExists
}

func (r *concurrentAssignmentRepo) ExtendExpiry(_ context.Context, id int64, expiry time.Time) error {
	r.byID[id].ExpiresAt = expiry
	return nil
}

func TestAssignSubscriptionConcurrentFirstInsert(t *testing.T) {
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name           string
		extend         bool
		days, wantDays int
		wantErr        error
	}{
		{"reuse equivalent assignment", false, 5, 5, nil},
		{"reject conflicting assignment", false, 7, 5, ErrSubscriptionAssignConflict},
		{"accumulate independent purchase", true, 7, 12, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &concurrentAssignmentRepo{subscriptionUserSubRepoStub: newSubscriptionUserSubRepoStub(), winner: UserSubscription{
				ID: 7, UserID: 11, GroupID: 13, StartsAt: now, ExpiresAt: now.AddDate(0, 0, 5), Status: SubscriptionStatusActive,
			}}
			svc := NewSubscriptionService(&subscriptionGroupRepoStub{group: &Group{ID: 13, SubscriptionType: SubscriptionTypeSubscription}}, repo, nil, nil, nil)
			svc.now = func() time.Time { return now }
			input := &AssignSubscriptionInput{UserID: 11, GroupID: 13, ValidityDays: tc.days}
			var err error
			if tc.extend {
				_, extended, extendErr := svc.AssignOrExtendSubscription(context.Background(), input)
				require.True(t, extended)
				err = extendErr
			} else {
				_, err = svc.AssignSubscription(context.Background(), input)
			}
			require.ErrorIs(t, err, tc.wantErr)
			require.Equal(t, 1, repo.attempts)
			require.Equal(t, now.AddDate(0, 0, tc.wantDays), repo.byID[7].ExpiresAt)
		})
	}
}

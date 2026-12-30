//go:build unit

package service

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

type b6AffiliateRepoStub struct {
	AffiliateRepository
	inviterID     int64
	capCalls      []float64
	accruedReturn float64
	getAccruedHit bool
}

func (r *b6AffiliateRepoStub) EnsureUserAffiliate(_ context.Context, userID int64) (*AffiliateSummary, error) {
	if userID == r.inviterID {
		return &AffiliateSummary{UserID: r.inviterID}, nil
	}
	inv := r.inviterID
	return &AffiliateSummary{UserID: userID, InviterID: &inv, CreatedAt: time.Now()}, nil
}

func (r *b6AffiliateRepoStub) GetAccruedRebateFromInvitee(context.Context, int64, int64) (float64, error) {
	r.getAccruedHit = true
	return 0, nil
}

func (r *b6AffiliateRepoStub) AccrueQuotaWithCap(_ context.Context, _, _ int64, amount, perInviteeCap float64, _ int, _ *int64) (float64, bool, error) {
	r.capCalls = append(r.capCalls, perInviteeCap)
	if r.accruedReturn > 0 {
		return r.accruedReturn, true, nil
	}
	return amount, true, nil
}

func TestB10_AffiliateService_AccrueInviteRebate_UsesAtomicCap(t *testing.T) {
	repo := &b6AffiliateRepoStub{inviterID: 10, accruedReturn: 3.25}
	settingSvc := NewSettingService(&settingRepoStub{values: map[string]string{
		SettingKeyAffiliateEnabled:             "true",
		SettingKeyAffiliateRebateRate:          "20",
		SettingKeyAffiliateRebatePerInviteeCap: "10",
		SettingKeyAffiliateRebateFreezeHours:   "0",
		SettingKeyAffiliateRebateDurationDays:  "0",
	}}, &config.Config{})
	svc := NewAffiliateService(repo, settingSvc, nil, nil)

	accrued, err := svc.AccrueInviteRebate(context.Background(), 20, 50)
	require.NoError(t, err)
	require.InDelta(t, 3.25, accrued, 1e-9)
	require.False(t, repo.getAccruedHit, "must enforce cap atomically inside AccrueQuotaWithCap without non-tx pre-check")
	require.Equal(t, []float64{10}, repo.capCalls)
}

type b6EmailCacheStub struct {
	emailCacheStub
	mu      sync.Mutex
	deleted int
	incrs   int
}

func (s *b6EmailCacheStub) DeleteVerificationCode(_ context.Context, _ string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.deleted++
	s.data = nil
	return nil
}

func (s *b6EmailCacheStub) IncrVerificationCodeAttempts(_ context.Context, _ string) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.incrs++
	if s.data != nil {
		s.data.Attempts++
		return s.data.Attempts, nil
	}
	return s.incrs, nil
}

func TestB11_AuthService_Register_BlocksFakeVerifyCodeAndPreservesValidCodeOnConflict(t *testing.T) {
	settings := map[string]string{
		SettingKeyRegistrationEnabled: "true",
		SettingKeyEmailVerifyEnabled:  "true",
	}

	// 1. Fake verify code must fail BEFORE probing email/username existence in DB.
	repo1 := &userRepoStub{exists: true}
	cache1 := &b6EmailCacheStub{emailCacheStub: emailCacheStub{data: &VerificationCodeData{Code: "654321"}}}
	svc1 := newAuthService(repo1, settings, cache1, nil)

	_, _, err := svc1.RegisterWithUsernameAndVerification(context.Background(), "taken_user", "taken@test.com", "password123", "000000", "", "", "")
	require.ErrorIs(t, err, ErrInvalidVerifyCode)
	require.Equal(t, 1, cache1.incrs)
	require.Equal(t, 0, cache1.deleted)

	// 2. Valid verify code must NOT be consumed when downstream conflict rejects registration.
	repo2 := &userRepoStub{exists: true}
	cache2 := &b6EmailCacheStub{emailCacheStub: emailCacheStub{data: &VerificationCodeData{Code: "654321"}}}
	svc2 := newAuthService(repo2, settings, cache2, nil)

	_, _, err = svc2.RegisterWithUsernameAndVerification(context.Background(), "fresh_user", "exists@test.com", "password123", "654321", "", "", "")
	require.ErrorIs(t, err, ErrEmailExists)
	require.Equal(t, 0, cache2.deleted, "valid verify code must not be burned on pre-creation conflict")
	require.Equal(t, 0, cache2.incrs, "matching check must not consume an attempt")
}

type b6RateLimitLoaderStub struct {
	resetCalls atomic.Int32
	gate       chan struct{}
}

func (l *b6RateLimitLoaderStub) GetRateLimitData(context.Context, int64) (*APIKeyRateLimitData, error) {
	return &APIKeyRateLimitData{}, nil
}

func (l *b6RateLimitLoaderStub) ResetRateLimitWindows(_ context.Context, _ int64) error {
	l.resetCalls.Add(1)
	<-l.gate
	return nil
}

func TestB13_BillingCacheService_EvaluateRateLimits_DeduplicatesConcurrentReset(t *testing.T) {
	loader := &b6RateLimitLoaderStub{gate: make(chan struct{})}
	svc := &BillingCacheService{
		cache:                 &billingCacheWorkerStub{},
		apiKeyRateLimitLoader: loader,
	}
	expired := time.Now().Add(-6 * time.Hour)
	apiKey := &APIKey{ID: 42, RateLimit5h: 100}

	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			err := svc.evaluateRateLimits(context.Background(), apiKey, 50, 0, 0, &expired, nil, nil, 0)
			require.NoError(t, err)
		}()
	}
	wg.Wait()
	time.Sleep(30 * time.Millisecond)
	require.Equal(t, int32(1), loader.resetCalls.Load(), "concurrent expired windows must deduplicate DB resets")
	close(loader.gate)
}

type b6PubSubBillingCacheStub struct {
	billingCacheWorkerStub
	mu        sync.Mutex
	published []string
}

func (b *b6PubSubBillingCacheStub) PublishSubscriptionCacheInvalidation(_ context.Context, cacheKey string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.published = append(b.published, cacheKey)
	return nil
}

func (b *b6PubSubBillingCacheStub) SubscribeSubscriptionCacheInvalidation(context.Context, func(string)) error {
	return nil
}

type b6SubRepoStub struct {
	*subscriptionUserSubRepoStub
}

func (r *b6SubRepoStub) ExtendExpiry(_ context.Context, id int64, newExpiresAt time.Time) error {
	if sub, ok := r.byID[id]; ok {
		sub.ExpiresAt = newExpiresAt
	}
	return nil
}

func (r *b6SubRepoStub) ResetUsageWindows(_ context.Context, id int64, resetDaily, resetWeekly, resetMonthly bool, dailyStart, periodicStart time.Time) error {
	if sub, ok := r.byID[id]; ok {
		if resetDaily {
			sub.DailyUsageUSD = 0
			sub.DailyWindowStart = &dailyStart
		}
		if resetWeekly {
			sub.WeeklyUsageUSD = 0
			sub.WeeklyWindowStart = &periodicStart
		}
		if resetMonthly {
			sub.MonthlyUsageUSD = 0
			sub.MonthlyWindowStart = &periodicStart
		}
	}
	return nil
}

func TestB14_SubscriptionService_PublishesCrossInstanceInvalidation(t *testing.T) {
	cache := &b6PubSubBillingCacheStub{}
	billingSvc := NewBillingCacheService(cache, nil, nil, nil, nil, nil, &config.Config{}, nil)
	t.Cleanup(billingSvc.Stop)

	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	subRepo := &b6SubRepoStub{subscriptionUserSubRepoStub: newSubscriptionUserSubRepoStub()}
	svc := NewSubscriptionService(
		&subscriptionGroupRepoStub{group: &Group{ID: 13, SubscriptionType: SubscriptionTypeSubscription}},
		subRepo,
		billingSvc,
		nil,
		nil,
	)
	svc.now = func() time.Time { return now }

	sub, err := svc.AssignSubscription(context.Background(), &AssignSubscriptionInput{UserID: 11, GroupID: 13, ValidityDays: 30})
	require.NoError(t, err)

	_, err = svc.ExtendSubscription(context.Background(), sub.ID, 10)
	require.NoError(t, err)

	_, err = svc.AdminResetQuota(context.Background(), sub.ID, true, false, false)
	require.NoError(t, err)

	cache.mu.Lock()
	published := append([]string(nil), cache.published...)
	cache.mu.Unlock()
	require.Equal(t, []string{"sub:11:13", "sub:11:13", "sub:11:13"}, published)
}

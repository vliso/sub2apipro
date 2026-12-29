//go:build unit

package service

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/stretchr/testify/require"
)

type dynamicQuotaToggleSettingRepo struct {
	mu          sync.Mutex
	values      map[string]string
	quotaReads  int
	disableOnAt int
}

func (s *dynamicQuotaToggleSettingRepo) Get(_ context.Context, key string) (*Setting, error) {
	v, err := s.GetValue(context.Background(), key)
	if err != nil {
		return nil, err
	}
	return &Setting{Key: key, Value: v}, nil
}

func (s *dynamicQuotaToggleSettingRepo) GetValue(_ context.Context, key string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if key == SettingKeyRegistrationEmailDomainQuotaEnabled && s.disableOnAt > 0 {
		s.quotaReads++
		if s.quotaReads >= s.disableOnAt {
			return "false", nil
		}
	}
	v, ok := s.values[key]
	if !ok {
		return "", ErrSettingNotFound
	}
	return v, nil
}

func (s *dynamicQuotaToggleSettingRepo) Set(context.Context, string, string) error { return nil }
func (s *dynamicQuotaToggleSettingRepo) GetMultiple(_ context.Context, keys []string) (map[string]string, error) {
	out := make(map[string]string, len(keys))
	for _, k := range keys {
		if v, err := s.GetValue(context.Background(), k); err == nil {
			out[k] = v
		}
	}
	return out, nil
}
func (s *dynamicQuotaToggleSettingRepo) SetMultiple(context.Context, map[string]string) error {
	return nil
}
func (s *dynamicQuotaToggleSettingRepo) GetAll(context.Context) (map[string]string, error) {
	return map[string]string{}, nil
}
func (s *dynamicQuotaToggleSettingRepo) Delete(context.Context, string) error { return nil }

type trackingUsernameEmailUserRepoStub struct {
	userRepoStub
	usernameTaken         bool
	existsByUsernameCalls int
}

func (s *trackingUsernameEmailUserRepoStub) ExistsByUsername(_ context.Context, _ string) (bool, error) {
	s.existsByUsernameCalls++
	return s.usernameTaken, nil
}

type trackingEmailCacheStub struct {
	emailCacheStub
	getCalls    int
	deleteCalls int
}

func (s *trackingEmailCacheStub) GetVerificationCode(ctx context.Context, email string) (*VerificationCodeData, error) {
	s.getCalls++
	return s.emailCacheStub.GetVerificationCode(ctx, email)
}

func (s *trackingEmailCacheStub) DeleteVerificationCode(ctx context.Context, email string) error {
	s.deleteCalls++
	s.data = nil
	return s.emailCacheStub.DeleteVerificationCode(ctx, email)
}

func TestRegister_RejectsNonWhitelistBeforeEnumeratingUsernameInvitationOrConsumingCode(t *testing.T) {
	userRepo := &trackingUsernameEmailUserRepoStub{
		usernameTaken: true,
	}
	redeemRepo := &redeemCodeRepoStub{}
	emailCache := &trackingEmailCacheStub{
		emailCacheStub: emailCacheStub{
			data: &VerificationCodeData{
				Code:      "654321",
				Attempts:  0,
				CreatedAt: time.Now().UTC(),
				ExpiresAt: time.Now().UTC().Add(15 * time.Minute),
			},
		},
	}

	svc := newOAuthEmailFlowAuthService(
		userRepo,
		redeemRepo,
		&refreshTokenCacheStub{},
		map[string]string{
			SettingKeyRegistrationEnabled:              "true",
			SettingKeyEmailVerifyEnabled:               "true",
			SettingKeyInvitationCodeEnabled:            "true",
			SettingKeyRegistrationEmailSuffixWhitelist: `["@qq.com"]`,
		},
		emailCache,
		nil,
	)

	// Even with a taken username and invalid invitation code, a disallowed email must be rejected
	// FIRST with ErrEmailSuffixNotAllowed without probing username or consuming the verification code.
	_, _, err := svc.RegisterWithUsernameAndVerification(
		context.Background(),
		"takenuser",
		"attacker@evil.example",
		"secret-123",
		"654321",
		"",
		"INVALID-INVITE",
		"",
	)
	require.ErrorIs(t, err, ErrEmailSuffixNotAllowed)
	require.Equal(t, "@qq.com", infraerrors.FromError(err).Metadata["allowed_suffixes"])
	require.Zero(t, userRepo.existsByUsernameCalls, "username availability must not be queried for disallowed email")
	require.Zero(t, emailCache.getCalls, "verification code must not be checked for disallowed email")
	require.Zero(t, emailCache.deleteCalls, "verification code must not be consumed when email suffix is rejected")
	require.Empty(t, userRepo.created)
}

func TestRegisterAndOAuthFlow_PreserveEmailSuffixNotAllowedOnGuardRace(t *testing.T) {
	newRaceSvc := func(t *testing.T, disableQuotaOnRead int) *AuthService {
		t.Helper()
		settingRepo := &dynamicQuotaToggleSettingRepo{
			values: map[string]string{
				SettingKeyRegistrationEnabled:                 "true",
				SettingKeyRegistrationEmailSuffixWhitelist:    `["@qq.com"]`,
				SettingKeyRegistrationEmailDomainQuotaEnabled: "true",
			},
			disableOnAt: disableQuotaOnRead,
		}
		cfg := &config.Config{
			JWT: config.JWTConfig{
				Secret:                   "test-secret",
				ExpireHour:               1,
				AccessTokenExpireMinutes: 60,
				RefreshTokenExpireDays:   7,
			},
			Default: config.DefaultConfig{
				UserBalance:     1.0,
				UserConcurrency: 1,
			},
		}
		settingSvc := NewSettingService(settingRepo, cfg)
		emailSvc := NewEmailService(settingRepo, &emailCacheStub{
			data: &VerificationCodeData{
				Code:      "246810",
				CreatedAt: time.Now().UTC(),
				ExpiresAt: time.Now().UTC().Add(15 * time.Minute),
			},
		})
		return NewAuthService(
			nil,
			&userRepoStub{nextID: 100},
			&redeemCodeRepoStub{},
			&refreshTokenCacheStub{},
			cfg,
			settingSvc,
			emailSvc,
			nil,
			nil,
			nil,
			nil,
			nil,
			nil,
		)
	}

	// Pre-check reads quota (1), validateRegistrationEmailQuota reads quota (2),
	// then createUserWithRegistrationEmailGuard reads quota (3 -> flips to "false")!
	// Previously all 3 entry points swallowed ErrEmailSuffixNotAllowed into ErrServiceUnavailable (503).
	t.Run("RegisterWithUsernameAndVerification", func(t *testing.T) {
		svc := newRaceSvc(t, 3)
		_, _, err := svc.RegisterWithUsernameAndVerification(
			context.Background(),
			"raceuser1",
			"race@custom.example",
			"secret-123",
			"",
			"",
			"",
			"",
		)
		require.ErrorIs(t, err, ErrEmailSuffixNotAllowed)
		require.Equal(t, "@qq.com", infraerrors.FromError(err).Metadata["allowed_suffixes"])
	})

	t.Run("RegisterOAuthEmailAccount", func(t *testing.T) {
		svc := newRaceSvc(t, 3)
		_, _, err := svc.RegisterOAuthEmailAccount(
			context.Background(),
			"race@custom.example",
			"secret-123",
			"246810",
			"",
			"oidc",
		)
		require.ErrorIs(t, err, ErrEmailSuffixNotAllowed)
		require.Equal(t, "@qq.com", infraerrors.FromError(err).Metadata["allowed_suffixes"])
	})

	t.Run("RegisterVerifiedOAuthEmailAccount", func(t *testing.T) {
		svc := newRaceSvc(t, 3)
		_, _, err := svc.RegisterVerifiedOAuthEmailAccount(
			context.Background(),
			"race@custom.example",
			"secret-123",
			"",
			"google",
		)
		require.ErrorIs(t, err, ErrEmailSuffixNotAllowed)
		require.Equal(t, "@qq.com", infraerrors.FromError(err).Metadata["allowed_suffixes"])
	})
}

func TestB06AndB08_SendVerifyCodePreCheck_OAuthRPMLimit_AndBindVerifyCodePreserved(t *testing.T) {
	settingRepo := &settingRepoStub{
		values: map[string]string{
			SettingKeyRegistrationEnabled:                 "true",
			SettingKeyRegistrationEmailSuffixWhitelist:    `["@qq.com"]`,
			SettingKeyRegistrationEmailDomainQuotaEnabled: "false",
			SettingKeyDefaultUserRPMLimit:                 "35",
		},
	}
	cfg := &config.Config{
		JWT: config.JWTConfig{
			Secret:                   "test-secret",
			ExpireHour:               1,
			AccessTokenExpireMinutes: 60,
			RefreshTokenExpireDays:   7,
		},
		Default: config.DefaultConfig{
			UserBalance:     1.0,
			UserConcurrency: 1,
		},
	}
	settingSvc := NewSettingService(settingRepo, cfg)

	// B-08a: SendVerifyCode & SendVerifyCodeAsync reject non-whitelist BEFORE querying user existence (prevents enumeration)
	userRepo := &trackingUsernameEmailUserRepoStub{
		userRepoStub: userRepoStub{
			nextID: 100,
			usersByEmail: map[string]*User{
				"boss@corp.com": {ID: 1, Email: "boss@corp.com", Status: StatusActive},
			},
		},
	}
	cacheStub := &trackingEmailCacheStub{
		emailCacheStub: emailCacheStub{
			data: &VerificationCodeData{
				Code:      "654321",
				CreatedAt: time.Now().UTC(),
				ExpiresAt: time.Now().UTC().Add(15 * time.Minute),
			},
		},
	}
	emailSvc := NewEmailService(settingRepo, cacheStub)
	svc := NewAuthService(
		nil,
		userRepo,
		&redeemCodeRepoStub{},
		&refreshTokenCacheStub{},
		cfg,
		settingSvc,
		emailSvc,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
	)

	err := svc.SendVerifyCode(context.Background(), "boss@corp.com")
	require.ErrorIs(t, err, ErrEmailSuffixNotAllowed)
	_, err = svc.SendVerifyCodeAsync(context.Background(), "boss@corp.com")
	require.ErrorIs(t, err, ErrEmailSuffixNotAllowed)

	// B-06a: RegisterOAuthEmailAccount applies configured default RPMLimit
	_, createdUser, err := svc.RegisterOAuthEmailAccount(
		context.Background(),
		"newuser@qq.com",
		"password-123",
		"654321",
		"",
		"oidc",
	)
	require.NoError(t, err)
	require.NotNil(t, createdUser)
	require.Equal(t, 35, createdUser.RPMLimit)

	// B-08b: BindEmailIdentity with wrong current password does NOT burn the email verification code
	hash, hashErr := svc.HashPassword("correct-password")
	require.NoError(t, hashErr)
	existing := &User{
		ID:           200,
		Email:        "old@qq.com",
		PasswordHash: hash,
		Status:       StatusActive,
	}
	userRepo.usersByID = map[int64]*User{200: existing}
	cacheStub.data = &VerificationCodeData{
		Code:      "888999",
		CreatedAt: time.Now().UTC(),
		ExpiresAt: time.Now().UTC().Add(15 * time.Minute),
	}
	cacheStub.getCalls = 0
	cacheStub.deleteCalls = 0

	_, err = svc.BindEmailIdentity(context.Background(), 200, "bound@qq.com", "888999", "wrong-password")
	require.ErrorIs(t, err, ErrPasswordIncorrect)
	require.Zero(t, cacheStub.deleteCalls, "wrong current password must not consume verification code")
	require.NotNil(t, cacheStub.data, "verification code must remain intact for retry")

	// Retrying with the exact same verification code and correct password succeeds
	updated, err := svc.BindEmailIdentity(context.Background(), 200, "bound@qq.com", "888999", "correct-password")
	require.NoError(t, err)
	require.Equal(t, "bound@qq.com", updated.Email)
}

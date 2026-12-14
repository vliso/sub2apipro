//go:build unit

package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

type securityPhoneRepo struct {
	vsveAuthUserRepoStub
	phones   map[string]int64
	setErr   error
	setCalls int
	deletes  int
}

func (r *securityPhoneRepo) GetByPhone(ctx context.Context, phone string) (*User, error) {
	if id := r.phones[phone]; id != 0 {
		return r.GetByID(ctx, id)
	}
	return nil, ErrUserNotFound
}
func (r *securityPhoneRepo) SetPhone(_ context.Context, id int64, phone string) error {
	r.setCalls++
	if r.setErr != nil {
		return r.setErr
	}
	r.phones[phone] = id
	return nil
}
func (r *securityPhoneRepo) Delete(_ context.Context, id int64) error {
	r.deletes++
	for i, u := range r.users {
		if u.ID == id {
			r.users = append(r.users[:i], r.users[i+1:]...)
			break
		}
	}
	return nil
}
func securityAuth(repo UserRepository) *AuthService {
	cfg := &config.Config{JWT: config.JWTConfig{Secret: "test-secret-only-not-for-production", ExpireHour: 1, RefreshTokenExpireDays: 1}}
	settings := NewSettingService(&vsveSettingRepoStub{data: map[string]string{SettingKeyRegistrationEnabled: "true", SettingKeyEmailVerifyEnabled: "false", SettingKeyPasswordMinLength: "8", SettingKeyPasswordMaxLength: "128"}}, cfg)
	s := NewAuthService(nil, repo, nil, nil, cfg, settings, nil, nil, nil, nil, nil, nil, nil)
	s.refreshTokenCache = &refreshTokenCacheStub{}
	return s
}
func TestSecurityPhoneReservedIdentity(t *testing.T) {
	s := securityAuth(&vsveAuthUserRepoStub{})
	for _, email := range []string{"phone_13800138000@phone.vsve.local", " PHONE_13800138000@PHONE.VSVE.LOCAL "} {
		require.True(t, isReservedEmail(email))
		require.False(t, hasBindableEmailIdentitySubject(email))
		_, _, err := s.RegisterWithUsernameAndVerification(context.Background(), "attacker", email, "Password123", "", "", "", "")
		require.ErrorIs(t, err, ErrEmailReserved)
	}
}
func TestSecurityPhoneNeverAdoptsPlaceholderEmail(t *testing.T) {
	ctx := context.Background()
	r := &securityPhoneRepo{phones: map[string]int64{}}
	s := securityAuth(r)
	attacker := &User{Email: "phone_13800138000@phone.vsve.local", Username: "attacker", Status: StatusActive}
	require.NoError(t, attacker.SetPassword("Attacker123"))
	require.NoError(t, r.Create(ctx, attacker))
	tokens, u, err := s.LoginOrRegisterByPhoneWithTokenPair(ctx, "13800138000", "", "", "")
	require.NoError(t, err)
	require.NotEmpty(t, tokens.AccessToken)
	require.NotEqual(t, attacker.ID, u.ID)
	_, again, err := s.LoginOrRegisterByPhoneWithTokenPair(ctx, "13800138000", "", "", "")
	require.NoError(t, err)
	require.Equal(t, u.ID, again.ID)
	require.Len(t, r.users, 2)
	require.Equal(t, 1, r.setCalls)
}
func TestSecurityPhoneWriteFailureDoesNotIssueTokens(t *testing.T) {
	r := &securityPhoneRepo{phones: map[string]int64{}, setErr: errors.New("write failed")}
	s := securityAuth(r)
	tokens, u, err := s.LoginOrRegisterByPhoneWithTokenPair(context.Background(), "13800138001", "", "", "")
	require.ErrorIs(t, err, ErrServiceUnavailable)
	require.Nil(t, tokens)
	require.Nil(t, u)
	require.Equal(t, 1, r.setCalls)
	require.Equal(t, 1, r.deletes)
	require.Empty(t, r.users)
}
func TestSecurityPasswordByteBoundary(t *testing.T) {
	s := securityAuth(&vsveAuthUserRepoStub{})
	for _, tc := range []struct {
		password string
		valid    bool
	}{
		{strings.Repeat("a", 71), true}, {strings.Repeat("a", 72), true}, {strings.Repeat("a", 73), false},
		{strings.Repeat("😀", 18), true}, {strings.Repeat("😀", 19), false},
	} {
		err := s.ValidateConfiguredPasswordLength(context.Background(), tc.password)
		if tc.valid {
			require.NoError(t, err)
			_, err = s.HashPassword(tc.password)
			require.NoError(t, err)
		} else {
			require.Error(t, err)
		}
	}
}
func TestSecurityConfiguredPasswordChange(t *testing.T) {
	u := &User{ID: 7, Status: StatusActive}
	require.NoError(t, u.SetPassword("CurrentPassword123"))
	original := u.PasswordHash
	svc := NewUserService(&mockUserRepo{getByIDUser: u}, &vsveSettingRepoStub{data: map[string]string{SettingKeyPasswordMinLength: "12", SettingKeyPasswordMaxLength: "20"}}, nil, nil)
	err := svc.ChangePassword(context.Background(), 7, ChangePasswordRequest{CurrentPassword: "CurrentPassword123", NewPassword: "123456"})
	require.Error(t, err)
	require.Equal(t, original, u.PasswordHash)
}

type securityOAuthRepo struct {
	vsveAuthUserRepoStub
	attempts int
}

func (r *securityOAuthRepo) Create(ctx context.Context, u *User) error {
	r.attempts++
	if strings.EqualFold(u.Username, "alice") {
		return ErrUsernameExists
	}
	return r.vsveAuthUserRepoStub.Create(ctx, u)
}
func TestSecurityOAuthUsernameConflictGetsUniqueName(t *testing.T) {
	r := &securityOAuthRepo{}
	s := securityAuth(r)
	u := &User{Email: "new@example.com", Username: "Alice", Status: StatusActive}
	require.NoError(t, s.createOAuthUser(context.Background(), u))
	require.Equal(t, 2, r.attempts)
	require.True(t, strings.HasPrefix(u.Username, "Alice_"))
	_, err := ValidateRegistrationUsername(u.Username)
	require.NoError(t, err)
}

func TestSecurityResetRejectsOversizePasswordWithoutConsumingToken(t *testing.T) {
	s := securityAuth(&vsveAuthUserRepoStub{})
	settings := s.settingService.settingRepo.(*vsveSettingRepoStub)
	settings.data[SettingKeyEmailVerifyEnabled] = "true"
	settings.data[SettingKeyPasswordResetEnabled] = "true"
	cache := &resetTokenCacheStub{stored: &PasswordResetTokenData{Token: hashPasswordResetToken("reset-token")}}
	s.emailService = NewEmailService(nil, cache)
	err := s.ResetPassword(context.Background(), "user@example.com", "reset-token", strings.Repeat("a", 73))
	require.Error(t, err)
	require.Empty(t, cache.consumedHash)
	require.NotNil(t, cache.stored)
	require.Equal(t, "geetest_onelogin", inferLegacySignupSource("phone_1234567"+PhoneSyntheticEmailDomain))
}

func TestSecurityAdminPasswordChangesUseConfiguredPolicy(t *testing.T) {
	settings := NewSettingService(&vsveSettingRepoStub{data: map[string]string{SettingKeyPasswordMinLength: "12", SettingKeyPasswordMaxLength: "20"}}, nil)
	svc := &adminServiceImpl{settingService: settings}
	_, err := svc.CreateUser(context.Background(), &CreateUserInput{Email: "new@example.com", Password: "12345678"})
	require.Error(t, err)
	_, err = svc.UpdateUser(context.Background(), 7, &UpdateUserInput{Password: "12345678"})
	require.Error(t, err)
}

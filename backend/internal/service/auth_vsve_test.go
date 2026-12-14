//go:build unit

package service

import (
	"context"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

type vsveAuthUserRepoStub struct {
	mockUserRepo
	users []*User
}

func (r *vsveAuthUserRepoStub) Create(_ context.Context, u *User) error {
	u.ID = int64(len(r.users) + 1)
	cp := *u
	r.users = append(r.users, &cp)
	return nil
}

func (r *vsveAuthUserRepoStub) CreateWithEmailAliasGuard(ctx context.Context, u *User) error {
	return r.Create(ctx, u)
}

func (r *vsveAuthUserRepoStub) GetByID(_ context.Context, id int64) (*User, error) {
	for _, u := range r.users {
		if u.ID == id {
			cp := *u
			return &cp, nil
		}
	}
	return nil, ErrUserNotFound
}

func (r *vsveAuthUserRepoStub) GetByEmail(_ context.Context, email string) (*User, error) {
	target := strings.ToLower(strings.TrimSpace(email))
	for _, u := range r.users {
		if strings.ToLower(strings.TrimSpace(u.Email)) == target {
			cp := *u
			return &cp, nil
		}
	}
	return nil, ErrUserNotFound
}

func (r *vsveAuthUserRepoStub) GetByUsername(_ context.Context, username string) (*User, error) {
	target := strings.ToLower(strings.TrimSpace(username))
	if target == "" {
		return nil, ErrUserNotFound
	}
	for _, u := range r.users {
		if strings.TrimSpace(u.Username) != "" && strings.ToLower(strings.TrimSpace(u.Username)) == target {
			cp := *u
			return &cp, nil
		}
	}
	return nil, ErrUserNotFound
}

func (r *vsveAuthUserRepoStub) ExistsByUsername(ctx context.Context, username string) (bool, error) {
	_, err := r.GetByUsername(ctx, username)
	if err == nil {
		return true, nil
	}
	return false, nil
}

func (r *vsveAuthUserRepoStub) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	_, err := r.GetByEmail(ctx, email)
	return err == nil, nil
}

func (r *vsveAuthUserRepoStub) ExistsByEmailAlias(ctx context.Context, email string) (bool, error) {
	return r.ExistsByEmail(ctx, email)
}

type vsveSettingRepoStub struct {
	data map[string]string
}

func (s *vsveSettingRepoStub) Get(_ context.Context, key string) (*Setting, error) {
	if v, ok := s.data[key]; ok {
		return &Setting{Key: key, Value: v}, nil
	}
	return nil, ErrSettingNotFound
}

func (s *vsveSettingRepoStub) GetValue(_ context.Context, key string) (string, error) {
	if v, ok := s.data[key]; ok {
		return v, nil
	}
	return "", ErrSettingNotFound
}

func (s *vsveSettingRepoStub) Set(_ context.Context, key, value string) error {
	s.data[key] = value
	return nil
}

func (s *vsveSettingRepoStub) GetMultiple(_ context.Context, keys []string) (map[string]string, error) {
	out := make(map[string]string, len(keys))
	for _, k := range keys {
		if v, ok := s.data[k]; ok {
			out[k] = v
		}
	}
	return out, nil
}

func (s *vsveSettingRepoStub) SetMultiple(_ context.Context, settings map[string]string) error {
	for k, v := range settings {
		s.data[k] = v
	}
	return nil
}

func (s *vsveSettingRepoStub) GetAll(_ context.Context) (map[string]string, error) {
	out := make(map[string]string, len(s.data))
	for k, v := range s.data {
		out[k] = v
	}
	return out, nil
}

func (s *vsveSettingRepoStub) Delete(_ context.Context, key string) error {
	delete(s.data, key)
	return nil
}

func TestValidateRegistrationUsername(t *testing.T) {
	u, err := ValidateRegistrationUsername("  vsve_dev-01 ")
	require.NoError(t, err)
	require.Equal(t, "vsve_dev-01", u)

	_, err = ValidateRegistrationUsername("ab")
	require.ErrorIs(t, err, ErrInvalidUsername)

	_, err = ValidateRegistrationUsername("admin@admin.com")
	require.ErrorIs(t, err, ErrInvalidUsername)

	_, err = ValidateRegistrationUsername("bad space")
	require.ErrorIs(t, err, ErrInvalidUsername)
}

func TestVSVEAuth_RegisterAndMixedLogin(t *testing.T) {
	ctx := context.Background()
	userRepo := &vsveAuthUserRepoStub{}
	settingRepo := &vsveSettingRepoStub{
		data: map[string]string{
			SettingKeyRegistrationEnabled: "true",
			SettingKeyEmailVerifyEnabled:  "false",
			SettingKeyLoginAllowUsername:  "true",
			SettingKeyPasswordMinLength:   "8",
			SettingKeyPasswordMaxLength:   "20",
		},
	}
	cfg := &config.Config{
		JWT: config.JWTConfig{
			Secret:     "unit-test-jwt-secret-key-32-bytes!!",
			ExpireHour: 24,
		},
	}
	settingSvc := NewSettingService(settingRepo, cfg)
	authSvc := NewAuthService(nil, userRepo, nil, nil, cfg, settingSvc, nil, nil, nil, nil, nil, nil, nil)

	// 1. Password shorter than configured 8 chars is rejected on registration.
	_, _, err := authSvc.RegisterWithUsernameAndVerification(ctx, "alice_01", "alice@example.com", "1234567", "", "", "", "")
	require.Error(t, err)
	require.Contains(t, err.Error(), "between 8 and 20")

	// 2. Valid 8-20 char registration with username succeeds.
	token, created, err := authSvc.RegisterWithUsernameAndVerification(ctx, "Alice_01", "alice@example.com", "SecurePass12", "", "", "", "")
	require.NoError(t, err)
	require.NotEmpty(t, token)
	require.Equal(t, "Alice_01", created.Username)

	// 3. Duplicate case-insensitive username is rejected.
	_, _, err = authSvc.RegisterWithUsernameAndVerification(ctx, "alice_01", "other@example.com", "SecurePass12", "", "", "", "")
	require.ErrorIs(t, err, ErrUsernameExists)

	// 4. Login works with case-insensitive username AND with email.
	tokByUsername, u1, err := authSvc.Login(ctx, "alice_01", "SecurePass12")
	require.NoError(t, err)
	require.NotEmpty(t, tokByUsername)
	require.Equal(t, created.ID, u1.ID)

	tokByEmail, u2, err := authSvc.Login(ctx, "ALICE@example.com", "SecurePass12")
	require.NoError(t, err)
	require.NotEmpty(t, tokByEmail)
	require.Equal(t, created.ID, u2.ID)

	// 5. Legacy 6-char password account (e.g. admin@admin.com / 123456) continues to log in without being blocked.
	legacyHash, err := authSvc.HashPassword("123456")
	require.NoError(t, err)
	_ = userRepo.Create(ctx, &User{
		Email:        "admin@admin.com",
		Username:     "admin",
		PasswordHash: legacyHash,
		Role:         RoleAdmin,
		Status:       StatusActive,
	})
	_, adminUser, err := authSvc.Login(ctx, "admin", "123456")
	require.NoError(t, err)
	require.Equal(t, "admin@admin.com", adminUser.Email)

	// 6. Disabling login_allow_username blocks username login while keeping email login active.
	settingRepo.data[SettingKeyLoginAllowUsername] = "false"
	_, _, err = authSvc.Login(ctx, "admin", "123456")
	require.ErrorIs(t, err, ErrUsernameLoginDisabled)

	_, _, err = authSvc.Login(ctx, "admin@admin.com", "123456")
	require.NoError(t, err)
}

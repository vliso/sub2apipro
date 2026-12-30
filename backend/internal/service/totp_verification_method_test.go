//go:build unit

package service

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"testing"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/pquerna/otp/totp"
	"github.com/stretchr/testify/require"
)

const testTotpSecret = "JBSWY3DPEHPK3PXP"

// totpVMUserRepoStub 仅实现 TOTP 验证方式测试所需方法；未桩方法调用即 panic（嵌入 nil 接口）。
type totpVMUserRepoStub struct {
	UserRepository
	user          *User
	totpDisabled  bool
	disableCalled bool
}

func (s *totpVMUserRepoStub) GetByID(ctx context.Context, id int64) (*User, error) {
	if s.user == nil {
		return nil, errors.New("user not found")
	}
	return s.user, nil
}

func (s *totpVMUserRepoStub) DisableTotp(ctx context.Context, userID int64) error {
	s.disableCalled = true
	s.totpDisabled = true
	return nil
}

type totpVMSettingRepoStub struct {
	SettingRepository
	values map[string]string
}

func (s *totpVMSettingRepoStub) GetValue(ctx context.Context, key string) (string, error) {
	v, ok := s.values[key]
	if !ok {
		return "", errors.New("setting not found")
	}
	return v, nil
}

type totpVMEncryptorStub struct{}

func (totpVMEncryptorStub) Encrypt(plaintext string) (string, error)  { return plaintext, nil }
func (totpVMEncryptorStub) Decrypt(ciphertext string) (string, error) { return ciphertext, nil }

type totpVMCacheStub struct {
	mu             sync.Mutex
	attempts       map[int64]int
	getAttemptsErr error
	claimErr       error
	claimedCodes   map[string]struct{}
	loginSessions  map[string]*TotpLoginSession
	stepUpGrants   map[int64]map[string]bool
	revokedUserIDs []int64
}

func newTotpVMCacheStub() *totpVMCacheStub {
	return &totpVMCacheStub{
		attempts:      map[int64]int{},
		claimedCodes:  map[string]struct{}{},
		loginSessions: map[string]*TotpLoginSession{},
		stepUpGrants:  map[int64]map[string]bool{},
	}
}

func (c *totpVMCacheStub) GetSetupSession(context.Context, int64) (*TotpSetupSession, error) {
	return nil, nil
}
func (c *totpVMCacheStub) SetSetupSession(context.Context, int64, *TotpSetupSession, time.Duration) error {
	return nil
}
func (c *totpVMCacheStub) DeleteSetupSession(context.Context, int64) error { return nil }

func (c *totpVMCacheStub) GetLoginSession(_ context.Context, tempToken string) (*TotpLoginSession, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.loginSessions[tempToken], nil
}

func (c *totpVMCacheStub) SetLoginSession(_ context.Context, tempToken string, session *TotpLoginSession, _ time.Duration) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.loginSessions[tempToken] = session
	return nil
}

func (c *totpVMCacheStub) DeleteLoginSession(_ context.Context, tempToken string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.loginSessions, tempToken)
	return nil
}

func (c *totpVMCacheStub) ConsumeLoginSession(_ context.Context, tempToken string) (*TotpLoginSession, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	sess := c.loginSessions[tempToken]
	delete(c.loginSessions, tempToken)
	return sess, nil
}

func (c *totpVMCacheStub) IncrementVerifyAttempts(_ context.Context, userID int64) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.attempts[userID]++
	return c.attempts[userID], nil
}

func (c *totpVMCacheStub) GetVerifyAttempts(_ context.Context, userID int64) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.getAttemptsErr != nil {
		return 0, c.getAttemptsErr
	}
	return c.attempts[userID], nil
}

func (c *totpVMCacheStub) ClearVerifyAttempts(_ context.Context, userID int64) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.attempts, userID)
	return nil
}

func (c *totpVMCacheStub) ClaimTotpCode(_ context.Context, userID int64, code string, _ time.Duration) (bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.claimErr != nil {
		return false, c.claimErr
	}
	key := fmt.Sprintf("%d:%s", userID, code)
	if _, exists := c.claimedCodes[key]; exists {
		return false, nil
	}
	c.claimedCodes[key] = struct{}{}
	return true, nil
}

func (c *totpVMCacheStub) SetStepUpGrant(_ context.Context, userID int64, sessionKey string, _ time.Duration) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.stepUpGrants[userID] == nil {
		c.stepUpGrants[userID] = map[string]bool{}
	}
	c.stepUpGrants[userID][sessionKey] = true
	return nil
}

func (c *totpVMCacheStub) HasStepUpGrant(_ context.Context, userID int64, sessionKey string) (bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.stepUpGrants[userID][sessionKey], nil
}

func (c *totpVMCacheStub) RevokeStepUpGrants(_ context.Context, userID int64) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.stepUpGrants, userID)
	c.revokedUserIDs = append(c.revokedUserIDs, userID)
	return nil
}

func newTotpVMService(t *testing.T, user *User, emailVerifyEnabled bool) (*TotpService, *totpVMUserRepoStub, *totpVMCacheStub) {
	t.Helper()
	userRepo := &totpVMUserRepoStub{user: user}
	values := map[string]string{}
	if emailVerifyEnabled {
		values[SettingKeyEmailVerifyEnabled] = "true"
	}
	settingSvc := NewSettingService(&totpVMSettingRepoStub{values: values}, nil)
	cache := newTotpVMCacheStub()
	return NewTotpService(userRepo, totpVMEncryptorStub{}, cache, settingSvc, nil, nil), userRepo, cache
}

func TestGetVerificationMethodAdminAlwaysPassword(t *testing.T) {
	admin := &User{ID: 1, Email: "admin@example.com", Role: RoleAdmin}
	svc, _, _ := newTotpVMService(t, admin, true)

	method, err := svc.GetVerificationMethod(context.Background(), admin.ID)
	require.NoError(t, err)
	require.Equal(t, "password", method.Method)
}

func TestGetVerificationMethodRegularUserFollowsEmailVerifySetting(t *testing.T) {
	user := &User{ID: 2, Email: "user@example.com", Role: RoleUser}

	svcEmailOn, _, _ := newTotpVMService(t, user, true)
	method, err := svcEmailOn.GetVerificationMethod(context.Background(), user.ID)
	require.NoError(t, err)
	require.Equal(t, "email", method.Method)

	svcEmailOff, _, _ := newTotpVMService(t, user, false)
	method, err = svcEmailOff.GetVerificationMethod(context.Background(), user.ID)
	require.NoError(t, err)
	require.Equal(t, "password", method.Method)
}

func TestTotpDisableAdminUsesPasswordAndRequiresValidTotpCodeAndRevokesStepUp(t *testing.T) {
	secret := testTotpSecret
	admin := &User{ID: 1, Email: "admin@example.com", Role: RoleAdmin, TotpEnabled: true, TotpSecretEncrypted: &secret}
	require.NoError(t, admin.SetPassword("correct-password"))
	svc, userRepo, cache := newTotpVMService(t, admin, true)
	require.NoError(t, cache.SetStepUpGrant(context.Background(), admin.ID, "sess-1", time.Minute))

	validCode, err := totp.GenerateCode(secret, time.Now())
	require.NoError(t, err)

	// 缺密码 → 要求密码（而非邮箱验证码）。
	err = svc.Disable(context.Background(), admin.ID, "", "", validCode)
	require.ErrorIs(t, err, ErrPasswordRequired)

	// 密码错误 → 拒绝。
	err = svc.Disable(context.Background(), admin.ID, "", "wrong-password", validCode)
	require.ErrorIs(t, err, ErrPasswordIncorrect)

	// 密码正确但 TOTP 验证码错误/缺失 → 拒绝停用（防止密码泄露直接拆掉 2FA）。
	err = svc.Disable(context.Background(), admin.ID, "", "correct-password", "000000")
	require.ErrorIs(t, err, ErrTotpInvalidCode)
	require.False(t, userRepo.disableCalled)

	// 密码正确 + 有效 TOTP 码 → 成功停用且立刻吊销 Step-Up 授权。
	err = svc.Disable(context.Background(), admin.ID, "", "correct-password", validCode)
	require.NoError(t, err)
	require.True(t, userRepo.disableCalled)
	hasGrant, err := cache.HasStepUpGrant(context.Background(), admin.ID, "sess-1")
	require.NoError(t, err)
	require.False(t, hasGrant)
	require.Contains(t, cache.revokedUserIDs, admin.ID)
}

func TestTotpDisableRegularUserStillRequiresEmailCode(t *testing.T) {
	secret := testTotpSecret
	user := &User{ID: 2, Email: "user@example.com", Role: RoleUser, TotpEnabled: true, TotpSecretEncrypted: &secret}
	require.NoError(t, user.SetPassword("whatever"))
	svc, _, _ := newTotpVMService(t, user, true)

	validCode, err := totp.GenerateCode(secret, time.Now())
	require.NoError(t, err)

	err = svc.Disable(context.Background(), user.ID, "", "whatever", validCode)
	require.ErrorIs(t, err, ErrVerifyCodeRequired)
}

func TestTotpVerifyCode_FailClosedWhenCacheUnavailable(t *testing.T) {
	secret := testTotpSecret
	user := &User{ID: 3, Email: "u3@example.com", Role: RoleUser, TotpEnabled: true, TotpSecretEncrypted: &secret}
	validCode, err := totp.GenerateCode(secret, time.Now())
	require.NoError(t, err)

	t.Run("nil cache fails closed with 503", func(t *testing.T) {
		settingSvc := NewSettingService(&totpVMSettingRepoStub{values: map[string]string{}}, nil)
		svc := NewTotpService(&totpVMUserRepoStub{user: user}, totpVMEncryptorStub{}, nil, settingSvc, nil, nil)
		err := svc.VerifyCode(context.Background(), user.ID, validCode)
		require.Error(t, err)
		require.Equal(t, http.StatusServiceUnavailable, infraerrors.Code(err))
		require.Equal(t, "TOTP_RATE_LIMIT_UNAVAILABLE", infraerrors.Reason(err))
	})

	t.Run("GetVerifyAttempts error fails closed with 503", func(t *testing.T) {
		svc, _, cache := newTotpVMService(t, user, false)
		cache.getAttemptsErr = errors.New("redis down")
		err := svc.VerifyCode(context.Background(), user.ID, validCode)
		require.Error(t, err)
		require.Equal(t, http.StatusServiceUnavailable, infraerrors.Code(err))
		require.Equal(t, "TOTP_RATE_LIMIT_UNAVAILABLE", infraerrors.Reason(err))
	})
}

func TestTotpVerifyCode_RejectsSameCodeReplayAndClaimErrors(t *testing.T) {
	secret := testTotpSecret
	user := &User{ID: 4, Email: "u4@example.com", Role: RoleUser, TotpEnabled: true, TotpSecretEncrypted: &secret}
	validCode, err := totp.GenerateCode(secret, time.Now())
	require.NoError(t, err)

	svc, _, cache := newTotpVMService(t, user, false)
	require.NoError(t, svc.VerifyCode(context.Background(), user.ID, validCode))

	// 同一窗口内重复使用同一个 6 位码必须被拒绝
	err = svc.VerifyCode(context.Background(), user.ID, validCode)
	require.ErrorIs(t, err, ErrTotpInvalidCode)

	// ClaimTotpCode 缓存故障必须 fail-closed 503
	cache.claimErr = errors.New("redis timeout")
	err = svc.VerifyCode(context.Background(), user.ID, validCode)
	require.Error(t, err)
	require.Equal(t, http.StatusServiceUnavailable, infraerrors.Code(err))
	require.Equal(t, "TOTP_RATE_LIMIT_UNAVAILABLE", infraerrors.Reason(err))
}

func TestTotpConsumeLoginSession_AtomicSingleUse(t *testing.T) {
	user := &User{ID: 5, Email: "u5@example.com", Role: RoleUser, TotpEnabled: true}
	svc, _, _ := newTotpVMService(t, user, false)

	tempToken, err := svc.CreateLoginSession(context.Background(), user.ID, user.Email)
	require.NoError(t, err)
	require.NotEmpty(t, tempToken)

	first, err := svc.ConsumeLoginSession(context.Background(), tempToken)
	require.NoError(t, err)
	require.Equal(t, user.ID, first.UserID)

	second, err := svc.ConsumeLoginSession(context.Background(), tempToken)
	require.NoError(t, err)
	require.Nil(t, second, "second ConsumeLoginSession must return nil so temp_token cannot be replayed")
}

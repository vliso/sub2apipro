package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
)

var (
	// ErrUsernameExists 表示用户名已被其他活跃用户占用（大小写无关）。
	ErrUsernameExists = infraerrors.Conflict("USERNAME_EXISTS", "username already exists")
	// ErrInvalidUsername 表示注册或修改的用户名不符合命名规范（3~32位字母/数字/下划线/连字符，且禁含 @）。
	ErrInvalidUsername = infraerrors.BadRequest(
		"INVALID_USERNAME",
		"username must be 3-32 characters (letters, numbers, underscore, or hyphen) and cannot contain '@'",
	)
	// ErrUsernameLoginDisabled 表示后台已关闭“用户名或邮箱混合登录”，仅允许邮箱登录。
	ErrUsernameLoginDisabled = infraerrors.BadRequest(
		"USERNAME_LOGIN_DISABLED",
		"username login is disabled, please sign in with your email address",
	)
)

// registrationUsernamePattern 严格约束新注册用户名：3~32 位 ASCII 字母、数字、下划线或连字符，与含 '@' 的邮箱空间完全隔离。
var registrationUsernamePattern = regexp.MustCompile(`^[A-Za-z0-9_-]{3,32}$`)

// UsernameLookupRepository 扩展用户名大小写无关查询与存在性检查能力。
// 由 *repository.userRepository 实现；保持原 UserRepository 接口签名兼容既有测试桩。
type UsernameLookupRepository interface {
	GetByUsername(ctx context.Context, username string) (*User, error)
	ExistsByUsername(ctx context.Context, username string) (bool, error)
}

// ValidateRegistrationUsername 校验并清理新注册或变更的用户名。
func ValidateRegistrationUsername(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || strings.Contains(trimmed, "@") || !registrationUsernamePattern.MatchString(trimmed) {
		return "", ErrInvalidUsername
	}
	return trimmed, nil
}

// ValidateConfiguredPasswordLength 根据后台系统设置校验新注册/改密/重置密码长度。
// 注意：仅用于设置新密码路径，绝不拦截存量账号的历史密码登录。
func (s *AuthService) ValidateConfiguredPasswordLength(ctx context.Context, password string) error {
	var settings *SettingService
	if s != nil {
		settings = s.settingService
	}
	return validateConfiguredPassword(ctx, settings, password)
}

func validateConfiguredPassword(ctx context.Context, settings *SettingService, password string) error {
	if err := validatePasswordBytes(password); err != nil {
		return err
	}
	minLen, maxLen := settings.GetPasswordLengthBounds(ctx)
	charCount := utf8.RuneCountInString(password)
	if charCount < minLen || charCount > maxLen {
		return infraerrors.BadRequest(
			"INVALID_PASSWORD_LENGTH",
			fmt.Sprintf("password length must be between %d and %d characters", minLen, maxLen),
		)
	}
	return nil
}

// VerifyCaptchaForAction 按具体认证动作（登录 / 发验证码 / 注册 / 重置密码）检查是否需要并执行真人验证。
func (s *AuthService) VerifyCaptchaForAction(ctx context.Context, action CaptchaAction, proof CaptchaProof, remoteIP string) error {
	forceTurnstile := s != nil && s.cfg != nil && s.cfg.Server.Mode == "release" && s.cfg.Turnstile.Required
	if !forceTurnstile && s != nil && s.settingService != nil {
		if !s.settingService.IsCaptchaRequiredForAction(ctx, action) {
			return nil
		}
	}
	return s.VerifyCaptcha(ctx, proof, remoteIP)
}

// lookupUserByLoginIdentifier 根据登录标识符是否包含 '@' 分流至邮箱查询或用户名查询。
func (s *AuthService) lookupUserByLoginIdentifier(ctx context.Context, identifier string) (*User, error) {
	cleaned := strings.TrimSpace(identifier)
	if cleaned == "" {
		return nil, ErrInvalidCredentials
	}
	if strings.Contains(cleaned, "@") {
		return s.userRepo.GetByEmail(ctx, cleaned)
	}
	if s.settingService != nil && !s.settingService.IsLoginAllowUsernameEnabled(ctx) {
		return nil, ErrUsernameLoginDisabled
	}
	usernameRepo, ok := s.userRepo.(UsernameLookupRepository)
	if !ok {
		return nil, ErrUserNotFound
	}
	return usernameRepo.GetByUsername(ctx, cleaned)
}

// ensureUsernameAvailable 在写入前检查非空用户名是否已被占用。
func (s *AuthService) ensureUsernameAvailable(ctx context.Context, username string) error {
	if username == "" {
		return nil
	}
	usernameRepo, ok := s.userRepo.(UsernameLookupRepository)
	if !ok {
		return nil
	}
	exists, err := usernameRepo.ExistsByUsername(ctx, username)
	if err != nil {
		logger.LegacyPrintf("service.auth", "[Auth] Database error checking username exists: %v", err)
		return ErrServiceUnavailable
	}
	if exists {
		return ErrUsernameExists
	}
	return nil
}

func isUsernameUniquePersistenceError(err error) bool {
	return errors.Is(err, ErrUsernameExists)
}

// bcrypt accepts at most 72 bytes, independently of the configured character limit.
func validatePasswordBytes(password string) error {
	if len(password) > 72 {
		return infraerrors.BadRequest("PASSWORD_TOO_LONG", "password must not exceed 72 UTF-8 bytes")
	}
	return nil
}

// createOAuthUser retries only username conflicts. The repository remains the
// authority for uniqueness, including concurrent signups.
func (s *AuthService) createOAuthUser(ctx context.Context, user *User) error {
	base, err := ValidateRegistrationUsername(user.Username)
	if err != nil {
		base = "user"
	}
	user.Username = base
	for attempt := 0; attempt < 5; attempt++ {
		err = s.userRepo.Create(ctx, user)
		if !errors.Is(err, ErrUsernameExists) {
			return err
		}
		tag, randomErr := randomHexString(6)
		if randomErr != nil {
			return ErrServiceUnavailable
		}
		prefix := base
		if len(prefix) > 19 {
			prefix = prefix[:19]
		}
		user.Username = prefix + "_" + tag
	}
	return ErrUsernameExists
}

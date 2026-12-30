//go:build unit

package service_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	dbuser "github.com/Wei-Shaw/sub2api/ent/user"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestLoginOrRegisterVerifiedEmailOAuth_ExistingBoundNonWhitelistUserCanStillSignIn(t *testing.T) {
	svc, repo, client := newAuthServiceForEmailBindWithRefreshCache(t, map[string]string{
		service.SettingKeyRegistrationEnabled:              "true",
		service.SettingKeyRegistrationEmailSuffixWhitelist: `["@qq.com"]`,
	}, nil, nil, newEmailBindRefreshTokenCacheStub())
	ctx := context.Background()

	existing := &service.User{
		Email:        "legacy.user@163.com",
		Username:     "legacyuser",
		PasswordHash: "hash",
		Role:         service.RoleUser,
		Status:       service.StatusActive,
		Concurrency:  1,
	}
	require.NoError(t, repo.Create(ctx, existing))
	_, err := client.AuthIdentity.Create().
		SetUserID(existing.ID).
		SetProviderType("github").
		SetProviderKey("github").
		SetProviderSubject("gh-legacy-163").
		SetMetadata(map[string]any{"email": "legacy.user@163.com"}).
		Save(ctx)
	require.NoError(t, err)

	tokens, user, err := svc.LoginOrRegisterVerifiedEmailOAuth(ctx, service.EmailOAuthIdentityInput{
		ProviderType:    "github",
		ProviderSubject: "gh-legacy-163",
		Email:           "legacy.user@163.com",
		EmailVerified:   true,
		Username:        "legacyuser",
	})
	require.NoError(t, err)
	require.NotNil(t, tokens)
	require.Equal(t, existing.ID, user.ID)
}

func TestLoginOrRegisterVerifiedEmailOAuth_NewUserEnforcesWhitelistDomainQuotaAndAliasDedup(t *testing.T) {
	t.Run("strict whitelist rejects new non-whitelist email", func(t *testing.T) {
		svc, _, client := newAuthServiceForEmailBindWithRefreshCache(t, map[string]string{
			service.SettingKeyRegistrationEnabled:              "true",
			service.SettingKeyRegistrationEmailSuffixWhitelist: `["@qq.com"]`,
		}, nil, nil, newEmailBindRefreshTokenCacheStub())
		ctx := context.Background()

		_, _, err := svc.LoginOrRegisterVerifiedEmailOAuth(ctx, service.EmailOAuthIdentityInput{
			ProviderType:    "google",
			ProviderSubject: "google-new-163",
			Email:           "fresh@163.com",
			EmailVerified:   true,
			Username:        "fresh163",
		})
		require.ErrorIs(t, err, service.ErrEmailSuffixNotAllowed)
		require.Equal(t, "@qq.com", infraerrors.FromError(err).Metadata["allowed_suffixes"])

		count, err := client.User.Query().Where(dbuser.EmailEQ("fresh@163.com")).Count(ctx)
		require.NoError(t, err)
		require.Zero(t, count)
	})

	t.Run("domain quota allows first non-whitelist user and rejects second on subdomain", func(t *testing.T) {
		svc, _, client := newAuthServiceForEmailBindWithRefreshCache(t, map[string]string{
			service.SettingKeyRegistrationEnabled:                 "true",
			service.SettingKeyRegistrationEmailSuffixWhitelist:    `["@qq.com"]`,
			service.SettingKeyRegistrationEmailDomainQuotaEnabled: "true",
		}, nil, nil, newEmailBindRefreshTokenCacheStub())
		ctx := context.Background()

		tokens, firstUser, err := svc.LoginOrRegisterVerifiedEmailOAuth(ctx, service.EmailOAuthIdentityInput{
			ProviderType:    "github",
			ProviderSubject: "gh-custom-1",
			Email:           "alice@custom.example",
			EmailVerified:   true,
			Username:        "alicecustom",
		})
		require.NoError(t, err)
		require.NotNil(t, tokens)
		require.NotNil(t, firstUser)

		_, _, err = svc.LoginOrRegisterVerifiedEmailOAuth(ctx, service.EmailOAuthIdentityInput{
			ProviderType:    "github",
			ProviderSubject: "gh-custom-2",
			Email:           "bob@team.custom.example",
			EmailVerified:   true,
			Username:        "bobcustom",
		})
		require.ErrorIs(t, err, service.ErrEmailDomainRegistrationLimit)

		count, err := client.User.Query().Where(dbuser.EmailEQ("bob@team.custom.example")).Count(ctx)
		require.NoError(t, err)
		require.Zero(t, count)
	})

	t.Run("alias of existing gmail inbox is rejected instead of creating duplicate user", func(t *testing.T) {
		svc, repo, client := newAuthServiceForEmailBindWithRefreshCache(t, map[string]string{
			service.SettingKeyRegistrationEnabled:              "true",
			service.SettingKeyRegistrationEmailSuffixWhitelist: `["@gmail.com"]`,
		}, nil, nil, newEmailBindRefreshTokenCacheStub())
		ctx := context.Background()

		require.NoError(t, repo.Create(ctx, &service.User{
			Email:        "owner.inbox@gmail.com",
			Username:     "ownerinbox",
			PasswordHash: "hash",
			Role:         service.RoleUser,
			Status:       service.StatusActive,
			Concurrency:  1,
		}))

		_, _, err := svc.LoginOrRegisterVerifiedEmailOAuth(ctx, service.EmailOAuthIdentityInput{
			ProviderType:    "google",
			ProviderSubject: "google-alias-clone",
			Email:           "ownerinbox+farm@gmail.com",
			EmailVerified:   true,
			Username:        "cloneuser",
		})
		require.ErrorIs(t, err, service.ErrEmailExists)

		count, err := client.User.Query().Where(dbuser.EmailEQ("ownerinbox+farm@gmail.com")).Count(ctx)
		require.NoError(t, err)
		require.Zero(t, count)
	})
}

func TestAuthServiceBindEmailIdentity_DomainQuotaAllowsFirstAndSelfRebindRejectsSecondUser(t *testing.T) {
	ctx := context.Background()
	cache := &emailBindCacheStub{
		data: &service.VerificationCodeData{
			Code:      "123456",
			CreatedAt: time.Now().UTC().Add(-10 * time.Minute),
			ExpiresAt: time.Now().UTC().Add(10 * time.Minute),
		},
	}
	svc, _, client := newAuthServiceForEmailBind(t, map[string]string{
		service.SettingKeyRegistrationEmailSuffixWhitelist:    `["@qq.com"]`,
		service.SettingKeyRegistrationEmailDomainQuotaEnabled: "true",
	}, cache, nil)

	user1 := createEmailBindTestUser(t, client, "oauth-u1"+service.LinuxDoConnectSyntheticEmailDomain, "oauth-u1", "old-hash")
	user2 := createEmailBindTestUser(t, client, "oauth-u2"+service.LinuxDoConnectSyntheticEmailDomain, "oauth-u2", "old-hash")

	// 1. User 1 passes policy check on first non-whitelist domain account (reaches SMTP check,
	// not rejected by whitelist/domain quota) and completes BindEmailIdentity.
	err := svc.SendEmailIdentityBindCode(ctx, user1.ID, "first@custom.example")
	require.NotErrorIs(t, err, service.ErrEmailSuffixNotAllowed)
	require.NotErrorIs(t, err, service.ErrEmailDomainRegistrationLimit)
	require.Equal(t, "EMAIL_NOT_CONFIGURED", infraerrors.Reason(err))

	updated1, err := svc.BindEmailIdentity(ctx, user1.ID, "first@custom.example", "123456", "user1-password")
	require.NoError(t, err)
	require.Equal(t, "first@custom.example", updated1.Email)

	// 2. User 2 tries to send bind code or bind on the same registrable domain -> rejected BEFORE SMTP.
	err = svc.SendEmailIdentityBindCode(ctx, user2.ID, "second@sub.custom.example")
	require.ErrorIs(t, err, service.ErrEmailDomainRegistrationLimit)

	_, err = svc.BindEmailIdentity(ctx, user2.ID, "second@sub.custom.example", "123456", "user2-password")
	require.ErrorIs(t, err, service.ErrEmailDomainRegistrationLimit)

	// 3. User 1 re-binds within their own already-claimed non-whitelist domain -> allowed.
	err = svc.SendEmailIdentityBindCode(ctx, user1.ID, "renamed@sub.custom.example")
	require.NotErrorIs(t, err, service.ErrEmailSuffixNotAllowed)
	require.NotErrorIs(t, err, service.ErrEmailDomainRegistrationLimit)
	require.Equal(t, "EMAIL_NOT_CONFIGURED", infraerrors.Reason(err))

	rebound1, err := svc.BindEmailIdentity(ctx, user1.ID, "renamed@sub.custom.example", "123456", "user1-password")
	require.NoError(t, err)
	require.Equal(t, "renamed@sub.custom.example", rebound1.Email)

	// 4. Concurrent bind on a fresh non-whitelist domain allows exactly 1 user.
	unique := fmt.Sprintf("%d", time.Now().UnixNano())
	raceDomain := "race-" + unique + ".example"
	race1 := createEmailBindTestUser(t, client, "race1-"+unique+service.OIDCConnectSyntheticEmailDomain, "race1-"+unique, "old-hash")
	race2 := createEmailBindTestUser(t, client, "race2-"+unique+service.OIDCConnectSyntheticEmailDomain, "race2-"+unique, "old-hash")

	start := make(chan struct{})
	results := make(chan error, 2)
	go func() {
		<-start
		_, bindErr := svc.BindEmailIdentity(ctx, race1.ID, "a@"+raceDomain, "123456", "race-pass-1")
		results <- bindErr
	}()
	go func() {
		<-start
		_, bindErr := svc.BindEmailIdentity(ctx, race2.ID, "b@sub."+raceDomain, "123456", "race-pass-2")
		results <- bindErr
	}()
	close(start)

	var successes, limited int
	for range 2 {
		bindErr := <-results
		switch {
		case bindErr == nil:
			successes++
		case errors.Is(bindErr, service.ErrEmailDomainRegistrationLimit):
			limited++
		default:
			t.Fatalf("unexpected concurrent bind error: %v", bindErr)
		}
	}
	require.Equal(t, 1, successes)
	require.Equal(t, 1, limited)
}

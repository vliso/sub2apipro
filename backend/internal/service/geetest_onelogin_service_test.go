package service

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"testing"
)

type stubGeetestOneLoginVerifier struct {
	res *GeetestOneLoginCheckResult
	err error
}

func (s *stubGeetestOneLoginVerifier) CheckPhone(_ context.Context, _, _ string, _ GeetestOneLoginProof) (*GeetestOneLoginCheckResult, error) {
	return s.res, s.err
}

func TestSignGeetestOneLogin(t *testing.T) {
	appID := "app-001"
	ts := "1735689600123"
	key := "secret-key-999"
	mac := hmac.New(sha256.New, []byte(key))
	_, _ = mac.Write([]byte(appID + "&&" + ts))
	want := hex.EncodeToString(mac.Sum(nil))
	if got := SignGeetestOneLogin(appID, ts, key); got != want {
		t.Fatalf("SignGeetestOneLogin() = %q, want %q", got, want)
	}
}

func TestNormalizeResolvedPhone(t *testing.T) {
	cases := map[string]string{
		"13800138000":       "13800138000",
		"+86 138-0013-8000": "13800138000",
		"get phone failed":  "",
		"123":               "",
	}
	for raw, want := range cases {
		if got := normalizeResolvedPhone(raw); got != want {
			t.Fatalf("normalizeResolvedPhone(%q) = %q, want %q", raw, got, want)
		}
	}
}

func TestGeetestOneLoginServiceDisabledAndSuccess(t *testing.T) {
	t.Run("not configured when settingService is nil", func(t *testing.T) {
		svc := NewGeetestOneLoginService(nil, &stubGeetestOneLoginVerifier{})
		_, err := svc.VerifyAndResolvePhone(context.Background(), GeetestOneLoginProof{ProcessID: "p1", Token: "t1"})
		if !errors.Is(err, ErrGeetestOneLoginNotConfigured) {
			t.Fatalf("expected ErrGeetestOneLoginNotConfigured, got %v", err)
		}
	})
}

func TestVerifiedPhoneRequiresPhoneRepository(t *testing.T) {
	svc := AuthService{
		userRepo:          struct{ UserRepository }{},
		refreshTokenCache: struct{ RefreshTokenCache }{},
	}
	_, _, err := svc.loginOrRegisterOAuthWithVerifiedPhone(context.Background(), "phone@example.test", "example", "", "", "", "geetest", "13800138000")
	if !errors.Is(err, ErrServiceUnavailable) {
		t.Fatalf("expected unavailable repository, got %v", err)
	}
}

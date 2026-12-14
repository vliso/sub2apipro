package service

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"testing"
)

type stubGeetestCaptchaVerifier struct {
	res *GeetestCaptchaVerifyResult
	err error
	got struct {
		captchaID  string
		captchaKey string
		proof      GeetestCaptchaProof
	}
}

func (s *stubGeetestCaptchaVerifier) Verify(_ context.Context, captchaID, captchaKey string, proof GeetestCaptchaProof) (*GeetestCaptchaVerifyResult, error) {
	s.got.captchaID = captchaID
	s.got.captchaKey = captchaKey
	s.got.proof = proof
	return s.res, s.err
}

func TestSignGeetestLotNumber(t *testing.T) {
	lotNumber := "lot-123456"
	key := "secret-key-xyz"
	mac := hmac.New(sha256.New, []byte(key))
	_, _ = mac.Write([]byte(lotNumber))
	want := hex.EncodeToString(mac.Sum(nil))
	if got := SignGeetestLotNumber(lotNumber, key); got != want {
		t.Fatalf("SignGeetestLotNumber() = %q, want %q", got, want)
	}
}

func TestGeetestCaptchaServiceVerifyWithConfig(t *testing.T) {
	cfg := GeetestCaptchaConfig{
		Enabled:    true,
		CaptchaID:  "cid-001",
		CaptchaKey: "ckey-001",
		Product:    GeetestCaptchaProductFloat,
	}
	validProof := GeetestCaptchaProof{
		LotNumber:     "lot-abc",
		CaptchaOutput: "output-xyz",
		PassToken:     "pass-token-123",
		GenTime:       "1735689600",
	}

	t.Run("success", func(t *testing.T) {
		v := &stubGeetestCaptchaVerifier{res: &GeetestCaptchaVerifyResult{Status: "success", Result: "success"}}
		svc := NewGeetestCaptchaService(nil, v)
		if err := svc.VerifyWithConfig(context.Background(), cfg, validProof); err != nil {
			t.Fatalf("expected nil error, got %v", err)
		}
		if v.got.captchaID != "cid-001" || v.got.proof.LotNumber != "lot-abc" {
			t.Fatalf("unexpected verifier args: %+v", v.got)
		}
	})

	t.Run("rejects non-digit gen_time", func(t *testing.T) {
		v := &stubGeetestCaptchaVerifier{res: &GeetestCaptchaVerifyResult{Status: "success", Result: "success"}}
		svc := NewGeetestCaptchaService(nil, v)
		bad := validProof
		bad.GenTime = "not-a-timestamp"
		if err := svc.VerifyWithConfig(context.Background(), cfg, bad); !errors.Is(err, ErrGeetestCaptchaVerificationFailed) {
			t.Fatalf("expected ErrGeetestCaptchaVerificationFailed, got %v", err)
		}
	})

	t.Run("rejects fail result", func(t *testing.T) {
		v := &stubGeetestCaptchaVerifier{res: &GeetestCaptchaVerifyResult{Status: "success", Result: "fail", Reason: "pass_token error"}}
		svc := NewGeetestCaptchaService(nil, v)
		if err := svc.VerifyWithConfig(context.Background(), cfg, validProof); !errors.Is(err, ErrGeetestCaptchaVerificationFailed) {
			t.Fatalf("expected ErrGeetestCaptchaVerificationFailed, got %v", err)
		}
	})

	t.Run("rejects unconfigured", func(t *testing.T) {
		v := &stubGeetestCaptchaVerifier{}
		svc := NewGeetestCaptchaService(nil, v)
		if err := svc.VerifyWithConfig(context.Background(), GeetestCaptchaConfig{Enabled: true}, validProof); !errors.Is(err, ErrGeetestCaptchaNotConfigured) {
			t.Fatalf("expected ErrGeetestCaptchaNotConfigured, got %v", err)
		}
	})
}

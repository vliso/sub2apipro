package repository

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

func TestGeetestCaptchaVerifierHTTP(t *testing.T) {
	var gotCaptchaID, gotLot, gotSign, gotContentType string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotCaptchaID = r.URL.Query().Get("captcha_id")
		gotContentType = r.Header.Get("Content-Type")
		_ = r.ParseForm()
		gotLot = r.FormValue("lot_number")
		gotSign = r.FormValue("sign_token")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"success","result":"success","reason":""}`))
	}))
	defer srv.Close()

	v := &geetestCaptchaVerifier{endpoint: srv.URL, client: srv.Client()}
	res, err := v.Verify(context.Background(), "cid-test", "ckey-test", service.GeetestCaptchaProof{
		LotNumber:     "lot-999",
		CaptchaOutput: "out-1",
		PassToken:     "tok-1",
		GenTime:       "1735689600",
	})
	if err != nil {
		t.Fatalf("Verify returned error: %v", err)
	}
	if res.Result != "success" {
		t.Fatalf("unexpected result: %+v", res)
	}
	if gotCaptchaID != "cid-test" || gotLot != "lot-999" {
		t.Fatalf("unexpected query/form: captcha_id=%q lot=%q", gotCaptchaID, gotLot)
	}
	if wantSign := service.SignGeetestLotNumber("lot-999", "ckey-test"); gotSign != wantSign {
		t.Fatalf("sign_token = %q, want %q", gotSign, wantSign)
	}
	if gotContentType != "application/x-www-form-urlencoded" {
		t.Fatalf("Content-Type = %q, want application/x-www-form-urlencoded", gotContentType)
	}
}

func TestGeetestOneLoginVerifierHTTP(t *testing.T) {
	fixedTime := time.UnixMilli(1735689600123)
	var gotProcessID, gotToken, gotTimestamp, gotSign, gotAuthCode string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		gotProcessID = r.FormValue("process_id")
		gotToken = r.FormValue("token")
		gotTimestamp = r.FormValue("timestamp")
		gotSign = r.FormValue("sign")
		gotAuthCode = r.FormValue("auth_code")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":200,"result":"13800138000"}`))
	}))
	defer srv.Close()

	v := &geetestOneLoginVerifier{
		endpoint: srv.URL,
		client:   srv.Client(),
		nowFunc:  func() time.Time { return fixedTime },
	}
	res, err := v.CheckPhone(context.Background(), "ol-app", "ol-key", service.GeetestOneLoginProof{
		ProcessID: "proc-1",
		Token:     "tok-1",
		AuthCode:  "ac-1",
	})
	if err != nil {
		t.Fatalf("CheckPhone returned error: %v", err)
	}
	if res.Status != 200 || res.Result != "13800138000" {
		t.Fatalf("unexpected response: %+v", res)
	}
	if gotProcessID != "proc-1" || gotToken != "tok-1" || gotAuthCode != "ac-1" || gotTimestamp != "1735689600123" {
		t.Fatalf("unexpected form fields: proc=%q tok=%q ac=%q ts=%q", gotProcessID, gotToken, gotAuthCode, gotTimestamp)
	}
	if wantSign := service.SignGeetestOneLogin("ol-app", "1735689600123", "ol-key"); gotSign != wantSign {
		t.Fatalf("sign = %q, want %q", gotSign, wantSign)
	}
}

func TestGeetestProviderErrorsOmitResponseBodies(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "private-response-marker", http.StatusBadGateway)
	}))
	defer srv.Close()
	captcha := geetestCaptchaVerifier{endpoint: srv.URL, client: srv.Client()}
	login := geetestOneLoginVerifier{endpoint: srv.URL, client: srv.Client()}
	_, captchaErr := captcha.Verify(context.Background(), "id", "", service.GeetestCaptchaProof{})
	_, loginErr := login.CheckPhone(context.Background(), "id", "", service.GeetestOneLoginProof{})
	for _, err := range []error{captchaErr, loginErr} {
		if err == nil || strings.Contains(err.Error(), "private-response-marker") || !strings.Contains(err.Error(), "502") {
			t.Fatal("expected status only, without upstream body")
		}
	}
}

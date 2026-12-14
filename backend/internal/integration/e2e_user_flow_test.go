//go:build e2e

package integration

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"
)

func TestUserRegistrationAndLogin(t *testing.T) {
	email, name, password := registerUser(t)
	for _, identifier := range []string{email, name} {
		token := loginUser(t, identifier, password)
		var profile struct{ Email, Username string }
		userRequest(t, http.MethodGet, "/auth/me", token, nil, &profile)
		if profile.Email != email || profile.Username != name {
			t.Fatal("profile mismatch")
		}
	}
}

func TestAPIKeyLifecycle(t *testing.T) {
	email, _, password := registerUser(t)
	token := loginUser(t, email, password)
	var key struct {
		ID  int64
		Key string
	}
	var groups []struct{ ID int64 }
	userRequest(t, http.MethodGet, "/groups/available", token, nil, &groups)
	payload := map[string]any{"name": fmt.Sprintf("e2e_%d", time.Now().UnixNano())}
	if len(groups) > 0 {
		payload["group_id"] = groups[0].ID
	}
	userRequest(t, http.MethodPost, "/keys", token, payload, &key)
	if key.ID <= 0 {
		t.Fatal("missing key id")
	}
	t.Cleanup(func() { userRequest(t, http.MethodDelete, fmt.Sprintf("/keys/%d", key.ID), token, nil, nil) })
	if key.Key == "" {
		t.Fatal("missing newly created key")
	}
	var stats map[string]any
	userRequest(t, http.MethodGet, "/usage/dashboard/stats", token, nil, &stats)
	if len(stats) == 0 {
		t.Fatal("missing usage statistics")
	}
	t.Run("ModelList", func(t *testing.T) {
		req, err := http.NewRequest(http.MethodGet, baseURL+"/v1/models", nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+key.Key)
		resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		switch resp.StatusCode {
		case http.StatusOK:
			var models struct{ Data []json.RawMessage }
			if err = json.NewDecoder(resp.Body).Decode(&models); err != nil || models.Data == nil {
				t.Fatal("invalid model list")
			}
		case http.StatusPaymentRequired, http.StatusForbidden:
			t.Skipf("model list unavailable on this test account (HTTP %d)", resp.StatusCode)
		default:
			t.Fatalf("GET /v1/models HTTP %d", resp.StatusCode)
		}
	})
}

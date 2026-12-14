//go:build e2e

package integration

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"
)

// User flow tests write disposable users. Run only against a test deployment.
func userRequest(t *testing.T, method, path, token string, payload any, data any) {
	t.Helper()
	var body []byte
	var err error
	if payload != nil {
		body, err = json.Marshal(payload)
		if err != nil {
			t.Fatal(err)
		}
	}
	req, err := http.NewRequest(method, baseURL+"/api/v1"+path, bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var result struct {
		Code   *int            `json:"code"`
		Data   json.RawMessage `json:"data"`
		Reason string          `json:"reason"`
	}
	if err = json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("%s %s HTTP %d: %v", method, path, resp.StatusCode, err)
	}
	if resp.StatusCode != http.StatusOK || result.Code == nil || *result.Code != 0 {
		t.Fatalf("%s %s HTTP %d (%s)", method, path, resp.StatusCode, result.Reason)
	}
	if data != nil {
		if err = json.Unmarshal(result.Data, data); err != nil {
			t.Fatalf("%s response data: %v", path, err)
		}
	}
}

func registerUser(t *testing.T) (string, string, string) {
	t.Helper()
	name := fmt.Sprintf("e2e_%d", time.Now().UnixNano())
	email := name + "@example.test"
	password := rand.Text()[:16] + "aA1!"
	userRequest(t, http.MethodPost, "/auth/register", "", map[string]string{"email": email, "username": name, "password": password}, nil)
	return email, name, password
}

func loginUser(t *testing.T, identifier, password string) string {
	t.Helper()
	var result struct {
		AccessToken string `json:"access_token"`
	}
	userRequest(t, http.MethodPost, "/auth/login", "", map[string]string{"identifier": identifier, "password": password}, &result)
	if result.AccessToken == "" {
		t.Fatal("missing access token")
	}
	return result.AccessToken
}

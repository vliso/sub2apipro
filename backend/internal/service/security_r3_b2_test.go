//go:build unit

package service

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBatchImageReferenceInputsRejectsExternalGCSURI(t *testing.T) {
	item := &BatchImageSubmitItem{
		Prompt: "draw",
		ReferenceImages: []BatchImageReferenceInput{
			{
				MimeType: "image/png",
				FileURI:  "gs://managed-bucket/sub2api-batch-image/other-tenant/secret.png",
			},
		},
	}
	_, _, err := normalizeBatchImageReferenceInputs("gemini-3-pro-image-preview", item)
	require.ErrorIs(t, err, ErrBatchImageInvalidReferenceImage)
}

func TestContentModerationTestAPIKeysBlocksSavedKeyExfiltrationOnBaseURLChange(t *testing.T) {
	cfg := defaultContentModerationConfig()
	cfg.BaseURL = "https://api.openai.com"
	cfg.APIKeys = []string{"sk-saved-secret"}
	raw, err := json.Marshal(cfg)
	require.NoError(t, err)

	repo := &contentModerationTestSettingRepo{values: map[string]string{
		SettingKeyContentModerationConfig: string(raw),
	}}
	svc := NewContentModerationService(repo, nil, nil, nil, nil, nil, nil, nil)

	_, err = svc.TestAPIKeys(context.Background(), TestContentModerationAPIKeysInput{
		BaseURL: "https://attacker.example",
		APIKeys: nil,
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "api_keys")
}

func TestModerationDirectTransportIgnoresEnvironmentProxy(t *testing.T) {
	transport := newModerationDirectTransport()
	require.Nil(t, transport.Proxy)
	require.Equal(t, moderationDirectMaxIdleConnsPerHost, transport.MaxIdleConnsPerHost)
}

func TestContentModerationSafeClientBlocksPrivateAndMetadataIPs(t *testing.T) {
	// Metadata IP (Alibaba Cloud IMDS 100.100.100.200) must always be blocked on direct client.
	client := sharedModerationDirectHTTPClient()
	_, err := client.Get("http://100.100.100.200/latest/meta-data/")
	require.Error(t, err)
	require.Contains(t, err.Error(), "not allowed")

	// Production safe direct client blocks loopback as well.
	safeClient := sharedModerationSafeDirectHTTPClient()
	_, err = safeClient.Get("http://127.0.0.1:1/")
	require.Error(t, err)
	require.Contains(t, err.Error(), "not allowed")
}

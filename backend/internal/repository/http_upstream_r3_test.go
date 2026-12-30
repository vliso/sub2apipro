//go:build unit

package repository

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/pkg/tlsfingerprint"
	"github.com/stretchr/testify/require"
)

func TestBuildUpstreamTransport_AllowsLocalHTTPProxyWhenValidateResolvedIPEnabled(t *testing.T) {
	proxyServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("proxied-ok"))
	}))
	defer proxyServer.Close()

	proxyURL, err := url.Parse(proxyServer.URL)
	require.NoError(t, err)

	transport, err := buildUpstreamTransport(poolSettings{
		maxIdleConns:       4,
		validateResolvedIP: true,
	}, proxyURL, upstreamProtocolModeDefault)
	require.NoError(t, err)

	client := &http.Client{Transport: transport}
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, "http://example.com/health", nil)
	require.NoError(t, err)
	resp, err := client.Do(req)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()
	require.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestBuildUpstreamTransportWithTLSFingerprint_DirectBlocksPrivateIPWhenValidateResolvedIPEnabled(t *testing.T) {
	transport, err := buildUpstreamTransportWithTLSFingerprint(poolSettings{
		maxIdleConns:       4,
		validateResolvedIP: true,
	}, nil, &tlsfingerprint.Profile{Name: "test"})
	require.NoError(t, err)
	require.NotNil(t, transport.DialTLSContext)
	require.NotNil(t, transport.DialContext)

	_, err = transport.DialTLSContext(context.Background(), "tcp", "127.0.0.1:443")
	require.Error(t, err)
	require.Contains(t, err.Error(), "not allowed")
}

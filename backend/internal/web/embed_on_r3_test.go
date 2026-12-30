//go:build embed

package web

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEmbedFrontendR3SecurityAndRoutes(t *testing.T) {
	// R3-B08: /files & /files/:id bypass SPA; /admin/channels/brands is in spaRoutes.
	require.True(t, shouldBypassEmbeddedFrontend("/files"))
	require.True(t, shouldBypassEmbeddedFrontend("/files/file_123"))
	_, ok := spaRoutes["/admin/channels/brands"]
	require.True(t, ok)

	// R3-B09: safeImageURL blocks data:image/svg+xml and backslash relative URLs.
	require.Empty(t, safeImageURL("data:image/svg+xml;base64,PHN2ZyBvbmxvYWQ9YWxlcnQoMSk+"))
	require.Empty(t, safeImageURL(`/\evil.com/icon.png`))
	require.Equal(t, "/logo.png", safeImageURL("/logo.png"))
	require.Equal(t, "data:image/png;base64,iVBORw0KGgo=", safeImageURL("data:image/png;base64,iVBORw0KGgo="))

	// R3-B09: replaceNoncePlaceholder only replaces nonce="..." attribute and never leaks into JSON text.
	srv := &FrontendServer{baseHTML: []byte(`<html><head><script nonce="` + NonceHTMLPlaceholder + `"></script></head><body></body></html>`)}
	injected := srv.injectSettings([]byte(`{"site_subtitle":"` + NonceHTMLPlaceholder + `"}`))
	rendered := string(replaceNoncePlaceholder(injected, "real-nonce-xyz"))
	require.Contains(t, rendered, `<script nonce="real-nonce-xyz">window.__APP_CONFIG__=`)
	require.NotContains(t, rendered, `"site_subtitle":"real-nonce-xyz"`)
}

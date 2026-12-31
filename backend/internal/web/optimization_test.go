//go:build embed

package web

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/pkg/optimization"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type optimizedPayload struct {
	site optimization.Site
}

func (p *optimizedPayload) GetPublicSettingsForInjection(context.Context) (any, error) { return p, nil }
func (p *optimizedPayload) OptimizationHead() (optimization.Pages, map[string]string) {
	return p.site.Pages(), p.site.Verification
}

func TestOptimizationHTMLRoutes(t *testing.T) {
	provider := &optimizedPayload{site: optimization.Site{Config: optimization.Default(), Name: "VSVE", FrontendURL: "https://portal.test"}}
	provider.site.Name = "Home <&>"
	provider.site.SEO.Description = `"></title><script>alert(1)</script>`
	provider.site.GEO.Name = "Agency</script>"
	provider.site.Verification["360-site-verification"] = "valid"
	s, err := NewFrontendServer(provider)
	require.NoError(t, err)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		if val := c.GetHeader("x-test-nonce"); val != "" {
			c.Set(middleware.CSPNonceKey, val)
		}
		c.Next()
	})
	r.Use(s.Middleware())
	get := func(path, etag, nonce string, status int) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Header.Set("If-None-Match", etag)
		req.Header.Set("x-test-nonce", nonce)
		r.ServeHTTP(w, req)
		require.Equal(t, status, w.Code, path)
		return w
	}
	home := get("/", "", "test1", 200)
	require.Contains(t, home.Body.String(), `<title>Home &lt;&amp;&gt;</title>`)
	require.Contains(t, home.Body.String(), `type="application/ld+json" nonce="test1"`)
	require.Contains(t, home.Body.String(), `name="360-site-verification" content="valid"`)
	require.NotContains(t, home.Body.String(), "<script>alert")
	require.NotContains(t, home.Body.String(), "Agency</script>")
	require.Contains(t, home.Body.String(), "<noscript><main><h1>Home &lt;&amp;&gt;</h1>")
	require.NotContains(t, home.Body.String(), `href="/pricing"`)
	etag := home.Header().Get("ETag")
	docs := get("/docs", etag, "", 200)
	require.NotEqual(t, etag, docs.Header().Get("ETag"))
	require.Contains(t, docs.Body.String(), `href="https://portal.test/docs"`)
	require.NotContains(t, docs.Body.String(), "360-site-verification")
	get("/", etag, "", 304)
	get("/", etag, "test2", 200)
	for _, path := range []string{"/admin/settings", "/dashboard", "/?auth=login", "/docs?embedded=1", "/pricing", "/legal/terms", "/custom/123"} {
		body := get(path, "", "", 200).Body.String()
		require.Contains(t, body, `name="robots" content="noindex, nofollow"`, path)
		require.NotContains(t, body, "<noscript><main>", path)
	}
	require.Contains(t, get("/unknown-page", "", "", 404).Body.String(), "noindex")
	provider.site.Name = "Changed"
	provider.site.Indexing.Pages["/"] = optimization.Rule{Index: true, Follow: false}
	s.InvalidateCache()
	updated := get("/", etag, "", 200).Body.String()
	require.Contains(t, updated, "<title>Changed</title>")
	require.Contains(t, updated, "<noscript><main><h1>Changed</h1>")
	require.NotContains(t, updated, `href="/docs"`)
}

func TestOptimizationHeadPrecedesLargeBrandingAndSettings(t *testing.T) {
	site := optimization.Site{
		Config: optimization.Default(), Name: "Site & Co", Subtitle: " Portal ",
		FrontendURL: "https://public.example", Logo: "data:image/png;base64," + strings.Repeat("A", 512*1024),
	}
	site.SEO.Pages["/"] = optimization.SEOPage{Canonical: "https://public.example/?a=1&b=2"}
	site.SEO.Keywords = []string{"chat", "API"}
	site.SEO.Author = "Example"
	site.Social.Title = "Share & Co"
	site.Verification["google-site-verification"] = "test-code"
	settings, err := json.Marshal(map[string]string{
		"site_name": site.Name, "site_subtitle": site.Subtitle, "site_logo": site.Logo,
	})
	require.NoError(t, err)
	server, err := NewFrontendServer(&optimizedPayload{site: site})
	require.NoError(t, err)
	entry := &CachedHTML{Content: server.injectSettings(settings), pages: site.Pages(), verification: site.Verification}
	content, status := renderRoute(entry, httptest.NewRequest(http.MethodGet, "/?utm_source=test", nil))
	require.Equal(t, http.StatusOK, status)
	content = replaceNoncePlaceholder(content, "test-nonce")
	icon := bytes.Index(content, []byte(`<link rel="icon" href="data:image/png;base64,`))
	cfg := bytes.Index(content, []byte("window.__APP_CONFIG__="))
	require.Positive(t, icon)
	require.Greater(t, cfg, icon+512*1024)
	require.Equal(t, 1, bytes.Count(content, []byte("<title>")))
	early := string(content[:icon])
	require.Less(t, len(early), 4096)
	for _, tag := range []string{
		`<title>Site &amp; Co - Portal</title>`,
		`<meta name="robots" content="index, follow" data-optimization>`,
		`<meta name="description" content="Portal" data-optimization>`,
		`<meta name="keywords" content="chat, API" data-optimization>`,
		`<meta name="author" content="Example" data-optimization>`,
		`<link rel="canonical" href="https://public.example/?a=1&amp;b=2" data-optimization>`,
		`<meta property="og:title" content="Share &amp; Co" data-optimization>`,
		`<meta name="twitter:title" content="Share &amp; Co" data-optimization>`,
		`<meta name="google-site-verification" content="test-code" data-optimization-verification>`,
		`<script type="application/ld+json" nonce="test-nonce" data-optimization>`,
	} {
		require.Contains(t, early, tag)
	}
	require.NotContains(t, early, "utm_source")
	require.Equal(t, 2, strings.Count(early, `type="application/ld+json"`))

	// A subsequent request must still see the shared, correctly escaped title.
	private, status := renderRoute(entry, httptest.NewRequest(http.MethodGet, "/admin/settings", nil))
	require.Equal(t, http.StatusOK, status)
	require.True(t, bytes.Contains(private, []byte("<title>Site &amp; Co - Portal</title>")))
	require.False(t, bytes.Contains(private, []byte("google-site-verification")))
	require.False(t, bytes.Contains(private, []byte("application/ld+json")))
}

func TestOptimizationInvalidationDuringRender(t *testing.T) {
	c := NewHTMLCache()
	version := c.version()
	c.Invalidate()
	c.store(version, []byte("stale"), nil, nil)
	require.Nil(t, c.Get())
}

//go:build unit && embed

package admin_test

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/handler/admin"
	"github.com/Wei-Shaw/sub2api/internal/pkg/optimization"
	"github.com/Wei-Shaw/sub2api/internal/web"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

const adminSettingsPath = "/api/v1/admin/settings"

func optimizationRouter(t *testing.T, stored map[string]string) *gin.Engine {
	t.Helper()
	settings, svc := admin.NewOptimizationFixture(t, stored)
	frontend, err := web.NewFrontendServer(svc)
	require.NoError(t, err)
	r := gin.New()
	// Match SetupRouter: document handlers precede the embedded SPA middleware.
	invalidateDocuments := handler.RegisterOptimizationDocuments(r, svc, nil)
	svc.SetOnUpdateCallback(func() {
		frontend.InvalidateCache()
		invalidateDocuments()
	})
	r.Use(frontend.Middleware())
	r.GET(adminSettingsPath, settings.GetSettings)
	r.PUT(adminSettingsPath, settings.UpdateSettings)
	r.GET("/api/v1/settings/public", handler.NewSettingHandler(svc, "test").GetPublicSettings)
	return r
}

func TestWebsiteOptimizationEmbeddedPublication(t *testing.T) {
	r := optimizationRouter(t, map[string]string{
		"site_name": "Original", "site_subtitle": " Portal ",
		"website_optimization": `{
			"seo":{"title":"Retired global","pages":{"/":{"title":"Retired home"},"/docs":{"title":"Retired docs"}}},
			"social":{"pages":{"/docs":{"title":"Share docs"}}}
		}`,
	})
	request := func(method, path string, body any, status int) *httptest.ResponseRecorder {
		t.Helper()
		var buf bytes.Buffer
		if body != nil {
			require.NoError(t, json.NewEncoder(&buf).Encode(body))
		}
		req := httptest.NewRequest(method, path, &buf)
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		require.Equal(t, status, w.Code, "%s %s: %s", method, path, w.Body.String())
		return w
	}
	get := func(path string) *httptest.ResponseRecorder {
		t.Helper()
		return request(http.MethodGet, path, nil, http.StatusOK)
	}
	save := func(fields map[string]any) {
		t.Helper()
		request(http.MethodPut, adminSettingsPath, fields, http.StatusOK)
	}

	// Warm the cache before a real settings update. An arbitrary request Host
	// must not become the canonical origin.
	initial := get("/")
	require.Contains(t, initial.Body.String(), "<title>Original - Portal</title>")
	require.NotContains(t, initial.Body.String(), "Retired")
	require.NotContains(t, get(adminSettingsPath).Body.String(), "Retired")
	for _, path := range []string{"/home", "/index.html", "/?utm_source=test"} {
		require.Contains(t, get(path).Body.String(), "<title>Original - Portal</title>", path)
	}
	docs := get("/docs/").Body.String()
	require.Contains(t, docs, "<title>接口文档 - Original</title>")
	require.Contains(t, docs, `<meta property="og:title" content="Share docs"`)
	require.NotContains(t, docs, "Retired")
	request(http.MethodGet, "/sitemap.xml", nil, http.StatusServiceUnavailable)
	save(map[string]any{
		"site_name": "云桥", "site_subtitle": "模型 & 工具", "frontend_url": "https://portal.example",
		"model_plaza_enabled": true, "model_plaza_require_auth": true,
	})
	var published struct {
		Data struct {
			Pages optimization.Pages `json:"optimization_pages"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(get("/api/v1/settings/public").Body.Bytes(), &published))
	require.Equal(t, "云桥 - 模型 & 工具", published.Data.Pages["/"].Title)
	require.Equal(t, "接口文档 - 云桥", published.Data.Pages["/docs"].Title)
	require.Equal(t, "Share docs", published.Data.Pages["/docs"].ShareTitle)
	require.NotContains(t, published.Data.Pages, "/pricing")
	home := get("/")
	require.NotEqual(t, initial.Header().Get("ETag"), home.Header().Get("ETag"))
	html := home.Body.String()
	require.NotContains(t, html, "vsve-boot-loader")
	require.Contains(t, html, "<title>云桥 - 模型 &amp; 工具</title>")
	require.Contains(t, html, `name="description" content="模型 &amp; 工具"`)
	require.Contains(t, html, `rel="canonical" href="https://portal.example/"`)
	_, body, found := strings.Cut(html, "<body>")
	require.True(t, found)
	require.Contains(t, body, "<h1>云桥 - 模型 &amp; 工具</h1>")
	require.Contains(t, body, "<p>模型 &amp; 工具</p>")
	require.Contains(t, body, `href="/docs"`)
	require.NotContains(t, body, `href="/pricing"`)

	cfg := optimization.Default()
	cfg.Social.Title = "云桥 API"
	cfg.SEO.Description = "接入模型的统一接口"
	cfg.SEO.Canonical = "https://public.example"
	cfg.GEO.Full = true
	cfg.GEO.Intro = "面向开发者的云桥"
	cfg.Verification["google-site-verification"] = "test-code"
	cfg.Indexing.Pages["/status"] = optimization.Rule{Index: true, Follow: true}
	save(map[string]any{"website_optimization": cfg})
	var saved struct {
		Data struct {
			Config   optimization.Config `json:"website_optimization"`
			Name     string              `json:"site_name"`
			Subtitle string              `json:"site_subtitle"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(get(adminSettingsPath).Body.Bytes(), &saved))
	require.Equal(t, cfg, saved.Data.Config)
	require.Equal(t, "云桥", saved.Data.Name)
	require.Equal(t, "模型 & 工具", saved.Data.Subtitle)
	updated := get("/")
	require.NotEqual(t, home.Header().Get("ETag"), updated.Header().Get("ETag"))
	html = updated.Body.String()
	for _, fragment := range []string{
		"<title>云桥 - 模型 &amp; 工具</title>", "<h1>云桥 - 模型 &amp; 工具</h1>", "<p>接入模型的统一接口</p>",
		`rel="canonical" href="https://public.example/"`, `name="google-site-verification" content="test-code"`,
		`property="og:title" content="云桥 API"`, `type="application/ld+json"`,
	} {
		require.Contains(t, html, fragment)
	}
	for _, path := range []string{"/admin/settings", "/pricing", "/?auth=login", "/docs?embedded=1"} {
		page := get(path).Body.String()
		require.Contains(t, page, `name="robots" content="noindex, nofollow"`, path)
		require.NotContains(t, page, "<noscript><main>", path)
		require.NotContains(t, page, `type="application/ld+json"`, path)
	}

	sitemap := get("/sitemap.xml")
	require.Contains(t, sitemap.Header().Get("Content-Type"), "application/xml")
	var entries struct {
		Locations []string `xml:"url>loc"`
	}
	require.NoError(t, xml.Unmarshal(sitemap.Body.Bytes(), &entries))
	require.ElementsMatch(t, []string{
		"https://public.example/", "https://public.example/docs", "https://public.example/quickstart",
	}, entries.Locations)
	head := request(http.MethodHead, "/sitemap.xml", nil, http.StatusOK)
	require.Empty(t, head.Body.String())
	require.Equal(t, sitemap.Header().Get("ETag"), head.Header().Get("ETag"))
	require.Contains(t, get("/robots.txt").Body.String(), "Sitemap: https://public.example/sitemap.xml")
	for _, path := range []string{"/llms.txt", "/llms-full.txt"} {
		content := get(path).Body.String()
		require.Contains(t, content, "面向开发者的云桥")
		require.Contains(t, content, "https://public.example/docs")
		require.NotContains(t, content, "/pricing")
	}

	cfg.Indexing.Index, cfg.Indexing.Robots, cfg.Indexing.Sitemap = false, false, false
	cfg.GEO.LLMS, cfg.GEO.Full = false, false
	save(map[string]any{"website_optimization": cfg, "site_subtitle": ""})
	final := get("/").Body.String()
	require.Contains(t, final, "<title>云桥</title>")
	require.Contains(t, final, `name="robots" content="noindex, follow"`)
	require.NotContains(t, final, `type="application/ld+json"`)
	for _, path := range []string{"/sitemap.xml", "/robots.txt", "/llms.txt", "/llms-full.txt"} {
		w := request(http.MethodGet, path, nil, http.StatusNotFound)
		require.NotContains(t, w.Body.String(), "<html")
	}
}

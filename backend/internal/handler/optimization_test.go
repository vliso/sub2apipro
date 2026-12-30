package handler

import (
	"bytes"
	"context"
	"encoding/base64"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/optimization"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type documentFixture struct {
	site  optimization.Site
	calls int
}

func TestOptimizationDocumentsInvalidatePendingReads(t *testing.T) {
	h := &documents{settings: &documentFixture{site: optimization.Site{Name: "Updated"}}}
	release := make(chan struct{})
	defer close(release)
	stale := func() (any, error) {
		<-release
		return optimization.Site{Name: "Old"}, nil
	}
	h.siteInFlight.DoChan("site", stale)
	h.inFlight.DoChan("anonymous", stale)
	h.invalidate()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	fresh := make(chan optimization.Site, 1)
	go func() {
		site, _ := h.loadSite(ctx)
		fresh <- site
	}()
	select {
	case site := <-fresh:
		require.Equal(t, "Updated", site.Name)
	case <-ctx.Done():
		t.Fatal("new document request joined the old site load")
	}
	select {
	case r := <-h.inFlight.DoChan("anonymous", func() (any, error) { return "Updated", nil }):
		require.Equal(t, "Updated", r.Val)
	case <-ctx.Done():
		t.Fatal("new document request joined the old catalog load")
	}
}

func (f *documentFixture) OptimizationSite(context.Context) (optimization.Site, error) {
	return f.site, nil
}
func (f *documentFixture) ListGroups(context.Context) ([]service.PlazaGroup, error) {
	f.calls++
	input := 0.000003
	return []service.PlazaGroup{
		{Name: "base", RateMultiplier: 2, Models: []service.PlazaModel{{Name: "visible-model", Pricing: &service.ChannelModelPricing{BillingMode: service.BillingModeToken, InputPrice: &input}}}},
		{Name: "unlisted", IsExclusive: true, Models: []service.PlazaModel{{Name: "exclusive-model"}}},
	}, nil
}
func TestOptimizationPublicDocuments(t *testing.T) {
	f := &documentFixture{site: optimization.Site{Config: optimization.Default(), Name: "Portal", PublicPricing: true}}
	h := &documents{settings: f, plaza: f}
	get := func(path string, code int) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodGet, path, nil)
		h.serve(c)
		c.Writer.WriteHeaderNow()
		require.Equal(t, code, w.Code, path)
		return w
	}
	get("/sitemap.xml", 503)
	f.site.FrontendURL = "https://site.example"
	require.Contains(t, get("/sitemap.xml", 200).Body.String(), "/pricing")
	require.Contains(t, get("/robots.txt", 200).Body.String(), "User-agent:")
	get("/llms-full.txt", 404)
	first := get("/llms.txt", 200)
	require.Contains(t, first.Body.String(), "visible-model")
	require.Contains(t, first.Body.String(), "OpenAI Chat")
	require.NotContains(t, first.Body.String(), "exclusive-model")
	require.NotContains(t, first.Body.String(), "USD")
	f.site.GEO.Sources = append(f.site.GEO.Sources, "prices")
	f.site.GEO.Full = true
	full := get("/llms-full.txt", 200)
	require.Contains(t, full.Body.String(), "6 USD/百万 Token")
	f.site.PublicPricing = false
	require.NotContains(t, get("/llms.txt", 200).Body.String(), "visible-model")
	require.Equal(t, 2, f.calls)
	f.site.GEO.LLMS = false
	f.site.Indexing.Robots = false
	f.site.Indexing.Sitemap = false
	for _, p := range []string{"/robots.txt", "/sitemap.xml", "/llms.txt"} {
		get(p, 404)
	}
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 2, 2))))
	f.site.Social.Image = "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
	require.NoError(t, f.site.Validate())
	img := get(f.site.Pages()["/"].Image, 200)
	require.Equal(t, "image/png", img.Header().Get("Content-Type"))
	require.Equal(t, buf.Bytes(), img.Body.Bytes())
	get("/optimization/share-image?path=/pricing", 404)
	f.site.BackendOnly = true
	get("/llms-full.txt", 404)
	get("/optimization/share-image?path=/", 404)
}

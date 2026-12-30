package optimization

import (
	"encoding/json"
	"encoding/xml"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func testSite() Site {
	return Site{Config: Default(), Name: "Public", Subtitle: "Portal", FrontendURL: "https://example.org/", PublicPricing: true}
}

func TestOptimizationDefaultsAndValidation(t *testing.T) {
	var c Config
	require.NoError(t, json.Unmarshal([]byte(`{"seo":{"title":"Hello"},"indexing":{"pages":{"/docs":{"index":false}}}}`), &c))
	require.NoError(t, c.Validate())
	require.False(t, c.Indexing.Pages["/docs"].Index)
	require.True(t, c.Indexing.Pages["/docs"].Follow)
	require.True(t, c.Indexing.Pages["/status"].AI)
	require.False(t, c.Indexing.Training)
	require.True(t, c.GEO.LLMS)
	require.False(t, c.GEO.Full)
	require.True(t, ValidVerification("360-site-verification", "foo~-_"))
	require.False(t, ValidVerification("refresh", "5"))
	require.False(t, ValidVerification("msvalidate.01", `"><script>`))
	for _, raw := range []string{
		`{"seo":{"canonical":"javascript:alert(1)"}}`,
		`{"seo":{"canonical":"https://example.org/path"}}`,
		`{"seo":{"canonical":"https://example.org?"}}`,
		`{"seo":{"canonical":"https://example.org?x=1"}}`,
		`{"social":{"image":"data:image/svg+xml;base64,YQ=="}}`,
		`{"social":{"image":"data:image/png;base64,ZmFrZQ=="}}`,
		`{"indexing":{"pages":{"/admin":{"index":true}}}}`,
		`{"indexing":{"bots":{"Test\nUser-agent: *":"allow"}}}`,
		`{"verification":{"refresh":"5"}}`,
		`{"geo":{"faq":[{"question":"no answer"}]}}`,
	} {
		require.NoError(t, json.Unmarshal([]byte(raw), &c))
		require.Error(t, c.Validate(), raw)
	}
}

func TestOptimizationHomeTitlePriority(t *testing.T) {
	s := testSite()
	s.Name = " Public "
	s.Subtitle = " Portal "
	s.SEO.Template = "{site} / {page}"
	for _, tc := range []struct {
		name, override, home, subtitle, want string
	}{
		{"explicit page", " Landing ", "Default", "Portal", "Landing"},
		{"SEO home", " ", " Home ", "Portal", "Home"},
		{"name and subtitle", "", " ", " Portal ", "Public - Portal"},
		{"no separator for blank subtitle", "", "", "  ", "Public"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s.Subtitle = tc.subtitle
			s.SEO.Title = tc.home
			s.SEO.Pages["/"] = SEOPage{Title: tc.override}
			pages := s.Pages()
			require.Equal(t, tc.want, pages["/"].Title)
			require.Equal(t, tc.want, pages["/"].ShareTitle)
			require.Equal(t, "Public / 接口文档", pages["/docs"].Title)
		})
	}
}

func TestOptimizationPagesAndPermissions(t *testing.T) {
	s := testSite()
	s.SEO.Title = "Home"
	s.SEO.Pages["/docs"] = SEOPage{Description: "API docs"}
	s.Social.Title = "Global share"
	s.Social.Pages["/docs"] = SharePage{Title: "Docs share"}
	pages := s.Pages()
	require.Len(t, pages, 5)
	require.Equal(t, "Home", pages["/"].Title)
	require.Equal(t, "Global share", pages["/"].ShareTitle)
	require.Equal(t, "Docs share", pages["/docs"].ShareTitle)
	require.Equal(t, "API docs", pages["/docs"].ShareDescription)
	require.Equal(t, "接口文档 - Public", pages["/docs"].Title)
	require.Equal(t, "https://example.org/docs", pages["/docs"].Canonical)
	require.Len(t, pages["/"].Schema, 2)
	require.Len(t, pages["/docs"].Schema, 1)
	s.PublicPricing = false
	require.NotContains(t, s.Pages(), "/pricing")
	s.BackendOnly = true
	require.Empty(t, s.Pages())
}

func TestOptimizationSitemapAndRobots(t *testing.T) {
	s := testSite()
	s.PublicPricing = false
	s.Indexing.Pages["/status"] = Rule{Sitemap: true}
	s.SEO.Pages["/quickstart"] = SEOPage{Canonical: "https://elsewhere.example.net/"}
	s.SEO.Pages["/docs"] = SEOPage{Canonical: "https://example.org/docs?x=y&foo=bar"}
	data, err := s.Sitemap()
	require.NoError(t, err)
	require.NoError(t, xml.Unmarshal(data, new(any)))
	require.Equal(t, 2, strings.Count(string(data), "<loc>"))
	require.Contains(t, string(data), "x=y&amp;foo=bar")
	require.NotContains(t, string(data), "/pricing")
	s.Indexing.Bots["gptbot"] = "allow"
	robots := s.Robots()
	require.Contains(t, robots, "User-agent: gptbot\nAllow: /")
	require.NotContains(t, robots, "User-agent: GPTBot")
	require.Contains(t, robots, "User-agent: ClaudeBot\nDisallow: /")
	require.Contains(t, robots, "Sitemap: https://example.org/sitemap.xml")
	s.Indexing.Index = false
	require.NotContains(t, s.Robots(), "Sitemap:")
	require.Equal(t, "noindex, follow", s.Pages()["/"].Robots)
}

func TestOptimizationKnowledgeRespectSources(t *testing.T) {
	s := testSite()
	s.GEO.FAQ = []FAQ{{Question: "Models?", Answer: "{model_count} at {pricing_url}", Enabled: true}, {Question: "Hidden", Answer: "unpublished"}}
	models := []Model{{Name: "example-model", Platform: "openai", Price: "1 USD"}}
	full := s.Knowledge(true, models)
	require.Contains(t, full, "1 at https://example.org/pricing")
	require.Contains(t, full, "/v1/responses")
	require.NotContains(t, full, "unpublished")
	require.NotContains(t, full, "1 USD")
	s.GEO.Sources = append(s.GEO.Sources, "prices")
	require.Contains(t, s.Knowledge(true, models), "1 USD")
	s.Indexing.Pages["/pricing"] = Rule{Index: true, Sitemap: true, Follow: true}
	require.False(t, s.NeedsModels())
	require.NotContains(t, s.Knowledge(true, models), "/pricing")
	require.NotContains(t, s.Knowledge(true, models), "example-model")
	s.PublicPricing = false
	s.GEO.FAQ = nil
	require.NotContains(t, s.Knowledge(true, models), "/pricing")
}

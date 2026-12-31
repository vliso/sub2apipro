// Package optimization resolves admin configuration into public, anonymous web content.
package optimization

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	_ "golang.org/x/image/webp"
)

// Titles are derived on publication. Decoding legacy SEO settings drops the
// retired title fields at both the site and page levels.
type SEOPage struct {
	Description string `json:"description"`
	Canonical   string `json:"canonical"`
}
type SEO struct {
	SEOPage
	Keywords []string           `json:"keywords"`
	Author   string             `json:"author"`
	Template string             `json:"template"`
	Schema   []string           `json:"schema"`
	Pages    map[string]SEOPage `json:"pages"`
}
type FAQ struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
	Enabled  bool   `json:"enabled"`
}
type GEO struct {
	Name        string   `json:"name"`
	Aliases     []string `json:"aliases"`
	Positioning string   `json:"positioning"`
	Intro       string   `json:"intro"`
	Services    []string `json:"services"`
	Strengths   []string `json:"strengths"`
	Audience    []string `json:"audience"`
	Docs        string   `json:"docs"`
	LLMS        bool     `json:"llms"`
	Full        bool     `json:"full"`
	Sources     []string `json:"sources"`
	FAQ         []FAQ    `json:"faq"`
}
type SharePage struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Image       string `json:"image"`
}
type Social struct {
	SharePage
	OG      bool                 `json:"og"`
	Twitter bool                 `json:"twitter"`
	Card    string               `json:"card"`
	Pages   map[string]SharePage `json:"pages"`
}
type Rule struct {
	Index   bool `json:"index"`
	Follow  bool `json:"follow"`
	Sitemap bool `json:"sitemap"`
	AI      bool `json:"ai"`
}

func (r *Rule) UnmarshalJSON(data []byte) error {
	type rawRule Rule
	*r = defaultRule()
	return json.Unmarshal(data, (*rawRule)(r))
}

type Indexing struct {
	Index    bool              `json:"index"`
	Search   bool              `json:"search"`
	Training bool              `json:"training"`
	Robots   bool              `json:"robots"`
	Sitemap  bool              `json:"sitemap"`
	Bots     map[string]string `json:"bots"`
	Pages    map[string]Rule   `json:"pages"`
}
type Config struct {
	SEO          SEO               `json:"seo"`
	GEO          GEO               `json:"geo"`
	Social       Social            `json:"social"`
	Indexing     Indexing          `json:"indexing"`
	Verification map[string]string `json:"verification"`
}

var paths = []string{"/", "/pricing", "/quickstart", "/docs", "/status"}
var pageNames = map[string]string{"/": "首页", "/pricing": "模型广场", "/quickstart": "快速接入", "/docs": "接口文档", "/status": "服务状态"}

func defaultRule() Rule { return Rule{Index: true, Follow: true, Sitemap: true, AI: true} }
func Default() Config {
	c := Config{
		SEO:          SEO{Template: "{page} - {site}", Keywords: []string{}, Schema: []string{"WebSite", "Organization", "BreadcrumbList"}, Pages: map[string]SEOPage{}},
		GEO:          GEO{Aliases: []string{}, Services: []string{}, Strengths: []string{}, Audience: []string{}, FAQ: []FAQ{}, LLMS: true, Sources: []string{"brand", "docs", "quickstart", "models", "capabilities", "protocols", "faq"}},
		Social:       Social{OG: true, Twitter: true, Card: "summary_large_image", Pages: map[string]SharePage{}},
		Indexing:     Indexing{Index: true, Search: true, Robots: true, Sitemap: true, Bots: map[string]string{}, Pages: map[string]Rule{}},
		Verification: map[string]string{},
	}
	for _, p := range paths {
		c.SEO.Pages[p] = SEOPage{}
		c.Social.Pages[p] = SharePage{}
		c.Indexing.Pages[p] = defaultRule()
	}
	return c
}

func (c *Config) UnmarshalJSON(data []byte) error {
	type rawConfig Config
	if len(data) == 0 || data[0] != '{' {
		return errors.New("website_optimization must be an object")
	}
	defaults := Default()
	if err := json.Unmarshal(data, (*rawConfig)(&defaults)); err != nil {
		return err
	}
	*c = defaults
	return nil
}

// Parse only reads values previously validated on save. Do not decode uploaded
// image contents on every read of public settings.
func Parse(raw string) Config {
	if raw == "" {
		return Default()
	}
	var c Config
	if json.Unmarshal([]byte(raw), &c) != nil || c.Indexing.Pages == nil {
		d := Default()
		d.Indexing.Index = false
		d.Indexing.Sitemap = false
		d.GEO.LLMS = false
		return d
	}
	return c
}

var botName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_. -]{0,79}$`)
var metaName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,99}$`)
var metaValue = regexp.MustCompile(`^[a-zA-Z0-9.+/=_:~-]+$`)

func ValidVerification(name, value string) bool {
	k := strings.ToLower(name)
	return metaName.MatchString(name) && (k == "msvalidate.01" || strings.Contains(k, "verification") || strings.Contains(k, "verify")) && len(value) <= 1024 && metaValue.MatchString(value)
}

func webURL(s string) (*url.URL, bool) {
	if len(s) > 2048 || strings.ContainsAny(s, " \t\r\n\\<>\"") {
		return nil, false
	}
	u, e := url.Parse(s)
	if e != nil || u.Hostname() == "" || u.User != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return nil, false
	}
	return u, true
}

func validCanonical(s string, origin bool) bool {
	if s == "" {
		return true
	}
	u, ok := webURL(s)
	if !ok || strings.Contains(s, "#") || webOrigin(u) == "" {
		return false
	}
	return !origin || ((u.Path == "" || u.Path == "/") && !u.ForceQuery && u.RawQuery == "")
}

const MaxImageBytes = 512 * 1024

func ImageBytes(src string) ([]byte, string, error) {
	header, body, ok := strings.Cut(src, ",")
	if !ok || len(body) > base64.StdEncoding.EncodedLen(MaxImageBytes) {
		return nil, "", errors.New("invalid or oversized image")
	}
	data, err := base64.StdEncoding.DecodeString(body)
	if err != nil || len(data) > MaxImageBytes {
		return nil, "", errors.New("invalid image data or larger than 512 KiB")
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || !slices.Contains([]string{"png", "jpeg", "webp"}, format) || header != "data:image/"+format+";base64" || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 8192 || cfg.Height > 8192 || int64(cfg.Width)*int64(cfg.Height) > 16000000 {
		return nil, "", errors.New("expected PNG, JPEG or WebP up to 16 megapixels")
	}
	return data, "image/" + format, nil
}

func bound(s string, max int) bool {
	return !strings.ContainsRune(s, 0) && utf8.RuneCountInString(s) <= max
}
func (c Config) Validate() error {
	if c.SEO.Pages == nil || c.Social.Pages == nil || c.Indexing.Pages == nil || c.Indexing.Bots == nil || c.Verification == nil || c.GEO.FAQ == nil {
		return errors.New("missing settings collection")
	}
	if !validCanonical(c.SEO.Canonical, true) {
		return errors.New("seo.canonical must be an HTTP(S) origin")
	}
	if _, ok := webURL(c.GEO.Docs); !ok && c.GEO.Docs != "" {
		return errors.New("geo.docs must be an HTTP(S) URL")
	}
	if !bound(c.SEO.Template, 256) || !bound(c.SEO.Author, 256) || !bound(c.GEO.Name, 256) || !bound(c.GEO.Positioning, 256) || !bound(c.GEO.Intro, 8000) {
		return errors.New("invalid or oversized SEO/GEO text")
	}
	for _, tags := range [][]string{c.SEO.Keywords, c.SEO.Schema, c.GEO.Aliases, c.GEO.Services, c.GEO.Strengths, c.GEO.Audience, c.GEO.Sources} {
		if tags == nil || len(tags) > 50 {
			return errors.New("expected up to 50 tags")
		}
		for _, tag := range tags {
			if !bound(tag, 100) || strings.TrimSpace(tag) == "" {
				return errors.New("invalid tag or longer than 100 characters")
			}
		}
	}
	for _, source := range c.GEO.Sources {
		if !slices.Contains([]string{"brand", "docs", "quickstart", "models", "capabilities", "protocols", "prices", "faq"}, source) {
			return errors.New("unknown GEO source")
		}
	}
	for _, typ := range c.SEO.Schema {
		if !slices.Contains([]string{"WebSite", "Organization", "BreadcrumbList"}, typ) {
			return errors.New("unknown schema type")
		}
	}
	if len(c.GEO.FAQ) > 100 {
		return errors.New("too many FAQ entries")
	}
	for i, f := range c.GEO.FAQ {
		if !bound(f.Question, 256) || !bound(f.Answer, 4000) || strings.TrimSpace(f.Question) == "" || strings.TrimSpace(f.Answer) == "" {
			return fmt.Errorf("invalid FAQ entry %d", i+1)
		}
	}
	if c.Social.Card != "summary" && c.Social.Card != "summary_large_image" {
		return errors.New("unknown social card")
	}
	for path := range c.Indexing.Pages {
		if pageNames[path] == "" {
			return errors.New("unknown indexing path")
		}
	}
	for path := range c.SEO.Pages {
		if pageNames[path] == "" {
			return errors.New("unknown SEO path")
		}
	}
	for path := range c.Social.Pages {
		if pageNames[path] == "" {
			return errors.New("unknown sharing path")
		}
	}
	for _, path := range append(slices.Clone(paths), "") {
		seo, social := c.SEO.Pages[path], c.Social.Pages[path]
		if path == "" {
			seo, social = c.SEO.SEOPage, c.Social.SharePage
		}
		if !bound(seo.Description, 2000) || !validCanonical(seo.Canonical, false) {
			return fmt.Errorf("invalid SEO metadata for %q", path)
		}
		if !bound(social.Title, 256) || !bound(social.Description, 2000) {
			return fmt.Errorf("invalid sharing text for %q", path)
		}
		if strings.HasPrefix(social.Image, "data:") {
			if _, _, err := ImageBytes(social.Image); err != nil {
				return fmt.Errorf("social.image %q: %w", path, err)
			}
		} else if _, ok := webURL(social.Image); !ok && social.Image != "" {
			return fmt.Errorf("invalid sharing image URL for %q", path)
		}
	}
	if len(c.Indexing.Bots) > 128 || len(c.Verification) > 32 {
		return errors.New("too many crawler or verification entries")
	}
	seen := map[string]bool{}
	for ua, mode := range c.Indexing.Bots {
		name := strings.ToLower(ua)
		if !botName.MatchString(ua) || strings.TrimSpace(ua) != ua || seen[name] || (mode != "allow" && mode != "deny") {
			return errors.New("invalid or duplicate crawler rule")
		}
		seen[name] = true
	}
	for k, v := range c.Verification {
		if v == "" {
			continue
		}
		if !ValidVerification(k, v) {
			return errors.New("invalid site verification name or code")
		}
	}
	return nil
}

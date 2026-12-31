package optimization

import (
	"crypto/sha256"
	"fmt"
	"net/netip"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/net/idna"
)

// Site is assembled from one settings snapshot, irrespective of the identity
// of the visitor. Never use an incoming Host as the configured public domain.
type Site struct {
	Config
	Name, Subtitle, FrontendURL, API, Logo string
	BackendOnly, PublicPricing             bool
}
type PublishedPage struct {
	SEOPage
	Title            string           `json:"title"`
	Robots           string           `json:"robots"`
	OG               bool             `json:"og"`
	Twitter          bool             `json:"twitter"`
	Card             string           `json:"card"`
	Image            string           `json:"image"`
	ShareTitle       string           `json:"share_title"`
	ShareDescription string           `json:"share_description"`
	Keywords         string           `json:"keywords"`
	Author           string           `json:"author"`
	Schema           []map[string]any `json:"schema,omitempty"`
}
type Pages map[string]PublishedPage

func first(values ...string) string {
	for _, v := range values {
		if s := strings.TrimSpace(v); s != "" {
			return s
		}
	}
	return ""
}

// HomeTitle is shared by the public page map and the initial HTML fallback.
func HomeTitle(name, subtitle string) string {
	title := first(name, "VSVE")
	if subtitle = strings.TrimSpace(subtitle); subtitle != "" {
		title += " - " + subtitle
	}
	return title
}

// Match URL.origin in the settings preview, including implicit HTTP(S) ports.
func webOrigin(u *url.URL) string {
	host := u.Hostname()
	if strings.Contains(host, ":") {
		ip, err := netip.ParseAddr(host)
		if err != nil || ip.Zone() != "" {
			return ""
		}
		host = "[" + ip.String() + "]"
	} else {
		ascii, err := idna.Lookup.ToASCII(host)
		if err != nil || ascii == "" {
			return ""
		}
		host = strings.ToLower(ascii)
	}
	if port := u.Port(); port != "" {
		n, err := strconv.ParseUint(port, 10, 16)
		if err != nil {
			return ""
		}
		defaultPort := u.Scheme == "https" && n == 443 || u.Scheme == "http" && n == 80
		if !defaultPort {
			host += ":" + strconv.FormatUint(n, 10)
		}
	}
	return u.Scheme + "://" + host
}

func (s Site) Origin() string {
	u, ok := webURL(first(s.SEO.Canonical, s.FrontendURL))
	if !ok {
		return ""
	}
	return webOrigin(u)
}

// Keep path case, escaping and query text intact while resolving an empty path to "/".
func (s Site) pageCanonical(path string) string {
	raw := first(s.SEO.Pages[path].Canonical)
	if raw == "" {
		if origin := s.Origin(); origin != "" {
			return origin + path
		}
		return ""
	}
	u, ok := webURL(raw)
	if !ok || strings.Contains(raw, "#") {
		return ""
	}
	origin := webOrigin(u)
	if origin == "" {
		return ""
	}
	_, rest, _ := strings.Cut(raw, "://")
	start := strings.IndexAny(rest, "/?")
	if start < 0 {
		return origin + "/"
	}
	if rest[start] == '?' {
		return origin + "/" + rest[start:]
	}
	return origin + rest[start:]
}

func (s Site) Public(path string) bool {
	return !s.BackendOnly && pageNames[path] != "" && (path != "/pricing" || s.PublicPricing)
}
func (s Site) ShareImage(path string) string {
	if !s.Public(path) || (!s.Social.OG && !s.Social.Twitter) {
		return ""
	}
	return first(s.Social.Pages[path].Image, s.Social.Image)
}
func (s Site) imageURL(path string) string {
	img := s.ShareImage(path)
	if strings.HasPrefix(img, "data:") {
		hash := sha256.Sum256([]byte(img))
		return fmt.Sprintf("%s/optimization/share-image?path=%s&v=%x", s.Origin(), url.QueryEscape(path), hash[:8])
	}
	if _, ok := webURL(img); ok {
		return img
	}
	return ""
}
func (s Site) Pages() Pages {
	out := Pages{}
	site := first(s.Name, "VSVE")
	for _, path := range paths {
		if !s.Public(path) {
			continue
		}
		seo := s.SEO.Pages[path]
		share := s.Social.Pages[path]
		rule := s.Indexing.Pages[path]
		var title string
		if path == "/" {
			title = HomeTitle(site, s.Subtitle)
		} else {
			title = strings.NewReplacer("{page}", pageNames[path], "{site}", site).Replace(first(s.SEO.Template, "{page} - {site}"))
		}
		seo.Description = first(seo.Description, s.SEO.Description, s.Subtitle)
		seo.Canonical = s.pageCanonical(path)
		robots := "noindex"
		if s.Indexing.Index && rule.Index {
			robots = "index"
		}
		if rule.Follow {
			robots += ", follow"
		} else {
			robots += ", nofollow"
		}
		p := PublishedPage{
			SEOPage: seo, Title: title, Robots: robots, Keywords: strings.Join(s.SEO.Keywords, ", "), Author: s.SEO.Author,
			OG: s.Social.OG, Twitter: s.Social.Twitter, Card: s.Social.Card, Image: s.imageURL(path),
		}
		if p.OG || p.Twitter {
			p.ShareTitle = first(share.Title, s.Social.Title, title)
			p.ShareDescription = first(share.Description, s.Social.Description, seo.Description)
		}
		p.Schema = s.schema(path, p)
		out[path] = p
	}
	return out
}
func (s Site) schema(path string, p PublishedPage) []map[string]any {
	var out []map[string]any
	root := s.Origin()
	if root == "" || strings.HasPrefix(p.Robots, "noindex") {
		return nil
	}
	enabled := func(k string) bool { return slices.Contains(s.SEO.Schema, k) }
	if path == "/" {
		if enabled("WebSite") {
			out = append(out, map[string]any{"@context": "https://schema.org", "@type": "WebSite", "url": root + "/", "name": s.Name})
		}
		if enabled("Organization") {
			org := map[string]any{"@context": "https://schema.org", "@type": "Organization", "name": first(s.GEO.Name, s.Name), "url": root + "/"}
			logo := s.Logo
			if strings.HasPrefix(logo, "/") && !strings.HasPrefix(logo, "//") {
				logo = root + logo
			}
			if _, ok := webURL(logo); ok {
				org["logo"] = logo
			}
			if len(s.GEO.Aliases) > 0 {
				org["alternateName"] = s.GEO.Aliases
			}
			out = append(out, org)
		}
	} else if enabled("BreadcrumbList") {
		out = append(out, map[string]any{"@context": "https://schema.org", "@type": "BreadcrumbList", "itemListElement": []map[string]any{
			{"@type": "ListItem", "position": 1, "name": s.Name, "item": root + "/"},
			{"@type": "ListItem", "position": 2, "name": pageNames[path], "item": p.Canonical},
		}})
	}
	return out
}

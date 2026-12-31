//go:build embed

package web

import (
	"bytes"
	"encoding/json"
	"html"
	"maps"
	"net/http"
	"slices"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/optimization"
)

// The metadata and template share one cache entry. Do not cache a completed
// page under the shared index key, or pages would inherit each other's head.
type optimizationHeadProvider interface {
	OptimizationHead() (optimization.Pages, map[string]string)
}

func pagePath(path string) string {
	path = strings.ToLower(strings.TrimSuffix(path, "/"))
	switch path {
	case "", "/home", "/index.html":
		return "/"
	case "/model-plaza":
		return "/pricing"
	case "/agent-setup":
		return "/quickstart"
	}
	return path
}

// Only registered SPA paths get a 200. Unknown URLs still render Vue's
// NotFound page, but with a genuine 404 and noindex in the initial response.
func spaStatus(path string) int {
	if _, ok := spaRoutes[path]; ok {
		return http.StatusOK
	}
	prefix, tail, found := strings.Cut(strings.TrimPrefix(path, "/"), "/")
	if found && (prefix == "custom" || prefix == "legal") && tail != "" && !strings.Contains(tail, "/") {
		return http.StatusOK
	}
	return http.StatusNotFound
}

// Keep the title and metadata together, ahead of inline icons and app settings.
// A private route gets the already escaped title from the shared template.
func writePageHead(base []byte, title, tags string) []byte {
	before, rest, found := bytes.Cut(base, []byte("<title>"))
	rawTitle, after, closed := bytes.Cut(rest, []byte("</title>"))
	if !found || !closed {
		if tags == "" {
			return base
		}
		return bytes.Replace(base, []byte("</head>"), []byte(tags+"</head>"), 1)
	}
	if title != "" {
		rawTitle = []byte(html.EscapeString(title))
	}
	// Older builds place the icon before the title. A data URL can be hundreds
	// of kilobytes, so keep it behind the metadata even with that template.
	pos := len(before)
	if icon := bytes.Index(before, []byte(`<link rel="icon"`)); icon >= 0 {
		pos = icon
	}
	var out bytes.Buffer
	out.Grow(len(base) + len(rawTitle) + len(tags))
	out.Write(before[:pos])
	out.WriteString("<title>")
	out.Write(rawTitle)
	out.WriteString("</title>")
	out.WriteString(tags)
	out.Write(before[pos:])
	out.Write(after)
	return out.Bytes()
}

func renderHead(base []byte, page optimization.PublishedPage, codes map[string]string) []byte {
	var head strings.Builder
	escape := html.EscapeString
	meta := func(attr, name, value string) {
		if value == "" {
			return
		}
		head.WriteString(`<meta ` + attr + `="` + escape(name) + `" content="` + escape(value) + `" data-optimization>`)
	}
	meta("name", "robots", page.Robots)
	meta("name", "description", page.Description)
	meta("name", "keywords", page.Keywords)
	meta("name", "author", page.Author)
	if page.Canonical != "" {
		head.WriteString(`<link rel="canonical" href="` + escape(page.Canonical) + `" data-optimization>`)
	}
	if page.OG {
		meta("property", "og:type", "website")
		meta("property", "og:title", page.ShareTitle)
		meta("property", "og:description", page.ShareDescription)
		meta("property", "og:url", page.Canonical)
		meta("property", "og:image", page.Image)
	}
	if page.Twitter {
		meta("name", "twitter:card", page.Card)
		meta("name", "twitter:title", page.ShareTitle)
		meta("name", "twitter:description", page.ShareDescription)
		meta("name", "twitter:image", page.Image)
	}
	for _, name := range slices.Sorted(maps.Keys(codes)) {
		if optimization.ValidVerification(name, codes[name]) {
			head.WriteString(`<meta name="` + escape(name) + `" content="` + escape(codes[name]) + `" data-optimization-verification>`)
		}
	}
	for _, node := range page.Schema {
		if raw, err := json.Marshal(node); err == nil {
			head.WriteString(`<script type="application/ld+json" nonce="` + NonceHTMLPlaceholder + `" data-optimization>` + string(raw) + `</script>`)
		}
	}
	return writePageHead(base, page.Title, head.String())
}

func renderRoute(entry *CachedHTML, r *http.Request) ([]byte, int) {
	path := pagePath(r.URL.Path)
	base := entry.Content
	if path == "/" {
		// Keep loading text out of the homepage source, including for non-JS clients.
		if before, rest, ok := bytes.Cut(base, []byte(`<template id="route-splash">`)); ok {
			if _, after, found := bytes.Cut(rest, []byte("</template>")); found {
				base = append(before[:len(before):len(before)], after...)
			}
		}
	}
	if entry.pages == nil {
		return base, http.StatusOK
	}
	status := spaStatus(path)
	p, found := entry.pages[path]
	if !found {
		return renderHead(base, optimization.PublishedPage{Robots: "noindex, nofollow"}, nil), status
	}
	if (path == "/" && r.URL.Query().Get("auth") != "") || r.URL.Query().Get("embedded") == "1" {
		p.Robots = "noindex, nofollow"
		p.Schema = nil
	}
	var codes map[string]string
	if path == "/" {
		codes = entry.verification
	}
	content := renderHead(base, p, codes)
	if status == http.StatusOK && strings.HasPrefix(p.Robots, "index,") {
		content = renderPublicSummary(content, path, p, entry.pages)
	}
	return content, status
}

// Include a readable summary for clients without JavaScript. Use the same
// public page map as the head and never link to private or excluded routes.
func renderPublicSummary(content []byte, path string, page optimization.PublishedPage, pages optimization.Pages) []byte {
	var body strings.Builder
	_, _ = body.WriteString("<noscript><main><h1>" + html.EscapeString(page.Title) + "</h1>")
	if page.Description != "" {
		_, _ = body.WriteString("<p>" + html.EscapeString(page.Description) + "</p>")
	}
	if strings.HasSuffix(page.Robots, ", follow") {
		for _, route := range []string{"/", "/pricing", "/quickstart", "/docs", "/status"} {
			target, ok := pages[route]
			if !ok || route == path || !strings.HasPrefix(target.Robots, "index,") {
				continue
			}
			_, _ = body.WriteString(`<p><a href="` + route + `">` + html.EscapeString(target.Title) + "</a></p>")
		}
	}
	_, _ = body.WriteString("</main></noscript></body>")
	return bytes.Replace(content, []byte("</body>"), []byte(body.String()), 1)
}

// Keep in sync with the static routes and aliases in frontend/src/router/index.ts.
var spaRoutes = map[string]struct{}{
	"/":                               {},
	"/admin":                          {},
	"/admin/accounts":                 {},
	"/admin/affiliates":               {},
	"/admin/affiliates/invites":       {},
	"/admin/affiliates/rebates":       {},
	"/admin/affiliates/transfers":     {},
	"/admin/announcements":            {},
	"/admin/audit-logs":               {},
	"/admin/channels":                 {},
	"/admin/channels/brands":          {},
	"/admin/channels/monitor":         {},
	"/admin/channels/pricing":         {},
	"/admin/dashboard":                {},
	"/admin/groups":                   {},
	"/admin/ops":                      {},
	"/admin/orders":                   {},
	"/admin/orders/dashboard":         {},
	"/admin/orders/plans":             {},
	"/admin/plugins":                  {},
	"/admin/promo-codes":              {},
	"/admin/prompt-audit":             {},
	"/admin/proxies":                  {},
	"/admin/redeem":                   {},
	"/admin/risk-control":             {},
	"/admin/settings":                 {},
	"/admin/subscriptions":            {},
	"/admin/usage":                    {},
	"/admin/users":                    {},
	"/affiliate":                      {},
	"/agent-setup":                    {},
	"/auth/callback":                  {},
	"/auth/dingtalk/callback":         {},
	"/auth/dingtalk/email-completion": {},
	"/auth/linuxdo/callback":          {},
	"/auth/oauth/callback":            {},
	"/auth/oidc/callback":             {},
	"/auth/wechat/callback":           {},
	"/auth/wechat/payment/callback":   {},
	"/available-channels":             {},
	"/batch-image":                    {},
	"/changes":                        {},
	"/console":                        {},
	"/dashboard":                      {},
	"/docs":                           {},
	"/docs/batch-image":               {},
	"/email-verify":                   {},
	"/error/403":                      {},
	"/error/404":                      {},
	"/error/500":                      {},
	"/error/503":                      {},
	"/forgot-password":                {},
	"/home":                           {},
	"/key-usage":                      {},
	"/keys":                           {},
	"/loading":                        {},
	"/login":                          {},
	"/model-plaza":                    {},
	"/monitor":                        {},
	"/oauth/mcp/authorize":            {},
	"/orders":                         {},
	"/payment/airwallex":              {},
	"/payment/qrcode":                 {},
	"/payment/result":                 {},
	"/payment/stripe":                 {},
	"/payment/stripe-popup":           {},
	"/playground":                     {},
	"/pricing":                        {},
	"/profile":                        {},
	"/purchase":                       {},
	"/quickstart":                     {},
	"/redeem":                         {},
	"/register":                       {},
	"/reset-password":                 {},
	"/settings/mcp":                   {},
	"/setup":                          {},
	"/status":                         {},
	"/subscriptions":                  {},
	"/usage":                          {},
	"/wallet":                         {},
}

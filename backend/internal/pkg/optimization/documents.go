package optimization

import (
	"encoding/xml"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

func (s Site) Robots() string {
	// A product-specific group replaces (rather than extends) the wildcard.
	rules := map[string]bool{}
	for _, ua := range []string{"OAI-SearchBot", "Claude-SearchBot", "PerplexityBot"} {
		rules[ua] = s.Indexing.Search
	}
	for _, ua := range []string{"GPTBot", "ClaudeBot", "Google-Extended"} {
		rules[ua] = s.Indexing.Training
	}
	for ua, mode := range s.Indexing.Bots {
		if !botName.MatchString(ua) {
			continue
		}
		for k := range rules {
			if strings.EqualFold(k, ua) {
				delete(rules, k)
			}
		}
		rules[ua] = mode == "allow"
	}
	var b strings.Builder
	write := func(ua string, allow bool) {
		fmt.Fprintf(&b, "User-agent: %s\n", ua)
		// Public search bots need to crawl pages in order to see noindex.
		if allow && !s.BackendOnly {
			_, _ = b.WriteString("Allow: /\n\n")
		} else {
			_, _ = b.WriteString("Disallow: /\n\n")
		}
	}
	write("*", true)
	for _, ua := range slices.Sorted(maps.Keys(rules)) {
		write(ua, rules[ua])
	}
	if s.Indexing.Sitemap && s.Indexing.Index && !s.BackendOnly && s.Origin() != "" {
		fmt.Fprintf(&b, "Sitemap: %s/sitemap.xml\n", s.Origin())
	}
	return b.String()
}

func (s Site) Sitemap() ([]byte, error) {
	type location struct {
		Loc string `xml:"loc"`
	}
	type set struct {
		XMLName xml.Name   `xml:"http://www.sitemaps.org/schemas/sitemap/0.9 urlset"`
		Entries []location `xml:"url"`
	}
	var urls set
	seen := map[string]bool{}
	for _, path := range paths {
		rule := s.Indexing.Pages[path]
		if !s.Public(path) || !s.Indexing.Index || !rule.Index || !rule.Sitemap || s.Origin() == "" {
			continue
		}
		canonical := first(s.SEO.Pages[path].Canonical, s.Origin()+path)
		parsed, valid := webURL(canonical)
		if !valid || !strings.HasPrefix(canonical, s.Origin()+"/") || seen[canonical] {
			continue
		}
		if pageNames[parsed.Path] != "" && (!s.Public(parsed.Path) || !s.Indexing.Pages[parsed.Path].Index || !s.Indexing.Pages[parsed.Path].Sitemap) {
			continue
		}
		seen[canonical] = true
		urls.Entries = append(urls.Entries, location{canonical})
	}
	data, err := xml.MarshalIndent(urls, "", "  ")
	if err != nil {
		return nil, err
	}
	return append([]byte(xml.Header), data...), nil
}

// Model is an allowlist, never a serialized service/ORM record.
type Model struct{ Name, Platform, Capability, Protocol, Price string }

func (s Site) source(source string) bool { return slices.Contains(s.GEO.Sources, source) }
func (s Site) ai(path string) bool       { return s.Public(path) && s.Indexing.Pages[path].AI }
func (s Site) NeedsModels() bool         { return s.ai("/pricing") && s.source("models") }

func single(s string) string { return strings.Join(strings.Fields(s), " ") }
func (s Site) Knowledge(full bool, models []Model) string {
	var b strings.Builder
	root := s.Origin()
	docs := first(s.GEO.Docs, root+"/docs")
	name := s.Name
	if s.ai("/") && s.source("brand") {
		name = first(s.GEO.Name, name)
	}
	fmt.Fprintf(&b, "# %s\n", single(name))
	if s.ai("/") && s.source("brand") {
		if line := first(s.GEO.Positioning, s.Subtitle); line != "" {
			fmt.Fprintf(&b, "\n> %s\n", single(line))
		}
		if s.GEO.Intro != "" {
			fmt.Fprintf(&b, "\n%s\n", strings.TrimSpace(s.GEO.Intro))
		}
		for _, field := range []struct {
			name string
			tags []string
		}{{"品牌别名", s.GEO.Aliases}, {"核心服务", s.GEO.Services}, {"核心优势", s.GEO.Strengths}, {"目标用户", s.GEO.Audience}} {
			if len(field.tags) > 0 {
				fmt.Fprintf(&b, "\n%s：%s\n", field.name, single(strings.Join(field.tags, "、")))
			}
		}
	}
	links := false
	for _, path := range paths {
		if !s.ai(path) {
			continue
		}
		target := root + path
		switch path {
		case "/":
			if !s.source("brand") {
				continue
			}
		case "/pricing":
			if !s.source("models") {
				continue
			}
		case "/docs":
			if !s.source("docs") {
				continue
			}
			target = docs
		case "/quickstart":
			if !s.source("quickstart") {
				continue
			}
		}
		if !links {
			_, _ = b.WriteString("\n## 官方资源\n\n")
			links = true
		}
		fmt.Fprintf(&b, "- [%s](%s)\n", pageNames[path], target)
	}
	if full && s.ai("/quickstart") && s.source("quickstart") {
		_, _ = b.WriteString("\n## 快速接入\n\n在控制台创建 API Key，选择对应分组中可用的模型，按照客户端所使用的协议配置接口地址。\n")
		if api := first(s.API, root); api != "" {
			fmt.Fprintf(&b, "\nAPI 地址：%s\n", single(api))
		}
	}
	if full && s.ai("/docs") && s.source("docs") {
		fmt.Fprintf(&b, "\n## 接口文档\n\n详细参数与接入示例见[官方文档](%s)。\n", docs)
		if s.source("protocols") {
			_, _ = b.WriteString("\n- OpenAI Chat Completions：POST /v1/chat/completions\n- OpenAI Responses：POST /v1/responses\n- Anthropic Messages：POST /v1/messages\n- Gemini：POST /v1beta/models/{model}:generateContent\n\n实际可用协议与模型取决于所选分组。\n")
		}
	}
	names := map[string]bool{}
	if s.NeedsModels() && len(models) > 0 {
		_, _ = b.WriteString("\n## 公开模型\n")
		seen := map[string]bool{}
		for _, m := range models {
			names[m.Name] = true
			line := single(m.Name) + " (" + single(m.Platform) + ")"
			if s.source("capabilities") && m.Capability != "" {
				line += " · " + single(m.Capability)
			}
			if s.source("protocols") && m.Protocol != "" {
				line += " · " + single(m.Protocol)
			}
			if s.source("prices") && m.Price != "" {
				line += " · " + single(m.Price)
			}
			if !seen[line] {
				fmt.Fprintf(&b, "- %s\n", line)
				seen[line] = true
			}
		}
	}
	if s.ai("/") && s.source("faq") {
		replace := strings.NewReplacer("{site_name}", s.Name, "{site_url}", root, "{api_base_url}", first(s.API, root), "{docs_url}", docs, "{pricing_url}", root+"/pricing", "{model_count}", strconv.Itoa(len(names)))
		started := false
		for _, f := range s.GEO.FAQ {
			text := f.Question + " " + f.Answer
			needsPricing := strings.Contains(text, "{pricing_url}") || strings.Contains(text, "{model_count}")
			if !f.Enabled || (needsPricing && !s.NeedsModels()) || (strings.Contains(text, "{docs_url}") && (!s.ai("/docs") || !s.source("docs"))) {
				continue
			}
			if !started {
				_, _ = b.WriteString("\n## 常见问题\n")
				started = true
			}
			fmt.Fprintf(&b, "\n### %s\n\n%s\n", single(replace.Replace(f.Question)), strings.TrimSpace(replace.Replace(f.Answer)))
		}
	}
	return b.String()
}

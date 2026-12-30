package handler

import (
	"context"
	"crypto/sha256"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/optimization"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"golang.org/x/sync/singleflight"
)

type siteProvider interface {
	OptimizationSite(context.Context) (optimization.Site, error)
}
type plazaProvider interface {
	ListGroups(context.Context) ([]service.PlazaGroup, error)
}

// RegisterOptimizationDocuments registers routes before the SPA middleware so
// missing or disabled documents can never fall through to index.html.
// Call the returned function after a settings update to detach in-flight reads.
func RegisterOptimizationDocuments(r *gin.Engine, settings *service.SettingService, plaza *ModelPlazaHandler) func() {
	h := &documents{settings: settings}
	if plaza != nil && plaza.plazaService != nil {
		h.plaza = plaza.plazaService
	}
	for _, path := range []string{"/robots.txt", "/sitemap.xml", "/llms.txt", "/llms-full.txt", "/optimization/share-image"} {
		r.GET(path, h.serve)
		r.HEAD(path, h.serve)
	}
	return h.invalidate
}

func (h *documents) invalidate() {
	h.siteInFlight.Forget("site")
	h.inFlight.Forget("anonymous")
}

type cachedShareImage struct {
	data []byte
	mime string
}

const maxCachedShareImages = 16

type documents struct {
	settings      siteProvider
	plaza         plazaProvider
	siteInFlight  singleflight.Group
	inFlight      singleflight.Group
	shareImgMu    sync.RWMutex
	shareImgCache map[[sha256.Size]byte]cachedShareImage
}

func (h *documents) loadSite(ctx context.Context) (optimization.Site, error) {
	val, err, _ := h.siteInFlight.Do("site", func() (any, error) {
		loadCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 8*time.Second)
		defer cancel()
		return h.settings.OptimizationSite(loadCtx)
	})
	if err != nil {
		return optimization.Site{}, err
	}
	site, ok := val.(optimization.Site)
	if !ok {
		return optimization.Site{}, fmt.Errorf("unexpected optimization site result %T", val)
	}
	return site, nil
}

func (h *documents) decodeShareImageCached(raw string) ([]byte, string, error) {
	if raw == "" {
		return optimization.ImageBytes(raw)
	}
	key := sha256.Sum256([]byte(raw))
	h.shareImgMu.RLock()
	if h.shareImgCache != nil {
		if cached, ok := h.shareImgCache[key]; ok {
			h.shareImgMu.RUnlock()
			return cached.data, cached.mime, nil
		}
	}
	h.shareImgMu.RUnlock()

	data, mime, err := optimization.ImageBytes(raw)
	if err != nil {
		return nil, "", err
	}
	h.shareImgMu.Lock()
	if h.shareImgCache == nil {
		h.shareImgCache = make(map[[sha256.Size]byte]cachedShareImage, 4)
	}
	if len(h.shareImgCache) >= maxCachedShareImages {
		for k := range h.shareImgCache {
			delete(h.shareImgCache, k)
			break
		}
	}
	h.shareImgCache[key] = cachedShareImage{data: data, mime: mime}
	h.shareImgMu.Unlock()
	return data, mime, nil
}

func (h *documents) serve(c *gin.Context) {
	c.Header("Cache-Control", "no-cache, must-revalidate")
	c.Header("X-Content-Type-Options", "nosniff")
	site, err := h.loadSite(c.Request.Context())
	if err != nil {
		c.Status(http.StatusServiceUnavailable)
		return
	}
	var data []byte
	mime := "text/plain; charset=utf-8"
	path := c.Request.URL.Path
	switch path {
	case "/robots.txt":
		if !site.Indexing.Robots {
			c.Status(http.StatusNotFound)
			return
		}
		data = []byte(site.Robots())
	case "/sitemap.xml":
		if !site.Indexing.Sitemap || !site.Indexing.Index || site.BackendOnly {
			c.Status(http.StatusNotFound)
			return
		}
		if site.Origin() == "" {
			c.String(http.StatusServiceUnavailable, "Configure a public site origin to publish the sitemap.")
			return
		}
		mime = "application/xml; charset=utf-8"
		data, err = site.Sitemap()
	case "/optimization/share-image":
		data, mime, err = h.decodeShareImageCached(site.ShareImage(c.Query("path")))
		if err != nil {
			c.Status(http.StatusNotFound)
			return
		}
	case "/llms.txt", "/llms-full.txt":
		full := path == "/llms-full.txt"
		if site.BackendOnly || (full && !site.GEO.Full) || (!full && !site.GEO.LLMS) {
			c.Status(http.StatusNotFound)
			return
		}
		var models []optimization.Model
		if site.NeedsModels() {
			if h.plaza == nil {
				c.Status(http.StatusServiceUnavailable)
				return
			}
			// Coalesce concurrent catalog reads with a detached timeout context so an early
			// client disconnect never cancels the shared load for healthy peer callers.
			result, readErr, _ := h.inFlight.Do("anonymous", func() (any, error) {
				loadCtx, cancel := context.WithTimeout(context.WithoutCancel(c.Request.Context()), 8*time.Second)
				defer cancel()
				groups, e := h.plaza.ListGroups(loadCtx)
				if e != nil {
					return nil, e
				}
				return anonymousModels(groups), nil
			})
			var ok bool
			models, ok = result.([]optimization.Model)
			if readErr != nil || !ok {
				c.Status(http.StatusServiceUnavailable)
				return
			}
		}
		data = []byte(site.Knowledge(full, models))
	default:
		c.Status(http.StatusNotFound)
		return
	}
	if err != nil {
		c.Status(http.StatusInternalServerError)
		return
	}
	hash := sha256.Sum256(data)
	etag := fmt.Sprintf(`"%x"`, hash[:16])
	c.Header("ETag", etag)
	if c.GetHeader("If-None-Match") == etag {
		c.Status(http.StatusNotModified)
		return
	}
	c.Header("Content-Length", strconv.Itoa(len(data)))
	c.Header("Content-Type", mime)
	if c.Request.Method == http.MethodHead {
		c.Status(http.StatusOK)
		return
	}
	c.Data(http.StatusOK, mime, data)
}

func anonymousModels(groups []service.PlazaGroup) []optimization.Model {
	var out []optimization.Model
	for _, g := range filterPlazaVisibleGroups(groups, nil, false) {
		for _, m := range g.Models {
			if strings.TrimSpace(m.Name) == "" {
				continue
			}
			model := optimization.Model{Name: m.Name, Platform: m.Platform}
			if model.Platform == "" {
				model.Platform = g.Platform
			}
			model.Capability, model.Protocol = publicModelInfo(m.Name, model.Platform, m.Pricing)
			if p := m.Pricing; p != nil {
				model.Price = publicPrice(g, p, model.Capability)
			}
			out = append(out, model)
		}
	}
	return out
}

// Keep catalog categorization and rate selection consistent with catalogUtils.ts.
func publicModelInfo(name, platform string, p *service.ChannelModelPricing) (string, string) {
	n := strings.ToLower(name)
	platform = strings.ToLower(platform)
	has := func(keys ...string) bool {
		for _, key := range keys {
			if strings.Contains(n, key) {
				return true
			}
		}
		return false
	}
	if has("sora", "veo", "kling", "runway", "video", "wan2", "seedance", "hailuo", "luma") || (p != nil && p.BillingMode == service.BillingModeVideo) {
		return "视频生成", ""
	}
	if has("dall-e", "gpt-image", "imagen", "nano-banana", "seedream", "flux", "midjourney", "cogview", "ideogram", "stable-diffusion") || (p != nil && p.BillingMode == service.BillingModeImage) {
		return "图像生成", ""
	}
	protocol := "OpenAI Chat"
	switch {
	case platform == "anthropic" || has("claude"):
		protocol += " / Anthropic Messages"
	case platform == "gemini" || has("gemini"):
		protocol += " / Gemini"
	case platform == "antigravity":
		protocol += " / Anthropic Messages / Gemini"
	case platform == "openai" || strings.HasPrefix(n, "gpt-5") || strings.HasPrefix(n, "o3") || strings.HasPrefix(n, "o4"):
		protocol += " / Responses"
	}
	return "对话", protocol
}

func publicPrice(g service.PlazaGroup, p *service.ChannelModelPricing, category string) string {
	rate := g.RateMultiplier
	if category == "图像生成" && g.ImageRateIndependent && g.ImageRateMultiplier > 0 {
		rate = g.ImageRateMultiplier
	}
	if category == "视频生成" && g.VideoRateIndependent && g.VideoRateMultiplier > 0 {
		rate = g.VideoRateMultiplier
	}
	var parts []string
	add := func(label string, amount *float64, unit string, scale float64) {
		if amount != nil && *amount >= 0 && rate >= 0 {
			parts = append(parts, fmt.Sprintf("%s %s USD/%s", label, strconv.FormatFloat(*amount*scale*rate, 'g', 8, 64), unit))
		}
	}
	switch p.BillingMode {
	case service.BillingModeToken, "":
		add("输入", p.InputPrice, "百万 Token", 1e6)
		add("输出", p.OutputPrice, "百万 Token", 1e6)
	default:
		add("默认", p.PerRequestPrice, "次", 1)
		for _, tier := range p.Intervals {
			if tier.TierLabel != "" {
				add(tier.TierLabel, tier.PerRequestPrice, "次", 1)
			}
		}
	}
	if len(parts) == 0 {
		return ""
	}
	return g.Name + " 基础参考价（不含时段与额外倍率）：" + strings.Join(parts, "、")
}

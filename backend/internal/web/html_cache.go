//go:build embed

package web

import (
	"crypto/sha256"
	"encoding/hex"
	"github.com/Wei-Shaw/sub2api/internal/pkg/optimization"
	"sync"
)

// HTMLCache manages the cached index.html with injected settings
type HTMLCache struct {
	mu              sync.RWMutex
	entry           *CachedHTML
	baseHTMLHash    string // Hash of the original index.html (immutable after build)
	settingsVersion uint64 // Incremented when settings change
}

// CachedHTML represents the cache state
type CachedHTML struct {
	pages        optimization.Pages
	verification map[string]string
	Content      []byte
	ETag         string
}

// NewHTMLCache creates a new HTML cache instance
func NewHTMLCache() *HTMLCache {
	return &HTMLCache{}
}

// SetBaseHTML initializes the cache with the base HTML template
func (c *HTMLCache) SetBaseHTML(baseHTML []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()

	hash := sha256.Sum256(baseHTML)
	c.baseHTMLHash = hex.EncodeToString(hash[:8]) // First 8 bytes for brevity
}

// Invalidate marks the cache as stale
func (c *HTMLCache) Invalidate() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.settingsVersion++
	c.entry = nil
}

// Get returns the cached HTML or nil if cache is stale
func (c *HTMLCache) Get() *CachedHTML {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return c.entry
}

func (c *HTMLCache) version() uint64 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.settingsVersion
}

func (c *HTMLCache) Set(content, settingsJSON []byte) {
	c.store(c.version(), content, settingsJSON, nil)
}

func (c *HTMLCache) store(version uint64, html, settingsJSON []byte, payload any) *CachedHTML {
	entry := &CachedHTML{Content: html}
	if provider, ok := payload.(optimizationHeadProvider); ok {
		entry.pages, entry.verification = provider.OptimizationHead()
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	entry.ETag = c.generateETag(settingsJSON)
	// A save during GetPublicSettingsForInjection invalidates this fetch.
	if version == c.settingsVersion {
		c.entry = entry
	}
	return entry
}

// generateETag creates an ETag from base HTML hash + settings hash
func (c *HTMLCache) generateETag(settingsJSON []byte) string {
	settingsHash := sha256.Sum256(settingsJSON)
	return `"` + c.baseHTMLHash + "-" + hex.EncodeToString(settingsHash[:8]) + `"`
}

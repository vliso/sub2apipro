package admin

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"
)

const (
	defaultSnapshotCacheMaxEntries  = 1024
	defaultSnapshotCacheLoadTimeout = 15 * time.Second
)

type snapshotCacheEntry struct {
	ETag      string
	Payload   any
	ExpiresAt time.Time
}

type snapshotCache struct {
	mu         sync.RWMutex
	ttl        time.Duration
	maxEntries int
	nextSweep  time.Time
	items      map[string]snapshotCacheEntry
	sf         singleflight.Group
}

type snapshotCacheLoadResult struct {
	Entry snapshotCacheEntry
	Hit   bool
}

func newSnapshotCache(ttl time.Duration) *snapshotCache {
	if ttl <= 0 {
		ttl = 30 * time.Second
	}
	return &snapshotCache{
		ttl:        ttl,
		maxEntries: defaultSnapshotCacheMaxEntries,
		items:      make(map[string]snapshotCacheEntry),
	}
}

func (c *snapshotCache) Get(key string) (snapshotCacheEntry, bool) {
	if c == nil || key == "" {
		return snapshotCacheEntry{}, false
	}
	now := time.Now()

	c.mu.RLock()
	entry, ok := c.items[key]
	c.mu.RUnlock()
	if !ok {
		return snapshotCacheEntry{}, false
	}
	if !now.Before(entry.ExpiresAt) {
		return snapshotCacheEntry{}, false
	}
	return entry, true
}

func (c *snapshotCache) Set(key string, payload any) snapshotCacheEntry {
	if c == nil {
		return snapshotCacheEntry{}
	}
	now := time.Now()
	entry := snapshotCacheEntry{
		ETag:      buildETagFromAny(payload),
		Payload:   payload,
		ExpiresAt: now.Add(c.ttl),
	}
	if key == "" {
		return entry
	}
	maxEntries := c.maxEntries
	if maxEntries <= 0 {
		maxEntries = defaultSnapshotCacheMaxEntries
	}
	c.mu.Lock()
	// Rolling windows typically produce one-off keys. Reclaim them even when
	// nobody reads the same key again, at most once per TTL, and enforce maxEntries.
	if !now.Before(c.nextSweep) || len(c.items) >= maxEntries {
		for k, cached := range c.items {
			if !now.Before(cached.ExpiresAt) {
				delete(c.items, k)
			}
		}
		c.nextSweep = now.Add(c.ttl)
	}
	if _, exists := c.items[key]; !exists && len(c.items) >= maxEntries {
		var oldestKey string
		var oldestExp time.Time
		first := true
		for k, cached := range c.items {
			if first || cached.ExpiresAt.Before(oldestExp) {
				oldestKey = k
				oldestExp = cached.ExpiresAt
				first = false
			}
		}
		if !first {
			delete(c.items, oldestKey)
		}
	}
	c.items[key] = entry
	c.mu.Unlock()
	return entry
}

func (c *snapshotCache) GetOrLoad(key string, load func() (any, error)) (snapshotCacheEntry, bool, error) {
	if load == nil {
		return snapshotCacheEntry{}, false, nil
	}
	return c.GetOrLoadCtx(context.Background(), key, func(context.Context) (any, error) {
		return load()
	})
}

// GetOrLoadCtx coalesces concurrent loads using a detached timeout context so an
// early disconnect from the first caller cannot cancel the shared query for peers.
func (c *snapshotCache) GetOrLoadCtx(ctx context.Context, key string, load func(context.Context) (any, error)) (snapshotCacheEntry, bool, error) {
	if load == nil {
		return snapshotCacheEntry{}, false, nil
	}
	if entry, ok := c.Get(key); ok {
		return entry, true, nil
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if c == nil || key == "" {
		payload, err := load(ctx)
		if err != nil {
			return snapshotCacheEntry{}, false, err
		}
		return c.Set(key, payload), false, nil
	}

	value, err, _ := c.sf.Do(key, func() (any, error) {
		if entry, ok := c.Get(key); ok {
			return snapshotCacheLoadResult{Entry: entry, Hit: true}, nil
		}
		loadCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), defaultSnapshotCacheLoadTimeout)
		defer cancel()
		payload, err := load(loadCtx)
		if err != nil {
			return nil, err
		}
		return snapshotCacheLoadResult{Entry: c.Set(key, payload), Hit: false}, nil
	})
	if err != nil {
		return snapshotCacheEntry{}, false, err
	}
	result, ok := value.(snapshotCacheLoadResult)
	if !ok {
		return snapshotCacheEntry{}, false, nil
	}
	return result.Entry, result.Hit, nil
}

func buildETagFromAny(payload any) string {
	raw, err := json.Marshal(payload)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(raw)
	return "\"" + hex.EncodeToString(sum[:]) + "\""
}

func parseBoolQueryWithDefault(raw string, def bool) bool {
	value := strings.TrimSpace(strings.ToLower(raw))
	if value == "" {
		return def
	}
	switch value {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	default:
		return def
	}
}

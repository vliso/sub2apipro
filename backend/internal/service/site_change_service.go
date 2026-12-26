package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"math"
	"sort"
	"strings"
	"sync"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

const (
	SiteChangeTypeAdded        = "added"
	SiteChangeTypeRemoved      = "removed"
	SiteChangeTypePriceChanged = "price_changed"

	SiteChangeDirectionUp    = "up"
	SiteChangeDirectionDown  = "down"
	SiteChangeDirectionMixed = "mixed"
	SiteChangeDirectionNone  = "none"

	siteChangeDefaultRetentionDays = 90
	siteChangeSyncCooldown         = 15 * time.Second
	siteChangeBackgroundInterval   = 5 * time.Minute
	siteChangePriceEpsilon         = 1e-9
)

// SiteChangePricingTier captures one normalized USD tier (image resolution or long-context tier).
type SiteChangePricingTier struct {
	Label      string   `json:"label"`
	MinTokens  int      `json:"min_tokens,omitempty"`
	MaxTokens  *int     `json:"max_tokens,omitempty"`
	Input      *float64 `json:"input,omitempty"`       // USD / 1M tokens
	Output     *float64 `json:"output,omitempty"`      // USD / 1M tokens
	CacheRead  *float64 `json:"cache_read,omitempty"`  // USD / 1M tokens
	CacheWrite *float64 `json:"cache_write,omitempty"` // USD / 1M tokens
	PerRequest *float64 `json:"per_request,omitempty"` // USD / image or call
}

// SiteChangePricingSnapshot stores canonical USD effective prices for one (group, model).
// All amounts are persisted in USD; display currencies are converted strictly on the frontend.
type SiteChangePricingSnapshot struct {
	BillingMode     string                  `json:"billing_mode"` // token | per_request | image
	RateMultiplier  float64                 `json:"rate_multiplier"`
	IndependentRate bool                    `json:"independent_rate,omitempty"`
	Input           *float64                `json:"input,omitempty"`       // USD / 1M tokens
	Output          *float64                `json:"output,omitempty"`      // USD / 1M tokens
	CacheRead       *float64                `json:"cache_read,omitempty"`  // USD / 1M tokens
	CacheWrite      *float64                `json:"cache_write,omitempty"` // USD / 1M tokens
	PerRequest      *float64                `json:"per_request,omitempty"` // USD / image or call
	Tiers           []SiteChangePricingTier `json:"tiers,omitempty"`
}

// SiteCatalogSnapshotEntry represents one normalized (group_id, model_name) catalog offer.
type SiteCatalogSnapshotEntry struct {
	GroupID       int64                     `json:"group_id"`
	GroupName     string                    `json:"group_name"`
	GroupPlatform string                    `json:"group_platform"`
	IsExclusive   bool                      `json:"is_exclusive"`
	ModelName     string                    `json:"model_name"`
	Pricing       SiteChangePricingSnapshot `json:"pricing"`
}

// SiteModelChange is one persisted model added / removed / price_changed event.
type SiteModelChange struct {
	ID            int64                      `json:"id"`
	BatchID       string                     `json:"batch_id"`
	OccurredAt    time.Time                  `json:"occurred_at"`
	GroupID       int64                      `json:"group_id"`
	GroupName     string                     `json:"group_name"`
	GroupPlatform string                     `json:"group_platform"`
	IsExclusive   bool                       `json:"is_exclusive"`
	ModelName     string                     `json:"model_name"`
	ChangeType    string                     `json:"change_type"`
	Direction     string                     `json:"direction"`
	BillingMode   string                     `json:"billing_mode"`
	OldPricing    *SiteChangePricingSnapshot `json:"old_pricing,omitempty"`
	NewPricing    *SiteChangePricingSnapshot `json:"new_pricing,omitempty"`
}

// SiteChangeCounts aggregates visible change counts per category.
type SiteChangeCounts struct {
	All          int64 `json:"all"`
	Added        int64 `json:"added"`
	Removed      int64 `json:"removed"`
	PriceChanged int64 `json:"price_changed"`
}

// SiteChangeListFilter defines visibility, search, type, and pagination filters.
type SiteChangeListFilter struct {
	// AllowedGroupIDs == nil means anonymous visitor (public non-exclusive groups only).
	// Non-nil means authenticated user's authorized group IDs.
	AllowedGroupIDs      []int64
	Authenticated        bool
	RestrictPublicGroups bool
	ChangeType           string // "" | "all" | "added" | "removed" | "price_changed"
	Query                string
	Page                 int
	PageSize             int
	ForceRefresh         bool
}

// SiteChangeListResult is returned by SiteChangeRepository.ListChanges and SiteChangeService.ListChanges.
type SiteChangeListResult struct {
	UpdatedAt *time.Time        `json:"updated_at"`
	Counts    SiteChangeCounts  `json:"counts"`
	Items     []SiteModelChange `json:"items"`
	Total     int64             `json:"total"`
	Page      int               `json:"page"`
	PageSize  int               `json:"page_size"`
}

// SiteCatalogBaseline carries a live catalog snapshot for atomic baseline resets.
type SiteCatalogBaseline struct {
	Fingerprint string
	Entries     []SiteCatalogSnapshotEntry
}

// SiteChangeCleanupFilter controls admin cleanup of historical site change rows.
type SiteChangeCleanupFilter struct {
	Mode          string `json:"mode"` // "all" | "before"
	ConfirmAll    bool   `json:"confirm_all"`
	BeforeDays    int    `json:"before_days"`    // required when Mode == "before" (>= 1)
	ChangeType    string `json:"change_type"`    // optional: "" | "all" | "added" | "removed" | "price_changed"
	GroupID       int64  `json:"group_id"`       // optional: 0 = all groups
	ResetBaseline bool   `json:"reset_baseline"` // true = rewrite baseline snapshot to current live catalog
}

// SiteChangeCleanupResult reports how many historical change rows were removed.
type SiteChangeCleanupResult struct {
	DeletedCount  int64 `json:"deleted_count"`
	BaselineReset bool  `json:"baseline_reset"`
}

// SiteChangeRepository persists catalog snapshots and site model change records.
type SiteChangeRepository interface {
	GetSnapshot(ctx context.Context) (fingerprint string, entries []SiteCatalogSnapshotEntry, found bool, err error)
	SaveSnapshotAndChanges(ctx context.Context, fingerprint string, entries []SiteCatalogSnapshotEntry, changes []SiteModelChange, retentionCutoff time.Time) error
	ListChanges(ctx context.Context, filter SiteChangeListFilter) (SiteChangeListResult, error)
	ClearChanges(ctx context.Context, cutoff *time.Time, changeType string, groupID int64, resetBaseline *SiteCatalogBaseline) (int64, error)
	DeleteChangeByID(ctx context.Context, id int64) (bool, error)
}

// SiteChangeService detects and serves model availability & pricing changes.
type SiteChangeService struct {
	plazaService *ModelPlazaService
	repo         SiteChangeRepository
	nowFunc      func() time.Time

	syncMu       sync.Mutex
	lastSyncedAt time.Time

	lifecycleMu sync.Mutex
	cancel      context.CancelFunc
	done        chan struct{}
}

// NewSiteChangeService constructs a SiteChangeService.
func NewSiteChangeService(plazaService *ModelPlazaService, repo SiteChangeRepository) *SiteChangeService {
	return &SiteChangeService{
		plazaService: plazaService,
		repo:         repo,
		nowFunc:      time.Now,
	}
}

// Start launches background periodic snapshot reconciliation.
func (s *SiteChangeService) Start(ctx context.Context) {
	if s == nil || s.plazaService == nil || s.repo == nil {
		return
	}
	s.lifecycleMu.Lock()
	if s.cancel != nil {
		s.lifecycleMu.Unlock()
		return
	}
	runCtx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	s.cancel = cancel
	s.done = done
	s.lifecycleMu.Unlock()

	go func() {
		defer close(done)
		// Wait briefly for initial pricing & migrations to settle, then establish/reconcile baseline.
		initialTimer := time.NewTimer(5 * time.Second)
		defer initialTimer.Stop()
		select {
		case <-runCtx.Done():
			return
		case <-initialTimer.C:
			if err := s.SyncNow(runCtx); err != nil && runCtx.Err() == nil {
				slog.Warn("site_changes_initial_sync_failed", "error", err)
			}
		}

		ticker := time.NewTicker(siteChangeBackgroundInterval)
		defer ticker.Stop()
		for {
			select {
			case <-runCtx.Done():
				return
			case <-ticker.C:
				if err := s.SyncNow(runCtx); err != nil && runCtx.Err() == nil {
					slog.Warn("site_changes_periodic_sync_failed", "error", err)
				}
			}
		}
	}()
}

// Stop terminates background reconciliation cleanly.
func (s *SiteChangeService) Stop() {
	if s == nil {
		return
	}
	s.lifecycleMu.Lock()
	cancel := s.cancel
	done := s.done
	s.cancel = nil
	s.done = nil
	s.lifecycleMu.Unlock()
	if cancel != nil {
		cancel()
	}
	if done != nil {
		<-done
	}
}

const (
	siteChangeForceRefreshCooldown = 5 * time.Second
)

// EnsureFresh reconciles the live catalog if cooldown has elapsed (or force is true with minimum cooldown).
func (s *SiteChangeService) EnsureFresh(ctx context.Context, force bool) error {
	if s == nil || s.plazaService == nil || s.repo == nil {
		return nil
	}
	s.syncMu.Lock()
	defer s.syncMu.Unlock()

	now := s.nowFunc().UTC()
	cooldown := siteChangeSyncCooldown
	if force {
		cooldown = siteChangeForceRefreshCooldown
	}
	if !s.lastSyncedAt.IsZero() && now.Sub(s.lastSyncedAt) < cooldown {
		return nil
	}
	return s.syncLocked(ctx, now)
}

// SyncNow forces an immediate catalog snapshot comparison (background ticker / internal hooks).
func (s *SiteChangeService) SyncNow(ctx context.Context) error {
	if s == nil || s.plazaService == nil || s.repo == nil {
		return nil
	}
	s.syncMu.Lock()
	defer s.syncMu.Unlock()
	return s.syncLocked(ctx, s.nowFunc().UTC())
}

func (s *SiteChangeService) syncLocked(ctx context.Context, now time.Time) error {
	groups, err := s.plazaService.ListGroups(ctx)
	if err != nil {
		return fmt.Errorf("list plaza groups: %w", err)
	}
	entries := BuildSiteCatalogSnapshot(groups)
	fingerprint, err := computeCatalogFingerprint(entries)
	if err != nil {
		return fmt.Errorf("compute catalog fingerprint: %w", err)
	}

	prevFingerprint, prevEntries, found, err := s.repo.GetSnapshot(ctx)
	if err != nil {
		return fmt.Errorf("load previous catalog snapshot: %w", err)
	}

	// Fast path: identical catalog, zero DB writes.
	if found && prevFingerprint == fingerprint {
		s.lastSyncedAt = now
		return nil
	}

	var changes []SiteModelChange
	if found {
		batchID := now.Format("20060102150405.000000000")
		changes = DiffCatalogSnapshots(prevEntries, entries, batchID, now)
	}
	// If !found, this is the initial baseline bootstrap: save snapshot with 0 change rows.

	retentionCutoff := now.AddDate(0, 0, -siteChangeDefaultRetentionDays)
	if err := s.repo.SaveSnapshotAndChanges(ctx, fingerprint, entries, changes, retentionCutoff); err != nil {
		return fmt.Errorf("save catalog snapshot and changes: %w", err)
	}
	s.lastSyncedAt = now
	return nil
}

// TriggerBackgroundRefresh performs a non-blocking Stale-While-Revalidate catalog sync
// detached from the caller's request context so read latency stays minimal and client
// disconnects cannot abort an in-flight snapshot reconciliation.
func (s *SiteChangeService) TriggerBackgroundRefresh() {
	if s == nil || s.plazaService == nil || s.repo == nil {
		return
	}
	if !s.syncMu.TryLock() {
		return
	}
	now := s.nowFunc().UTC()
	if !s.lastSyncedAt.IsZero() && now.Sub(s.lastSyncedAt) < siteChangeSyncCooldown {
		s.syncMu.Unlock()
		return
	}
	go func() {
		defer s.syncMu.Unlock()
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if err := s.syncLocked(ctx, now); err != nil {
			slog.Warn("site_changes_async_sync_failed", "error", err)
		}
	}()
}

// ListChanges reconciles catalog freshness (non-blocking SWR on normal reads, bounded sync on admin refresh)
// and returns visible site changes.
func (s *SiteChangeService) ListChanges(ctx context.Context, filter SiteChangeListFilter) (SiteChangeListResult, error) {
	if s == nil || s.repo == nil {
		return SiteChangeListResult{
			Items:    []SiteModelChange{},
			Page:     1,
			PageSize: 20,
		}, nil
	}
	if filter.ForceRefresh {
		if err := s.EnsureFresh(ctx, true); err != nil {
			slog.Warn("site_changes_sync_on_read_failed", "error", err)
		}
	} else {
		s.TriggerBackgroundRefresh()
	}
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.PageSize < 1 {
		filter.PageSize = 20
	}
	if filter.PageSize > 100 {
		filter.PageSize = 100
	}
	return s.repo.ListChanges(ctx, filter)
}

// ClearChanges deletes historical site change records matching the admin cleanup filter,
// optionally rewriting the catalog baseline snapshot atomically so the next sync does not
// re-emit diffs against a stale snapshot.
func (s *SiteChangeService) ClearChanges(ctx context.Context, filter SiteChangeCleanupFilter) (SiteChangeCleanupResult, error) {
	if s == nil || s.repo == nil {
		return SiteChangeCleanupResult{}, nil
	}

	mode := strings.ToLower(strings.TrimSpace(filter.Mode))
	var cutoff *time.Time
	now := s.nowFunc().UTC()
	switch mode {
	case "all":
		if filter.BeforeDays != 0 {
			return SiteChangeCleanupResult{}, infraerrors.BadRequest("INVALID_CLEANUP_FILTER", "before_days requires mode before")
		}
	case "before":
		if filter.BeforeDays < 1 || filter.BeforeDays > 3650 {
			return SiteChangeCleanupResult{}, infraerrors.BadRequest("INVALID_CLEANUP_FILTER", "before_days must be between 1 and 3650")
		}
		t := now.AddDate(0, 0, -filter.BeforeDays)
		cutoff = &t
	default:
		return SiteChangeCleanupResult{}, infraerrors.BadRequest("INVALID_CLEANUP_FILTER", "invalid cleanup mode")
	}

	changeType := strings.ToLower(strings.TrimSpace(filter.ChangeType))
	switch changeType {
	case "", "all":
		changeType = ""
	case SiteChangeTypeAdded, SiteChangeTypeRemoved, SiteChangeTypePriceChanged:
	default:
		return SiteChangeCleanupResult{}, infraerrors.BadRequest("INVALID_CLEANUP_FILTER", "invalid change_type")
	}

	if mode == "all" && changeType == "" && filter.GroupID == 0 && !filter.ConfirmAll {
		return SiteChangeCleanupResult{}, infraerrors.BadRequest("CONFIRM_CLEANUP_REQUIRED", "explicit confirmation required for full cleanup")
	}
	if filter.GroupID < 0 {
		return SiteChangeCleanupResult{}, infraerrors.BadRequest("INVALID_CLEANUP_FILTER", "group_id must be non-negative")
	}

	s.syncMu.Lock()
	defer s.syncMu.Unlock()

	var baseline *SiteCatalogBaseline
	if filter.ResetBaseline && s.plazaService != nil {
		groups, err := s.plazaService.ListGroups(ctx)
		if err != nil {
			return SiteChangeCleanupResult{}, fmt.Errorf("list plaza groups for baseline reset: %w", err)
		}
		entries := BuildSiteCatalogSnapshot(groups)
		fingerprint, err := computeCatalogFingerprint(entries)
		if err != nil {
			return SiteChangeCleanupResult{}, fmt.Errorf("compute catalog fingerprint for baseline reset: %w", err)
		}
		baseline = &SiteCatalogBaseline{
			Fingerprint: fingerprint,
			Entries:     entries,
		}
	}

	deleted, err := s.repo.ClearChanges(ctx, cutoff, changeType, filter.GroupID, baseline)
	if err != nil {
		return SiteChangeCleanupResult{}, infraerrors.InternalServer("SITE_CHANGE_CLEANUP_FAILED", "failed to clear site changes").WithCause(err)
	}
	if baseline != nil {
		s.lastSyncedAt = now
	}
	return SiteChangeCleanupResult{
		DeletedCount:  deleted,
		BaselineReset: baseline != nil,
	}, nil
}

// DeleteChangeByID removes a single site change record by its primary key ID.
func (s *SiteChangeService) DeleteChangeByID(ctx context.Context, id int64) (bool, error) {
	if s == nil || s.repo == nil {
		return false, nil
	}
	if id <= 0 {
		return false, fmt.Errorf("invalid change id")
	}
	s.syncMu.Lock()
	defer s.syncMu.Unlock()
	return s.repo.DeleteChangeByID(ctx, id)
}

// BuildSiteCatalogSnapshot converts ModelPlazaService groups into a deterministic sorted snapshot.
func BuildSiteCatalogSnapshot(groups []PlazaGroup) []SiteCatalogSnapshotEntry {
	entries := make([]SiteCatalogSnapshotEntry, 0, len(groups)*8)
	for i := range groups {
		g := &groups[i]
		for j := range g.Models {
			m := &g.Models[j]
			pricing := buildEffectivePricingSnapshot(g, m)
			platform := strings.TrimSpace(m.Platform)
			if platform == "" {
				platform = strings.TrimSpace(g.Platform)
			}
			entries = append(entries, SiteCatalogSnapshotEntry{
				GroupID:       g.ID,
				GroupName:     strings.TrimSpace(g.Name),
				GroupPlatform: platform,
				IsExclusive:   g.IsExclusive,
				ModelName:     strings.TrimSpace(m.Name),
				Pricing:       pricing,
			})
		}
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].GroupID != entries[j].GroupID {
			return entries[i].GroupID < entries[j].GroupID
		}
		return entries[i].ModelName < entries[j].ModelName
	})
	return entries
}

func detectSnapshotCategory(modelName string, billingMode string) string {
	n := strings.ToLower(modelName)
	if strings.Contains(n, "sora") ||
		strings.Contains(n, "veo") ||
		strings.Contains(n, "kling") ||
		strings.Contains(n, "runway") ||
		strings.Contains(n, "video") ||
		strings.Contains(n, "wan2") ||
		strings.Contains(n, "seedance") {
		return "video"
	}
	if billingMode == string(BillingModeImage) ||
		strings.Contains(n, "dall-e") ||
		strings.Contains(n, "gpt-image") ||
		strings.Contains(n, "imagen") ||
		strings.Contains(n, "flux") ||
		strings.Contains(n, "midjourney") ||
		strings.Contains(n, "cogview") ||
		strings.Contains(n, "ideogram") ||
		strings.Contains(n, "stable-diffusion") {
		return "image"
	}
	return "chat"
}

func buildEffectivePricingSnapshot(g *PlazaGroup, m *PlazaModel) SiteChangePricingSnapshot {
	billingMode := string(BillingModeToken)
	if m.Pricing != nil && m.Pricing.BillingMode != "" {
		billingMode = string(m.Pricing.BillingMode)
	}
	category := detectSnapshotCategory(m.Name, billingMode)

	rate := g.RateMultiplier
	if rate <= 0 {
		rate = 1
	}
	independent := false
	if category == "image" && g.ImageRateIndependent && g.ImageRateMultiplier > 0 {
		rate = g.ImageRateMultiplier
		independent = true
	} else if category == "video" && g.VideoRateIndependent && g.VideoRateMultiplier > 0 {
		rate = g.VideoRateMultiplier
		independent = true
	}

	snap := SiteChangePricingSnapshot{
		BillingMode:     billingMode,
		RateMultiplier:  roundPrice(rate),
		IndependentRate: independent,
	}

	var baseInput, baseOutput, baseCacheRead, baseCacheWrite, basePerRequest *float64
	if m.Pricing != nil {
		baseInput = scaleTokenToMillion(m.Pricing.InputPrice, rate)
		baseOutput = scaleTokenToMillion(m.Pricing.OutputPrice, rate)
		baseCacheRead = scaleTokenToMillion(m.Pricing.CacheReadPrice, rate)
		baseCacheWrite = scaleTokenToMillion(m.Pricing.CacheWritePrice, rate)
		basePerRequest = scaleUnitPrice(m.Pricing.PerRequestPrice, rate)
	}
	if m.OfficialPricing != nil && billingMode == string(BillingModeToken) {
		if baseInput == nil {
			baseInput = scaleTokenToMillion(m.OfficialPricing.InputPrice, rate)
		}
		if baseOutput == nil {
			baseOutput = scaleTokenToMillion(m.OfficialPricing.OutputPrice, rate)
		}
		if baseCacheRead == nil {
			baseCacheRead = scaleTokenToMillion(m.OfficialPricing.CacheReadPrice, rate)
		}
		if baseCacheWrite == nil {
			baseCacheWrite = scaleTokenToMillion(m.OfficialPricing.CacheWritePrice, rate)
		}
	}

	snap.Input = baseInput
	snap.Output = baseOutput
	snap.CacheRead = baseCacheRead
	snap.CacheWrite = baseCacheWrite
	snap.PerRequest = basePerRequest

	if m.Pricing != nil && len(m.Pricing.Intervals) > 0 {
		tiers := make([]SiteChangePricingTier, 0, len(m.Pricing.Intervals))
		for idx, iv := range m.Pricing.Intervals {
			label := strings.TrimSpace(iv.TierLabel)
			if label == "" {
				if idx == 0 {
					label = "Base"
				} else {
					label = fmt.Sprintf("Tier %d", idx+1)
				}
			}
			var maxTokens *int
			if iv.MaxTokens != nil {
				v := *iv.MaxTokens
				maxTokens = &v
			}
			tiers = append(tiers, SiteChangePricingTier{
				Label:      label,
				MinTokens:  iv.MinTokens,
				MaxTokens:  maxTokens,
				Input:      scaleTokenToMillion(iv.InputPrice, rate),
				Output:     scaleTokenToMillion(iv.OutputPrice, rate),
				CacheRead:  scaleTokenToMillion(iv.CacheReadPrice, rate),
				CacheWrite: scaleTokenToMillion(iv.CacheWritePrice, rate),
				PerRequest: scaleUnitPrice(iv.PerRequestPrice, rate),
			})
		}
		snap.Tiers = tiers
		// If image/per_request has tiered per-request price without top-level PerRequest, reflect first tier.
		if snap.PerRequest == nil && (billingMode == string(BillingModeImage) || billingMode == string(BillingModePerRequest)) {
			for _, tier := range tiers {
				if tier.PerRequest != nil {
					v := *tier.PerRequest
					snap.PerRequest = &v
					break
				}
			}
		}
	}

	return snap
}

func scaleTokenToMillion(perToken *float64, rate float64) *float64 {
	if perToken == nil || math.IsNaN(*perToken) || math.IsInf(*perToken, 0) {
		return nil
	}
	v := roundPrice((*perToken) * 1_000_000 * rate)
	return &v
}

func scaleUnitPrice(unit *float64, rate float64) *float64 {
	if unit == nil || math.IsNaN(*unit) || math.IsInf(*unit, 0) {
		return nil
	}
	v := roundPrice((*unit) * rate)
	return &v
}

func roundPrice(v float64) float64 {
	return math.Round(v*1e8) / 1e8
}

func computeCatalogFingerprint(entries []SiteCatalogSnapshotEntry) (string, error) {
	raw, err := json.Marshal(entries)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

type catalogKey struct {
	groupID   int64
	modelName string
}

// DiffCatalogSnapshots computes added, removed, and price_changed events between two snapshots.
func DiffCatalogSnapshots(
	prev []SiteCatalogSnapshotEntry,
	next []SiteCatalogSnapshotEntry,
	batchID string,
	occurredAt time.Time,
) []SiteModelChange {
	prevMap := make(map[catalogKey]SiteCatalogSnapshotEntry, len(prev))
	for _, e := range prev {
		prevMap[catalogKey{groupID: e.GroupID, modelName: e.ModelName}] = e
	}
	nextMap := make(map[catalogKey]SiteCatalogSnapshotEntry, len(next))
	for _, e := range next {
		nextMap[catalogKey{groupID: e.GroupID, modelName: e.ModelName}] = e
	}

	changes := make([]SiteModelChange, 0)

	// Added or price changed
	for _, curr := range next {
		key := catalogKey{groupID: curr.GroupID, modelName: curr.ModelName}
		old, existed := prevMap[key]
		if !existed {
			newCopy := clonePricingSnapshot(curr.Pricing)
			changes = append(changes, SiteModelChange{
				BatchID:       batchID,
				OccurredAt:    occurredAt,
				GroupID:       curr.GroupID,
				GroupName:     curr.GroupName,
				GroupPlatform: curr.GroupPlatform,
				IsExclusive:   curr.IsExclusive,
				ModelName:     curr.ModelName,
				ChangeType:    SiteChangeTypeAdded,
				Direction:     SiteChangeDirectionNone,
				BillingMode:   curr.Pricing.BillingMode,
				NewPricing:    &newCopy,
			})
			continue
		}

		changed, direction := comparePricingSnapshots(old.Pricing, curr.Pricing)
		if changed {
			oldCopy := clonePricingSnapshot(old.Pricing)
			newCopy := clonePricingSnapshot(curr.Pricing)
			changes = append(changes, SiteModelChange{
				BatchID:       batchID,
				OccurredAt:    occurredAt,
				GroupID:       curr.GroupID,
				GroupName:     curr.GroupName,
				GroupPlatform: curr.GroupPlatform,
				IsExclusive:   curr.IsExclusive,
				ModelName:     curr.ModelName,
				ChangeType:    SiteChangeTypePriceChanged,
				Direction:     direction,
				BillingMode:   curr.Pricing.BillingMode,
				OldPricing:    &oldCopy,
				NewPricing:    &newCopy,
			})
		}
	}

	// Removed
	for _, old := range prev {
		key := catalogKey{groupID: old.GroupID, modelName: old.ModelName}
		if _, exists := nextMap[key]; !exists {
			oldCopy := clonePricingSnapshot(old.Pricing)
			changes = append(changes, SiteModelChange{
				BatchID:       batchID,
				OccurredAt:    occurredAt,
				GroupID:       old.GroupID,
				GroupName:     old.GroupName,
				GroupPlatform: old.GroupPlatform,
				IsExclusive:   old.IsExclusive,
				ModelName:     old.ModelName,
				ChangeType:    SiteChangeTypeRemoved,
				Direction:     SiteChangeDirectionNone,
				BillingMode:   old.Pricing.BillingMode,
				OldPricing:    &oldCopy,
			})
		}
	}

	sort.Slice(changes, func(i, j int) bool {
		if changes[i].GroupID != changes[j].GroupID {
			return changes[i].GroupID < changes[j].GroupID
		}
		if changes[i].ChangeType != changes[j].ChangeType {
			return changes[i].ChangeType < changes[j].ChangeType
		}
		return changes[i].ModelName < changes[j].ModelName
	})

	return changes
}

func clonePricingSnapshot(src SiteChangePricingSnapshot) SiteChangePricingSnapshot {
	dst := SiteChangePricingSnapshot{
		BillingMode:     src.BillingMode,
		RateMultiplier:  src.RateMultiplier,
		IndependentRate: src.IndependentRate,
		Input:           cloneFloatPtr(src.Input),
		Output:          cloneFloatPtr(src.Output),
		CacheRead:       cloneFloatPtr(src.CacheRead),
		CacheWrite:      cloneFloatPtr(src.CacheWrite),
		PerRequest:      cloneFloatPtr(src.PerRequest),
	}
	if len(src.Tiers) > 0 {
		dst.Tiers = make([]SiteChangePricingTier, len(src.Tiers))
		for i, tier := range src.Tiers {
			var maxTok *int
			if tier.MaxTokens != nil {
				v := *tier.MaxTokens
				maxTok = &v
			}
			dst.Tiers[i] = SiteChangePricingTier{
				Label:      tier.Label,
				MinTokens:  tier.MinTokens,
				MaxTokens:  maxTok,
				Input:      cloneFloatPtr(tier.Input),
				Output:     cloneFloatPtr(tier.Output),
				CacheRead:  cloneFloatPtr(tier.CacheRead),
				CacheWrite: cloneFloatPtr(tier.CacheWrite),
				PerRequest: cloneFloatPtr(tier.PerRequest),
			}
		}
	}
	return dst
}

func cloneFloatPtr(v *float64) *float64 {
	if v == nil {
		return nil
	}
	c := *v
	return &c
}

func equalIntPtr(a, b *int) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}

func comparePricingSnapshots(oldP, newP SiteChangePricingSnapshot) (changed bool, direction string) {
	hasUp := false
	hasDown := false
	hasStructuralDiff := oldP.BillingMode != newP.BillingMode

	comparePtr := func(a, b *float64) {
		if a == nil && b == nil {
			return
		}
		if a == nil || b == nil {
			hasStructuralDiff = true
			return
		}
		diff := *b - *a
		if math.Abs(diff) <= siteChangePriceEpsilon {
			return
		}
		if diff > 0 {
			hasUp = true
		} else {
			hasDown = true
		}
	}

	comparePtr(oldP.Input, newP.Input)
	comparePtr(oldP.Output, newP.Output)
	comparePtr(oldP.CacheRead, newP.CacheRead)
	comparePtr(oldP.CacheWrite, newP.CacheWrite)
	comparePtr(oldP.PerRequest, newP.PerRequest)

	if len(oldP.Tiers) != len(newP.Tiers) {
		hasStructuralDiff = true
	} else {
		for i := range oldP.Tiers {
			ot, nt := oldP.Tiers[i], newP.Tiers[i]
			if ot.Label != nt.Label || ot.MinTokens != nt.MinTokens || !equalIntPtr(ot.MaxTokens, nt.MaxTokens) {
				hasStructuralDiff = true
			}
			comparePtr(ot.Input, nt.Input)
			comparePtr(ot.Output, nt.Output)
			comparePtr(ot.CacheRead, nt.CacheRead)
			comparePtr(ot.CacheWrite, nt.CacheWrite)
			comparePtr(ot.PerRequest, nt.PerRequest)
		}
	}

	if !hasUp && !hasDown && !hasStructuralDiff {
		return false, SiteChangeDirectionNone
	}
	switch {
	case hasUp && hasDown:
		return true, SiteChangeDirectionMixed
	case hasUp:
		return true, SiteChangeDirectionUp
	case hasDown:
		return true, SiteChangeDirectionDown
	default:
		return true, SiteChangeDirectionMixed
	}
}

// ScalePricingForUser adjusts a group-level pricing snapshot for a user-specific group multiplier.
func ScalePricingForUser(src *SiteChangePricingSnapshot, userRate float64) *SiteChangePricingSnapshot {
	if src == nil || src.IndependentRate || userRate <= 0 {
		return src
	}
	baseRate := src.RateMultiplier
	if baseRate <= 0 {
		baseRate = 1
	}
	if math.Abs(userRate-baseRate) <= siteChangePriceEpsilon {
		return src
	}
	factor := userRate / baseRate
	scaled := clonePricingSnapshot(*src)
	scaled.RateMultiplier = roundPrice(userRate)
	scalePtr := func(p *float64) *float64 {
		if p == nil {
			return nil
		}
		v := roundPrice(*p * factor)
		return &v
	}
	scaled.Input = scalePtr(scaled.Input)
	scaled.Output = scalePtr(scaled.Output)
	scaled.CacheRead = scalePtr(scaled.CacheRead)
	scaled.CacheWrite = scalePtr(scaled.CacheWrite)
	scaled.PerRequest = scalePtr(scaled.PerRequest)
	for i := range scaled.Tiers {
		scaled.Tiers[i].Input = scalePtr(scaled.Tiers[i].Input)
		scaled.Tiers[i].Output = scalePtr(scaled.Tiers[i].Output)
		scaled.Tiers[i].CacheRead = scalePtr(scaled.Tiers[i].CacheRead)
		scaled.Tiers[i].CacheWrite = scalePtr(scaled.Tiers[i].CacheWrite)
		scaled.Tiers[i].PerRequest = scalePtr(scaled.Tiers[i].PerRequest)
	}
	return &scaled
}

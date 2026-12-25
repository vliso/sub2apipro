//go:build unit

package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type memorySiteChangeRepo struct {
	hasSnapshot bool
	fingerprint string
	entries     []SiteCatalogSnapshotEntry
	changes     []SiteModelChange
	saveCalls   int
}

func (m *memorySiteChangeRepo) GetSnapshot(_ context.Context) (string, []SiteCatalogSnapshotEntry, bool, error) {
	if !m.hasSnapshot {
		return "", nil, false, nil
	}
	return m.fingerprint, append([]SiteCatalogSnapshotEntry(nil), m.entries...), true, nil
}

func (m *memorySiteChangeRepo) SaveSnapshotAndChanges(
	_ context.Context,
	fingerprint string,
	entries []SiteCatalogSnapshotEntry,
	changes []SiteModelChange,
	_ time.Time,
) error {
	m.saveCalls++
	m.hasSnapshot = true
	m.fingerprint = fingerprint
	m.entries = append([]SiteCatalogSnapshotEntry(nil), entries...)
	m.changes = append(m.changes, changes...)
	return nil
}

func (m *memorySiteChangeRepo) ListChanges(_ context.Context, filter SiteChangeListFilter) (SiteChangeListResult, error) {
	return SiteChangeListResult{
		Items:    append([]SiteModelChange(nil), m.changes...),
		Total:    int64(len(m.changes)),
		Page:     filter.Page,
		PageSize: filter.PageSize,
	}, nil
}

func (m *memorySiteChangeRepo) ClearChanges(
	_ context.Context,
	cutoff *time.Time,
	changeType string,
	groupID int64,
	resetBaseline *SiteCatalogBaseline,
) (int64, error) {
	kept := make([]SiteModelChange, 0, len(m.changes))
	var deleted int64
	for _, ch := range m.changes {
		match := true
		if cutoff != nil && !ch.OccurredAt.Before(*cutoff) {
			match = false
		}
		if changeType != "" && ch.ChangeType != changeType {
			match = false
		}
		if groupID > 0 && ch.GroupID != groupID {
			match = false
		}
		if match {
			deleted++
		} else {
			kept = append(kept, ch)
		}
	}
	m.changes = kept
	if resetBaseline != nil {
		m.hasSnapshot = true
		m.fingerprint = resetBaseline.Fingerprint
		m.entries = append([]SiteCatalogSnapshotEntry(nil), resetBaseline.Entries...)
	}
	return deleted, nil
}

func (m *memorySiteChangeRepo) DeleteChangeByID(_ context.Context, id int64) (bool, error) {
	for i, ch := range m.changes {
		if ch.ID == id {
			m.changes = append(m.changes[:i], m.changes[i+1:]...)
			return true, nil
		}
	}
	return false, nil
}

func scFloatPtr(v float64) *float64 { return &v }

func TestDiffCatalogSnapshots_AddedRemovedAndPriceChanged(t *testing.T) {
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)

	prev := []SiteCatalogSnapshotEntry{
		{
			GroupID:       1,
			GroupName:     "Gemini Group",
			GroupPlatform: "gemini",
			ModelName:     "gemini-nano-banana-3-c",
			Pricing: SiteChangePricingSnapshot{
				BillingMode:    "image",
				RateMultiplier: 1,
				PerRequest:     scFloatPtr(0.30),
			},
		},
		{
			GroupID:       1,
			GroupName:     "Gemini Group",
			GroupPlatform: "gemini",
			ModelName:     "gemini-old-model",
			Pricing: SiteChangePricingSnapshot{
				BillingMode:    "token",
				RateMultiplier: 1,
				Input:          scFloatPtr(2.0),
				Output:         scFloatPtr(8.0),
			},
		},
		{
			GroupID:       2,
			GroupName:     "OpenAI Group",
			GroupPlatform: "openai",
			ModelName:     "gpt-5",
			Pricing: SiteChangePricingSnapshot{
				BillingMode:    "token",
				RateMultiplier: 1,
				Input:          scFloatPtr(5.0),
				Output:         scFloatPtr(15.0),
			},
		},
	}

	next := []SiteCatalogSnapshotEntry{
		{
			GroupID:       1,
			GroupName:     "Gemini Group",
			GroupPlatform: "gemini",
			ModelName:     "gemini-nano-banana-3-c",
			Pricing: SiteChangePricingSnapshot{
				BillingMode:    "image",
				RateMultiplier: 1,
				PerRequest:     scFloatPtr(0.10), // price drop
			},
		},
		{
			GroupID:       1,
			GroupName:     "Gemini Group",
			GroupPlatform: "gemini",
			ModelName:     "gemini-nano-banana-2.1-c", // added
			Pricing: SiteChangePricingSnapshot{
				BillingMode:    "image",
				RateMultiplier: 1,
				PerRequest:     scFloatPtr(0.04),
			},
		},
		{
			GroupID:       2,
			GroupName:     "OpenAI Group",
			GroupPlatform: "openai",
			ModelName:     "gpt-5",
			Pricing: SiteChangePricingSnapshot{
				BillingMode:    "token",
				RateMultiplier: 1,
				Input:          scFloatPtr(6.0),  // price up
				Output:         scFloatPtr(18.0), // price up
			},
		},
	}

	changes := DiffCatalogSnapshots(prev, next, "batch-1", now)
	require.Len(t, changes, 4)

	byKey := map[string]SiteModelChange{}
	for _, ch := range changes {
		byKey[ch.ModelName] = ch
	}

	added := byKey["gemini-nano-banana-2.1-c"]
	require.Equal(t, SiteChangeTypeAdded, added.ChangeType)
	require.Equal(t, SiteChangeDirectionNone, added.Direction)
	require.NotNil(t, added.NewPricing)
	require.InDelta(t, 0.04, *added.NewPricing.PerRequest, 1e-9)

	dropped := byKey["gemini-nano-banana-3-c"]
	require.Equal(t, SiteChangeTypePriceChanged, dropped.ChangeType)
	require.Equal(t, SiteChangeDirectionDown, dropped.Direction)
	require.InDelta(t, 0.30, *dropped.OldPricing.PerRequest, 1e-9)
	require.InDelta(t, 0.10, *dropped.NewPricing.PerRequest, 1e-9)

	removed := byKey["gemini-old-model"]
	require.Equal(t, SiteChangeTypeRemoved, removed.ChangeType)
	require.NotNil(t, removed.OldPricing)
	require.Nil(t, removed.NewPricing)

	raised := byKey["gpt-5"]
	require.Equal(t, SiteChangeTypePriceChanged, raised.ChangeType)
	require.Equal(t, SiteChangeDirectionUp, raised.Direction)
}

func TestScalePricingForUser_RespectsIndependentRate(t *testing.T) {
	base := &SiteChangePricingSnapshot{
		BillingMode:    "token",
		RateMultiplier: 1.0,
		Input:          scFloatPtr(2.0),
		Output:         scFloatPtr(10.0),
	}
	scaled := ScalePricingForUser(base, 0.5)
	require.InDelta(t, 1.0, *scaled.Input, 1e-9)
	require.InDelta(t, 5.0, *scaled.Output, 1e-9)

	indep := &SiteChangePricingSnapshot{
		BillingMode:     "image",
		RateMultiplier:  1.0,
		IndependentRate: true,
		PerRequest:      scFloatPtr(0.10),
	}
	unchanged := ScalePricingForUser(indep, 0.5)
	require.InDelta(t, 0.10, *unchanged.PerRequest, 1e-9)
}

func TestSiteChangeService_ClearAndDelete(t *testing.T) {
	now := time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)
	repo := &memorySiteChangeRepo{
		changes: []SiteModelChange{
			{ID: 1, OccurredAt: now.AddDate(0, 0, -40), GroupID: 1, ModelName: "old-added", ChangeType: SiteChangeTypeAdded},
			{ID: 2, OccurredAt: now.AddDate(0, 0, -10), GroupID: 1, ModelName: "mid-removed", ChangeType: SiteChangeTypeRemoved},
			{ID: 3, OccurredAt: now.Add(-time.Hour), GroupID: 2, ModelName: "recent-price", ChangeType: SiteChangeTypePriceChanged},
		},
	}
	svc := NewSiteChangeService(nil, repo)
	svc.nowFunc = func() time.Time { return now }

	// 1. Delete older than 30 days -> removes ID 1 only.
	res, err := svc.ClearChanges(context.Background(), SiteChangeCleanupFilter{
		Mode:       "before",
		BeforeDays: 30,
	})
	require.NoError(t, err)
	require.Equal(t, int64(1), res.DeletedCount)
	require.Len(t, repo.changes, 2)

	// 2. Delete by single ID -> removes ID 2.
	deleted, err := svc.DeleteChangeByID(context.Background(), 2)
	require.NoError(t, err)
	require.True(t, deleted)
	require.Len(t, repo.changes, 1)

	deletedMissing, err := svc.DeleteChangeByID(context.Background(), 999)
	require.NoError(t, err)
	require.False(t, deletedMissing)

	// 3. Invalid mode / before_days rejected.
	_, err = svc.ClearChanges(context.Background(), SiteChangeCleanupFilter{Mode: "before", BeforeDays: 0})
	require.Error(t, err)
	_, err = svc.ClearChanges(context.Background(), SiteChangeCleanupFilter{Mode: "invalid"})
	require.Error(t, err)

	for _, filter := range []SiteChangeCleanupFilter{{}, {BeforeDays: 30}, {Mode: "all"}, {Mode: "all", ConfirmAll: true, BeforeDays: 30}} {
		_, err = svc.ClearChanges(context.Background(), filter)
		require.Error(t, err)
		require.Len(t, repo.changes, 1)
	}
	// 4. Clear all remaining.
	resAll, err := svc.ClearChanges(context.Background(), SiteChangeCleanupFilter{Mode: "all", ConfirmAll: true})
	require.NoError(t, err)
	require.Equal(t, int64(1), resAll.DeletedCount)
	require.Empty(t, repo.changes)
}

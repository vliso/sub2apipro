package service

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
)

const (
	defaultPricingWeeklyAuditInterval = 168 * time.Hour // 7 天全量核价红线
	minCatalogCountForDropGuard       = 50
)

// PricingPriceChange 记录核价同步中检测到的模型价格变动。
type PricingPriceChange struct {
	Model          string  `json:"model"`
	OldInputPrice  float64 `json:"old_input_price"`
	NewInputPrice  float64 `json:"new_input_price"`
	OldOutputPrice float64 `json:"old_output_price"`
	NewOutputPrice float64 `json:"new_output_price"`
	Direction      string  `json:"direction"` // "increased" | "decreased"
}

// PricingAuditSyncResult 手动触发核价同步的返回摘要。
type PricingAuditSyncResult struct {
	Synced            bool                 `json:"synced"`
	RemoteSyncSkipped bool                 `json:"remote_sync_skipped"`
	ModelCount        int                  `json:"model_count"`
	PriceIncreaseCnt  int                  `json:"price_increase_count"`
	PriceChanges      []PricingPriceChange `json:"price_changes,omitempty"`
}

// PricingSyncHealth 记录模型价格目录的持久化同步与每 7 天全量核价健康状态。
type PricingSyncHealth struct {
	LastSyncAt                  *time.Time           `json:"last_sync_at,omitempty"`
	LastSyncError               string               `json:"last_sync_error,omitempty"`
	ConsecutiveSyncFailures     int                  `json:"consecutive_sync_failures"`
	CurrentHash                 string               `json:"current_hash,omitempty"`
	ModelCount                  int                  `json:"model_count"`
	LastWeeklyAuditAt           *time.Time           `json:"last_weekly_audit_at,omitempty"`
	WeeklyAuditDueAt            *time.Time           `json:"weekly_audit_due_at,omitempty"`
	WeeklyAuditOverdue          bool                 `json:"weekly_audit_overdue"`
	LastRejectedCandidateReason string               `json:"last_rejected_candidate_reason,omitempty"`
	LastAuditPriceChanges       []PricingPriceChange `json:"last_audit_price_changes,omitempty"`
}

func (s *PricingService) now() time.Time {
	if s != nil && s.nowFunc != nil {
		return s.nowFunc().UTC()
	}
	return time.Now().UTC()
}

func (s *PricingService) weeklyAuditInterval() time.Duration {
	if s != nil && s.cfg != nil && s.cfg.Pricing.WeeklyAuditIntervalHours > 0 {
		return time.Duration(s.cfg.Pricing.WeeklyAuditIntervalHours) * time.Hour
	}
	return defaultPricingWeeklyAuditInterval
}

func (s *PricingService) getMetaFilePath() string {
	return filepath.Join(s.cfg.Pricing.DataDir, "model_pricing_meta.json")
}

func (s *PricingService) loadSyncHealthMeta() {
	if s == nil || s.cfg == nil || s.cfg.Pricing.DataDir == "" {
		return
	}
	raw, err := os.ReadFile(s.getMetaFilePath())
	if err != nil {
		return
	}
	var meta PricingSyncHealth
	if err := json.Unmarshal(raw, &meta); err != nil {
		logger.LegacyPrintf("service.pricing", "[Pricing] Failed to parse pricing meta file: %v", err)
		return
	}
	s.mu.Lock()
	s.syncHealth = meta
	s.mu.Unlock()
}

func cloneSyncHealth(src PricingSyncHealth) PricingSyncHealth {
	dst := src
	dst.LastSyncAt = cloneTimePtr(src.LastSyncAt)
	dst.LastWeeklyAuditAt = cloneTimePtr(src.LastWeeklyAuditAt)
	dst.WeeklyAuditDueAt = cloneTimePtr(src.WeeklyAuditDueAt)
	dst.LastAuditPriceChanges = slices.Clone(src.LastAuditPriceChanges)
	return dst
}

func (s *PricingService) persistSyncHealthSnapshot(snapshot PricingSyncHealth) {
	if s == nil || s.cfg == nil || s.cfg.Pricing.DataDir == "" {
		return
	}
	raw, err := json.MarshalIndent(snapshot, "", "  ")
	if err != nil {
		return
	}
	s.metaPersistMu.Lock()
	defer s.metaPersistMu.Unlock()
	if err := replacePricingFile(s.getMetaFilePath(), raw); err != nil {
		logger.LegacyPrintf("service.pricing", "[Pricing] Failed to persist pricing meta: %v", err)
	}
}

// GetSyncHealth 返回当前定价目录的同步状态与 7 天全量核价逾期状态（脱敏、可安全暴露给监控/运维）。
func (s *PricingService) GetSyncHealth() PricingSyncHealth {
	if s == nil {
		return PricingSyncHealth{WeeklyAuditOverdue: true}
	}
	now := s.now()
	interval := s.weeklyAuditInterval()

	s.mu.RLock()
	h := cloneSyncHealth(s.syncHealth)
	h.ModelCount = len(s.pricingData)
	if h.CurrentHash == "" {
		h.CurrentHash = s.localHash
	}
	s.mu.RUnlock()

	if h.LastWeeklyAuditAt == nil {
		h.WeeklyAuditOverdue = true
	} else {
		due := h.LastWeeklyAuditAt.Add(interval)
		h.WeeklyAuditDueAt = &due
		h.WeeklyAuditOverdue = !now.Before(due)
	}
	return h
}

func (s *PricingService) recordSyncSuccess(hash string, modelCount int, markWeeklyAudit bool) {
	now := s.now()
	due := now.Add(s.weeklyAuditInterval())

	s.mu.Lock()
	s.syncHealth.LastSyncAt = &now
	s.syncHealth.LastSyncError = ""
	s.syncHealth.ConsecutiveSyncFailures = 0
	s.syncHealth.CurrentHash = hash
	s.syncHealth.ModelCount = modelCount
	if markWeeklyAudit || s.syncHealth.LastWeeklyAuditAt == nil {
		s.syncHealth.LastWeeklyAuditAt = &now
		s.syncHealth.WeeklyAuditDueAt = &due
		s.syncHealth.WeeklyAuditOverdue = false
	}
	snapshot := cloneSyncHealth(s.syncHealth)
	s.mu.Unlock()

	s.persistSyncHealthSnapshot(snapshot)
}

func (s *PricingService) recordSyncFailure(reason string, rejectedCandidate bool) {
	s.mu.Lock()
	s.syncHealth.LastSyncError = reason
	s.syncHealth.ConsecutiveSyncFailures++
	if rejectedCandidate {
		s.syncHealth.LastRejectedCandidateReason = reason
	}
	failures := s.syncHealth.ConsecutiveSyncFailures
	snapshot := cloneSyncHealth(s.syncHealth)
	s.mu.Unlock()

	s.persistSyncHealthSnapshot(snapshot)

	if failures >= 2 || rejectedCandidate {
		logger.LegacyPrintf("service.pricing", "[Pricing][ALERT] Sync/candidate guard triggered (consecutive_failures=%d, rejected=%t): %s", failures, rejectedCandidate, reason)
	}
}

// validatePricingCandidateCatalog 防止上游空目录或截断缩水（>=50 条目时骤降超过 50%）覆盖有效生产价卡。
func validatePricingCandidateCatalog(existingCount, candidateCount int) error {
	if candidateCount <= 0 {
		return fmt.Errorf("candidate pricing catalog is empty (0 valid models)")
	}
	if existingCount >= minCatalogCountForDropGuard && candidateCount*2 < existingCount {
		return fmt.Errorf("candidate pricing catalog shrank abnormally from %d to %d models (>50%% drop)", existingCount, candidateCount)
	}
	return nil
}

// runWeeklyAuditIfDue 检查是否达到 168 小时全量核价窗口；若逾期且开启远端源则强制执行一次成对校验同步。
func (s *PricingService) runWeeklyAuditIfDue(remoteEnabled bool) {
	health := s.GetSyncHealth()
	if !health.WeeklyAuditOverdue {
		return
	}
	logger.LegacyPrintf("service.pricing", "[Pricing][ALERT] Weekly model pricing audit is due/overdue (last_weekly_audit=%v, model_count=%d)",
		health.LastWeeklyAuditAt, health.ModelCount)
	if !remoteEnabled {
		return
	}
	if err := s.downloadPricingData(); err != nil {
		logger.LegacyPrintf("service.pricing", "[Pricing][ALERT] Weekly pricing audit sync failed (previous snapshot preserved): %v", err)
		return
	}
	s.mu.RLock()
	hash := s.localHash
	count := len(s.pricingData)
	s.mu.RUnlock()
	s.recordSyncSuccess(hash, count, true)
	logger.LegacyPrintf("service.pricing", "[Pricing] Weekly pricing audit sync completed cleanly (models=%d, hash=%s)", count, hash[:min(8, len(hash))])
}

// RunManualAuditSync 供管理后台「立即核价」触发：执行一次成对校验同步（或本地重载），
// 记录价格上涨/下调差异并刷新 7 天核价周期时间戳。
func (s *PricingService) RunManualAuditSync() (*PricingAuditSyncResult, error) {
	if s == nil {
		return nil, fmt.Errorf("pricing service is unavailable")
	}

	// 快照旧价卡用于核价前后对比
	type ratePair struct {
		in, out float64
	}
	s.mu.RLock()
	oldSnapshot := make(map[string]ratePair, len(s.pricingData))
	for model, p := range s.pricingData {
		if p != nil {
			oldSnapshot[model] = ratePair{in: p.InputCostPerToken, out: p.OutputCostPerToken}
		}
	}
	s.mu.RUnlock()

	remoteEnabled := s.cfg != nil && len(s.cfg.Pricing.RemoteURL) > 0
	remoteSkipped := false
	reloadedCustom := false
	if remoteEnabled {
		if err := s.downloadPricingData(); err != nil {
			return nil, err
		}
	} else {
		remoteSkipped = true
		if s.hasCustomPricingFiles() {
			if err := s.reloadCustomPricingLayers(); err != nil {
				return nil, err
			}
			reloadedCustom = true
		}
	}

	s.mu.RLock()
	hash := s.localHash
	modelCount := len(s.pricingData)
	increased := make([]PricingPriceChange, 0)
	decreased := make([]PricingPriceChange, 0)
	for model, p := range s.pricingData {
		if p == nil {
			continue
		}
		prev, existed := oldSnapshot[model]
		if !existed {
			continue
		}
		const eps = 1e-12
		inDiff := p.InputCostPerToken - prev.in
		outDiff := p.OutputCostPerToken - prev.out
		if inDiff > eps || outDiff > eps {
			increased = append(increased, PricingPriceChange{
				Model:          model,
				OldInputPrice:  prev.in,
				NewInputPrice:  p.InputCostPerToken,
				OldOutputPrice: prev.out,
				NewOutputPrice: p.OutputCostPerToken,
				Direction:      "increased",
			})
		} else if inDiff < -eps || outDiff < -eps {
			decreased = append(decreased, PricingPriceChange{
				Model:          model,
				OldInputPrice:  prev.in,
				NewInputPrice:  p.InputCostPerToken,
				OldOutputPrice: prev.out,
				NewOutputPrice: p.OutputCostPerToken,
				Direction:      "decreased",
			})
		}
	}
	s.mu.RUnlock()

	sort.Slice(increased, func(i, j int) bool { return increased[i].Model < increased[j].Model })
	sort.Slice(decreased, func(i, j int) bool { return decreased[i].Model < decreased[j].Model })
	increaseCount := len(increased)

	// 涨价模型全量保留，避免被降价模型挤出 50 条展示上限导致漏报
	changes := make([]PricingPriceChange, 0, len(increased)+min(len(decreased), 50))
	changes = append(changes, increased...)
	if remain := 50 - len(changes); remain > 0 {
		if len(decreased) > remain {
			decreased = decreased[:remain]
		}
		changes = append(changes, decreased...)
	}

	s.mu.Lock()
	s.syncHealth.LastAuditPriceChanges = slices.Clone(changes)
	s.mu.Unlock()
	markWeeklyAudit := !remoteSkipped || reloadedCustom
	s.recordSyncSuccess(hash, modelCount, markWeeklyAudit)

	return &PricingAuditSyncResult{
		Synced:            true,
		RemoteSyncSkipped: remoteSkipped,
		ModelCount:        modelCount,
		PriceIncreaseCnt:  increaseCount,
		PriceChanges:      changes,
	}, nil
}

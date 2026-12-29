package service

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
)

const (
	defaultPricingWeeklyAuditInterval = 168 * time.Hour // 7 天全量核价红线
	minCatalogCountForDropGuard       = 50
)

// PricingRateChange 使用目录的原始单位，包含同一模型中同时上涨和下调的字段。
type PricingRateChange struct {
	Direction string  `json:"direction"`
	Field     string  `json:"field"`
	Old       float64 `json:"old"`
	New       float64 `json:"new"`
}

// PricingPriceChange 记录核价同步中检测到的模型价格变动。
type PricingPriceChange struct {
	Model          string              `json:"model"`
	OldInputPrice  float64             `json:"old_input_price"`
	NewInputPrice  float64             `json:"new_input_price"`
	OldOutputPrice float64             `json:"old_output_price"`
	NewOutputPrice float64             `json:"new_output_price"`
	Direction      string              `json:"direction"` // "increased" | "decreased"
	RateChanges    []PricingRateChange `json:"rate_changes,omitempty"`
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

// 核价时间、差异和基线作为一个文件原子替换。基线不进入管理 API。
type pricingSyncMeta struct {
	PricingSyncHealth
	AuditedRates pricingAuditBaseline `json:"audited_rates,omitempty"`
}

func (s *PricingService) loadSyncHealthMeta() {
	if s == nil || s.cfg == nil || s.cfg.Pricing.DataDir == "" {
		return
	}
	raw, err := os.ReadFile(s.getMetaFilePath())
	if err != nil {
		return
	}
	var meta pricingSyncMeta
	if err := json.Unmarshal(raw, &meta); err != nil {
		logger.LegacyPrintf("service.pricing", "[Pricing] Failed to parse pricing meta file: %v", err)
		return
	}
	// 老版本可能为无来源、零模型的空操作登记成功，不能据此延后核价。
	if meta.ModelCount == 0 && len(meta.AuditedRates) == 0 {
		meta.LastWeeklyAuditAt = nil
		meta.WeeklyAuditDueAt = nil
	}
	s.updateMu.Lock()
	defer s.updateMu.Unlock()
	s.auditBaseline = meta.AuditedRates
	s.mu.Lock()
	s.syncHealth = meta.PricingSyncHealth
	s.mu.Unlock()
}

func cloneSyncHealth(src PricingSyncHealth) PricingSyncHealth {
	dst := src
	dst.LastSyncAt = cloneTimePtr(src.LastSyncAt)
	dst.LastWeeklyAuditAt = cloneTimePtr(src.LastWeeklyAuditAt)
	dst.WeeklyAuditDueAt = cloneTimePtr(src.WeeklyAuditDueAt)
	dst.LastAuditPriceChanges = clonePriceChanges(src.LastAuditPriceChanges)
	return dst
}

func clonePriceChanges(changes []PricingPriceChange) []PricingPriceChange {
	out := slices.Clone(changes)
	for i := range out {
		out[i].RateChanges = slices.Clone(out[i].RateChanges)
	}
	return out
}

// 调用者持有 updateMu，不在计费读写锁内执行磁盘 I/O。
func (s *PricingService) persistSyncHealthSnapshot(snapshot PricingSyncHealth, rates pricingAuditBaseline) error {
	if s.cfg == nil || s.cfg.Pricing.DataDir == "" {
		return nil
	}
	raw, err := json.Marshal(pricingSyncMeta{PricingSyncHealth: snapshot, AuditedRates: rates})
	if err != nil {
		return err
	}
	return replacePricingFile(s.getMetaFilePath(), raw)
}

func (s *PricingService) modelCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.pricingData)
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

// commitPricingSyncLocked 仅在完整核价或首次成功同步时推进核价基线。
// 目录发布后为只读，计算差异期间只持有 updateMu，不阻塞计费读取。
func (s *PricingService) commitPricingSyncLocked(audit bool) (*PricingAuditSyncResult, error) {
	s.mu.RLock()
	data, hash, next := s.pricingData, s.localHash, s.syncHealth
	s.mu.RUnlock()

	now := s.now()
	next.LastSyncAt = &now
	next.LastSyncError = ""
	next.ConsecutiveSyncFailures = 0
	next.CurrentHash = hash
	next.ModelCount = len(data)
	baseline := s.auditBaseline
	result := &PricingAuditSyncResult{ModelCount: len(data)}
	if audit || next.LastWeeklyAuditAt == nil {
		rates := snapshotAuditRates(data)
		result.PriceChanges, result.PriceIncreaseCnt = diffAuditRates(baseline, rates)
		baseline = rates
		next.LastAuditPriceChanges = clonePriceChanges(result.PriceChanges)
		due := now.Add(s.weeklyAuditInterval())
		next.LastWeeklyAuditAt = &now
		next.WeeklyAuditDueAt = &due
		next.WeeklyAuditOverdue = false
	}

	if err := s.persistSyncHealthSnapshot(next, baseline); err != nil {
		err = fmt.Errorf("save pricing audit metadata: %w", err)
		s.mu.Lock()
		s.syncHealth.LastSyncError = err.Error()
		s.syncHealth.ConsecutiveSyncFailures++
		s.mu.Unlock()
		return nil, err
	}
	s.auditBaseline = baseline
	s.mu.Lock()
	s.syncHealth = next
	s.mu.Unlock()
	result.Synced = true
	return result, nil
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

	if err := s.persistSyncHealthSnapshot(snapshot, s.auditBaseline); err != nil {
		logger.LegacyPrintf("service.pricing", "[Pricing] Failed to persist pricing failure: %v", err)
	}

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

// 周检和手动核价共用同一条写路径。拿到锁后复核到期时间，避免重复下载覆盖差异。
func (s *PricingService) runWeeklyAuditIfDue(remoteEnabled bool) {
	if !remoteEnabled {
		return
	}
	s.updateMu.Lock()
	defer s.updateMu.Unlock()
	if !s.GetSyncHealth().WeeklyAuditOverdue {
		return
	}
	result, err := s.auditPricingLocked()
	if err != nil {
		logger.LegacyPrintf("service.pricing", "[Pricing][ALERT] Weekly pricing audit failed: %v", err)
		return
	}
	logger.LegacyPrintf("service.pricing", "[Pricing] Weekly pricing audit completed (models=%d, increases=%d)", result.ModelCount, result.PriceIncreaseCnt)
}

// RunManualAuditSync 供管理后台「立即核价」触发。
func (s *PricingService) RunManualAuditSync() (*PricingAuditSyncResult, error) {
	if s == nil || s.cfg == nil {
		return nil, fmt.Errorf("pricing service is unavailable")
	}
	s.updateMu.Lock()
	defer s.updateMu.Unlock()
	return s.auditPricingLocked()
}

// 热重载允许删除可选文件，手动核价则至少要实际读取一个来源。
func (s *PricingService) hasLocalAuditSource() bool {
	for _, path := range []string{s.cfg.Pricing.FallbackFile, s.cfg.Pricing.OverrideFile} {
		if strings.TrimSpace(path) == "" {
			continue
		}
		if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
			return true
		}
	}
	return false
}

func (s *PricingService) auditPricingLocked() (*PricingAuditSyncResult, error) {
	localOnly := strings.TrimSpace(s.cfg.Pricing.RemoteURL) == ""
	if localOnly {
		if !s.hasLocalAuditSource() {
			return nil, fmt.Errorf("pricing audit requires a remote or custom source")
		}
		if err := s.reloadCustomPricingLayersLocked(); err != nil {
			s.recordSyncFailure(err.Error(), true)
			return nil, err
		}
	} else if err := s.downloadPricingDataLocked(""); err != nil {
		return nil, err
	}

	result, err := s.commitPricingSyncLocked(true)
	if err != nil {
		return nil, err
	}
	result.RemoteSyncSkipped = localOnly
	return result, nil
}

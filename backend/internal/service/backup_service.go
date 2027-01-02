package service

import (
	"compress/gzip"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/robfig/cron/v3"

	"github.com/Wei-Shaw/sub2api/internal/config"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
)

const (
	settingKeyBackupS3Config = "backup_s3_config"
	settingKeyBackupSchedule = "backup_schedule"
	settingKeyBackupRecords  = "backup_records"

	backupObjectCleanupTimeout = 2 * time.Minute

	// backupScheduledLeaderLockKey gates the scheduled full-database backup so
	// that only one instance in a clustered deployment performs the
	// dump-and-upload each cycle. Without it every instance runs the cron
	// independently, producing N concurrent pg_dumps against the same database,
	// N× peak memory while the archive is uploaded, and N identical objects that
	// overwrite the same timestamped key. Every other periodic job in this
	// package is already gated the same way; the scheduled backup was the last
	// one that still fanned out across every instance.
	backupScheduledLeaderLockKey = "backup:scheduled:leader"
	// backupScheduledLeaderLockTTL bounds crash recovery only; the lock is
	// released as soon as the backup finishes. It must exceed the job's
	// worst-case runtime (the scheduled backup context is bounded at 30m) so the
	// lock cannot expire mid-dump and let a peer start a second backup.
	backupScheduledLeaderLockTTL = 35 * time.Minute
)

var (
	ErrBackupS3NotConfigured    = infraerrors.BadRequest("BACKUP_S3_NOT_CONFIGURED", "backup S3 storage is not configured")
	ErrBackupS3ConfigIncomplete = infraerrors.BadRequest("BACKUP_S3_CONFIG_INCOMPLETE", "backup S3 settings are incomplete")
	ErrBackupStoreMismatch      = infraerrors.Conflict("BACKUP_STORE_MISMATCH", "switch back to the original storage endpoint, region and bucket")
	ErrBackupStoreUnknown       = infraerrors.Conflict("BACKUP_STORE_UNKNOWN", "legacy backup storage is unknown; verify the original storage manually")
	ErrBackupNotFound           = infraerrors.NotFound("BACKUP_NOT_FOUND", "backup record not found")
	ErrBackupInProgress         = infraerrors.Conflict("BACKUP_IN_PROGRESS", "a backup is already in progress")
	ErrRestoreInProgress        = infraerrors.Conflict("RESTORE_IN_PROGRESS", "a restore is already in progress")
	ErrBackupRecordsCorrupt     = infraerrors.InternalServer("BACKUP_RECORDS_CORRUPT", "backup records data is corrupted")
	ErrBackupS3ConfigCorrupt    = infraerrors.InternalServer("BACKUP_S3_CONFIG_CORRUPT", "backup S3 config data is corrupted")
	ErrBackupArchiveProtected   = infraerrors.Conflict("BACKUP_ARCHIVE_PROTECTED", "explicit confirmation is required to delete an archived backup")
	ErrInvalidBackupExpiry      = infraerrors.BadRequest("INVALID_BACKUP_EXPIRE_DAYS", "backup expiration days must be zero or greater")

	// ErrSecretEncryptionKeyNotConfigured is returned when an S3 SecretAccessKey
	// would be encrypted with an auto-generated (ephemeral) key. That key is
	// regenerated on every process start, so the persisted ciphertext becomes
	// undecryptable after a restart/upgrade ("cipher: message authentication
	// failed"), silently breaking S3 backup/image storage (#4524). Mirrors the
	// existing guards for payments (payment.ProvideEncryptionKey) and TOTP
	// enablement, which likewise refuse to depend on an auto-generated key.
	ErrSecretEncryptionKeyNotConfigured = infraerrors.BadRequest(
		"SECRET_ENCRYPTION_KEY_NOT_CONFIGURED",
		"cannot store the S3 secret access key: no fixed secret encryption key is configured, so the auto-generated key would change on every restart and make the stored secret undecryptable after a restart or upgrade. Set a fixed TOTP_ENCRYPTION_KEY (e.g. generate one with `openssl rand -hex 32`) and try again",
	)
)

// ─── 接口定义 ───

// DBDumper abstracts database dump/restore operations
type DBDumper interface {
	Dump(ctx context.Context) (io.ReadCloser, error)
	Restore(ctx context.Context, data io.Reader) error
}

// BackupObjectStore abstracts object storage for backup files
type BackupObjectStore interface {
	Upload(ctx context.Context, key string, body io.Reader, contentType string) (sizeBytes int64, err error)
	UploadFile(ctx context.Context, key string, filePath string, contentType string) (sizeBytes int64, err error)
	Download(ctx context.Context, key string) (io.ReadCloser, error)
	Delete(ctx context.Context, key string) error
	PresignURL(ctx context.Context, key string, expiry time.Duration) (string, error)
	HeadBucket(ctx context.Context) error
}

// BackupObjectStoreFactory creates an object store from S3 config
type BackupObjectStoreFactory func(ctx context.Context, cfg *BackupS3Config) (BackupObjectStore, error)

// ─── 数据模型 ───

// BackupS3Config S3 兼容存储配置（支持 Cloudflare R2）
type BackupS3Config struct {
	Endpoint        string `json:"endpoint"` // e.g. https://<account_id>.r2.cloudflarestorage.com
	Region          string `json:"region"`   // R2 用 "auto"
	Bucket          string `json:"bucket"`
	AccessKeyID     string `json:"access_key_id"`
	SecretAccessKey string `json:"secret_access_key,omitempty"` //nolint:revive // field name follows AWS convention
	Prefix          string `json:"prefix"`                      // S3 key 前缀，如 "backups/"
	ForcePathStyle  bool   `json:"force_path_style"`
}

// IsConfigured 检查必要字段是否已配置
func (c *BackupS3Config) IsConfigured() bool {
	return c.Bucket != "" && c.AccessKeyID != "" && c.SecretAccessKey != ""
}

// BackupScheduleConfig 定时备份配置
type BackupScheduleConfig struct {
	Enabled        bool                        `json:"enabled"`
	CronExpr       string                      `json:"cron_expr"`    // cron 表达式，如 "0 2 * * *" 每天凌晨2点
	RetainDays     int                         `json:"retain_days"`  // 备份文件过期天数，默认14，0=不自动清理
	RetainCount    int                         `json:"retain_count"` // 最多保留份数，0=不限制
	MonthlyArchive *BackupMonthlyArchiveConfig `json:"monthly_archive,omitempty"`
}

// BackupRecord 备份记录
type BackupRecord struct {
	ID               string                `json:"id"`
	Status           string                `json:"status"`      // pending, running, completed, failed
	BackupType       string                `json:"backup_type"` // postgres
	Storage          string                `json:"storage,omitempty"`
	StoreID          string                `json:"store_id,omitempty"`
	LocalKey         string                `json:"local_key,omitempty"`
	FileName         string                `json:"file_name"`
	S3Key            string                `json:"s3_key"`
	SHA256           string                `json:"sha256,omitempty"`
	Parts            []BackupPart          `json:"parts,omitempty"`
	SizeBytes        int64                 `json:"size_bytes"`
	TriggeredBy      string                `json:"triggered_by"` // manual, scheduled
	ErrorMsg         string                `json:"error_message,omitempty"`
	StartedAt        string                `json:"started_at"`
	FinishedAt       string                `json:"finished_at,omitempty"`
	ExpiresAt        string                `json:"expires_at,omitempty"`     // 过期时间
	Progress         string                `json:"progress,omitempty"`       // "dumping", "uploading", ""
	RestoreStatus    string                `json:"restore_status,omitempty"` // "", "running", "completed", "failed"
	RestoreStartedAt string                `json:"restore_started_at,omitempty"`
	RestoreError     string                `json:"restore_error,omitempty"`
	RestoredAt       string                `json:"restored_at,omitempty"`
	MonthlyArchive   *BackupMonthlyArchive `json:"monthly_archive,omitempty"`
}

// BackupDownloadPart 描述一个可下载的备份分卷。
type BackupDownloadPart struct {
	Index     int    `json:"index"`
	SizeBytes int64  `json:"size_bytes"`
	URL       string `json:"url"`
}

// BackupDownloadResponse 是单文件和分卷下载响应的兼容表示。
type BackupDownloadResponse struct {
	Local bool                 `json:"local,omitempty"`
	URL   string               `json:"url,omitempty"`
	Parts []BackupDownloadPart `json:"parts,omitempty"`
}

// BackupService 数据库备份恢复服务
type BackupService struct {
	settingRepo SettingRepository
	dbCfg       *config.DatabaseConfig
	encryptor   SecretEncryptor
	// encryptionKeyConfigured mirrors cfg.Totp.EncryptionKeyConfigured: false
	// means the secret encryption key was auto-generated and does not survive a
	// restart. Durable-secret writers must refuse to persist new secrets in that
	// mode (#4524).
	encryptionKeyConfigured bool
	storeFactory            BackupObjectStoreFactory
	dumper                  DBDumper

	opMu      sync.Mutex // 保护 backingUp/restoring 标志
	backingUp bool
	restoring bool

	storeMu sync.Mutex // 保护 store/s3Cfg 缓存
	store   BackupObjectStore
	s3Cfg   *BackupS3Config

	recordsMu sync.Mutex // 保护 records 的 load/save 操作

	cronMu      sync.Mutex
	cronSched   *cron.Cron
	cronEntryID cron.EntryID
	cronExpr    string

	// lockCache/db elect a single leader for the scheduled backup across
	// instances; instanceID identifies this process as the lock owner. Injected
	// via SetLeaderLock — when both are nil the backup runs ungated
	// (single-instance / test behavior).
	lockCache  LeaderLockCache
	db         *sql.DB
	instanceID string

	wg            sync.WaitGroup     // 追踪活跃的备份/恢复 goroutine
	shuttingDown  atomic.Bool        // 阻止新备份启动
	bgCtx         context.Context    // 所有后台操作的 parent context
	bgCancel      context.CancelFunc // 取消所有活跃后台操作
	partSizeBytes int64              // 分卷阈值；生产使用 4 GiB，测试可注入更小值
}

func NewBackupService(
	settingRepo SettingRepository,
	cfg *config.Config,
	encryptor SecretEncryptor,
	storeFactory BackupObjectStoreFactory,
	dumper DBDumper,
) *BackupService {
	bgCtx, bgCancel := context.WithCancel(context.Background())
	return &BackupService{
		settingRepo:             settingRepo,
		dbCfg:                   &cfg.Database,
		encryptor:               encryptor,
		encryptionKeyConfigured: cfg.Totp.EncryptionKeyConfigured,
		storeFactory:            storeFactory,
		dumper:                  dumper,
		bgCtx:                   bgCtx,
		bgCancel:                bgCancel,
		partSizeBytes:           defaultBackupPartSizeBytes,
		instanceID:              uuid.NewString(),
	}
}

// SetLeaderLock injects the leader-lock cache and DB used to elect a single
// instance for the scheduled backup. When both are nil the scheduled backup runs
// ungated (single-instance / test behavior).
func (s *BackupService) SetLeaderLock(lockCache LeaderLockCache, db *sql.DB) {
	if s == nil {
		return
	}
	s.lockCache = lockCache
	s.db = db
}

// Start 启动定时备份调度器并清理孤立记录
func (s *BackupService) Start() {
	s.cronSched = cron.New()
	// A recently interrupted job may still belong to a live peer. Revisit it
	// after the maximum execution window rather than deleting it at startup.
	_, _ = s.cronSched.AddFunc("@every 5m", s.recoverStaleRecords)
	// Pick up changes made through another instance, including re-enabling
	// a disabled schedule. Every firing also checks the shared configuration.
	_, _ = s.cronSched.AddFunc("@every 30s", s.refreshCronSchedule)
	s.cronSched.Start()

	// 清理重启后孤立的 running 记录
	s.recoverStaleRecords()

	s.refreshCronSchedule()
}

func (s *BackupService) refreshCronSchedule() {
	s.cronMu.Lock()
	defer s.cronMu.Unlock()
	if s.shuttingDown.Load() {
		return
	}
	ctx, cancel := context.WithTimeout(s.bgCtx, 10*time.Second)
	defer cancel()
	schedule, err := s.GetSchedule(ctx)
	if err != nil {
		logger.LegacyPrintf("service.backup", "[Backup] 加载定时备份配置失败: %v", err)
		return
	}
	if err := s.applyCronScheduleLocked(schedule); err != nil {
		logger.LegacyPrintf("service.backup", "[Backup] 应用定时备份配置失败: %v", err)
	}
}

// recoverStaleRecords expires interrupted operations only after their maximum
// runtime. Re-read, status persistence and object deletion share the writer lock.
func (s *BackupService) recoverStaleRecords() {
	ctx, cancel := context.WithTimeout(s.bgCtx, 5*time.Minute)
	defer cancel()
	ctx, release, err := s.lockBackupRecordUpdates(ctx)
	if err != nil {
		return
	}
	defer release()
	records, err := s.loadRecordsLocked(ctx)
	if err != nil {
		return
	}
	now := time.Now()
	changed := false
	var stale []int
	for i := range records {
		if records[i].Status == "running" && records[i].MonthlyArchive == nil && backupOperationExpired(records[i].StartedAt, now) {
			records[i].Status = "failed"
			records[i].ErrorMsg = "interrupted by server restart"
			records[i].Progress = ""
			records[i].FinishedAt = now.Format(time.RFC3339)
			changed = true
			stale = append(stale, i)
		}
		if records[i].RestoreStatus == "running" {
			if records[i].RestoreStartedAt == "" {
				// Legacy restores have no operation timestamp. Give them a full
				// grace period; the backup's creation date says nothing about it.
				records[i].RestoreStartedAt = now.Format(time.RFC3339)
				changed = true
				continue
			}
			if !backupOperationExpired(records[i].RestoreStartedAt, now) {
				continue
			}
			records[i].RestoreStatus = "failed"
			records[i].RestoreError = "interrupted by server restart"
			changed = true
		}
	}
	if !changed {
		if err := cleanupLocalBackupArtifacts(records); err != nil {
			logger.LegacyPrintf("service.backup", "[Backup] cleaning interrupted temporary files: %v", err)
		}
		return
	}
	if err := s.saveRecordsLocked(ctx, records); err != nil {
		logger.LegacyPrintf("service.backup", "[Backup] 保存中断记录失败: %v", err)
		return // Never delete objects if the state transition did not commit.
	}
	for _, i := range stale {
		if cleanupErr := s.cleanupStaleBackupObjects(ctx, &records[i]); cleanupErr != nil {
			records[i].ErrorMsg = fmt.Sprintf("interrupted by server restart; cleanup failed, manual deletion may be required: %v", cleanupErr)
			logger.LegacyPrintf("service.backup", "[Backup] failed to clean stale backup objects for %s: %v", records[i].ID, cleanupErr)
		}
	}
	if len(stale) > 0 {
		if err := s.saveRecordsLocked(ctx, records); err != nil {
			logger.LegacyPrintf("service.backup", "[Backup] 保存中断清理结果失败: %v", err)
		}
	}
	if err := cleanupLocalBackupArtifacts(records); err != nil {
		logger.LegacyPrintf("service.backup", "[Backup] 清理本地备份残留失败: %v", err)
	}
}

func backupOperationExpired(started string, now time.Time) bool {
	at, err := time.Parse(time.RFC3339, started)
	return err == nil && now.Sub(at) > backupScheduledLeaderLockTTL
}

func (s *BackupService) cleanupStaleBackupObjects(ctx context.Context, record *BackupRecord) error {
	// A restored DB may describe the already committed local archive as running.
	if record != nil && record.Storage == "local" {
		return nil
	}
	if (record == nil || record.Storage != "local") && len(backupObjectKeys(record)) == 0 {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, backupObjectCleanupTimeout)
	defer cancel()
	return s.deleteBackupObjects(ctx, record)
}

// Stop 停止定时备份并等待活跃操作完成
func (s *BackupService) Stop() {
	s.shuttingDown.Store(true)

	var cronStopped context.Context
	s.cronMu.Lock()
	if s.cronSched != nil {
		cronStopped = s.cronSched.Stop()
	}
	s.cronMu.Unlock()

	// 等待活跃备份/恢复完成（最多 5 分钟）
	done := make(chan struct{})
	go func() {
		if cronStopped != nil {
			<-cronStopped.Done()
		}
		s.wg.Wait()
		close(done)
	}()
	select {
	case <-done:
		logger.LegacyPrintf("service.backup", "[Backup] all active operations finished")
	case <-time.After(5 * time.Minute):
		logger.LegacyPrintf("service.backup", "[Backup] shutdown timeout after 5min, cancelling active operations")
		if s.bgCancel != nil {
			s.bgCancel() // 取消所有后台操作
		}
		// 给 goroutine 时间响应取消并完成清理
		select {
		case <-done:
			logger.LegacyPrintf("service.backup", "[Backup] active operations cancelled and cleaned up")
		case <-time.After(10 * time.Second):
			logger.LegacyPrintf("service.backup", "[Backup] goroutine cleanup timed out")
		}
	}
}

// ─── S3 配置管理 ───

// EncryptionKeyConfigured reports whether a fixed (explicitly configured) secret
// encryption key is in use. When false the key is auto-generated on every start
// and secrets encrypted with it cannot be recovered after a restart, so callers
// that persist durable secrets must refuse to do so (#4524).
func (s *BackupService) EncryptionKeyConfigured() bool {
	return s != nil && s.encryptionKeyConfigured
}

func (s *BackupService) GetS3Config(ctx context.Context) (*BackupS3Config, error) {
	cfg, err := s.loadS3Config(ctx)
	if err != nil {
		return nil, err
	}
	if cfg == nil {
		return &BackupS3Config{}, nil
	}
	// 脱敏返回
	cfg.SecretAccessKey = ""
	return cfg, nil
}

// S3SecretConfigured reports whether an encrypted S3 secret is stored without
// exposing its value to the API client.
func (s *BackupService) S3SecretConfigured(ctx context.Context) (bool, error) {
	cfg, err := s.loadS3Config(ctx)
	if err != nil {
		return false, err
	}
	return cfg != nil && cfg.SecretAccessKey != "", nil
}

func (s *BackupService) UpdateS3Config(ctx context.Context, cfg BackupS3Config) (*BackupS3Config, error) {
	// An empty credential triplet disables S3. Other fields such as the UI's
	// default region and prefix do not turn an empty form into a partial config.
	if cfg.Bucket == "" && cfg.AccessKeyID == "" && cfg.SecretAccessKey == "" {
		if err := s.settingRepo.Delete(ctx, settingKeyBackupS3Config); err != nil {
			return nil, fmt.Errorf("clear s3 config: %w", err)
		}
		s.storeMu.Lock()
		s.store = nil
		s.s3Cfg = nil
		s.storeMu.Unlock()
		return &BackupS3Config{}, nil
	}

	if cfg.Endpoint != "" {
		if err := ValidateS3Endpoint(ctx, cfg.Endpoint); err != nil {
			return nil, infraerrors.BadRequest("INVALID_S3_ENDPOINT", err.Error())
		}
	}

	// 如果没提供 secret，保留原有值。loadS3Config 会解密，所以这里拿到的是明文，
	// 和调用方新填的 secret 一样，都必须走下面的加密再落库。
	if cfg.SecretAccessKey == "" {
		old, err := s.loadS3Config(ctx)
		if err != nil {
			return nil, err
		}
		if old != nil {
			cfg.SecretAccessKey = old.SecretAccessKey
		}
	}

	// 加密 SecretAccessKey。这一步不能只在“调用方填了新 secret”时做：表单保存成功
	// 后本函数会清空返回值里的 secret，所以第二次保存（改端点、存定时配置）送上来的
	// secret 是空的，会走上面的分支继承旧值。若那条路径跳过加密，明文就会覆盖掉库里
	// 的密文，而读取侧“兼容未加密旧数据”的回退会把这件事永久掩盖成一条日志。
	if cfg.SecretAccessKey != "" {
		// 拒绝用自动生成的临时密钥加密：该密钥每次重启都会变化，落库的密文在
		// 重启/升级后无法解密（#4524）。与支付、TOTP 的处理保持一致。
		if !s.encryptionKeyConfigured {
			return nil, ErrSecretEncryptionKeyNotConfigured
		}
		encrypted, err := s.encryptor.Encrypt(cfg.SecretAccessKey)
		if err != nil {
			return nil, fmt.Errorf("encrypt secret: %w", err)
		}
		cfg.SecretAccessKey = encrypted
	}

	data, err := json.Marshal(cfg)
	if err != nil {
		return nil, fmt.Errorf("marshal s3 config: %w", err)
	}
	if err := s.settingRepo.Set(ctx, settingKeyBackupS3Config, string(data)); err != nil {
		return nil, fmt.Errorf("save s3 config: %w", err)
	}

	// 清除缓存的 S3 客户端
	s.storeMu.Lock()
	s.store = nil
	s.s3Cfg = nil
	s.storeMu.Unlock()

	cfg.SecretAccessKey = ""
	return &cfg, nil
}

func (s *BackupService) TestS3Connection(ctx context.Context, cfg BackupS3Config) error {
	// 如果没提供 secret，仅允许在 endpoint 未变更时复用已保存密钥，防止把旧凭证导向外部探测端点
	if cfg.SecretAccessKey == "" {
		old, err := s.loadS3Config(ctx)
		if err != nil {
			return err
		}
		if old != nil {
			if normalizeS3Endpoint(cfg.Endpoint) != normalizeS3Endpoint(old.Endpoint) {
				return infraerrors.BadRequest("S3_SECRET_REQUIRED_ON_ENDPOINT_CHANGE", "secret_access_key is required when changing S3 endpoint")
			}
			cfg.SecretAccessKey = old.SecretAccessKey
		}
	}

	if cfg.Endpoint != "" {
		if err := ValidateS3Endpoint(ctx, cfg.Endpoint); err != nil {
			return infraerrors.BadRequest("INVALID_S3_ENDPOINT", err.Error())
		}
	}

	if cfg.Bucket == "" || cfg.AccessKeyID == "" || cfg.SecretAccessKey == "" {
		return fmt.Errorf("incomplete S3 config: bucket, access_key_id, secret_access_key are required")
	}

	store, err := s.storeFactory(ctx, &cfg)
	if err != nil {
		return err
	}
	return store.HeadBucket(ctx)
}

func normalizeS3Endpoint(raw string) string {
	return strings.TrimRight(strings.TrimSpace(raw), "/")
}

// ValidateS3Endpoint validates a custom S3 endpoint URL and blocks cloud metadata
// and link-local/unspecified SSRF targets while allowing legitimate self-hosted endpoints.
func ValidateS3Endpoint(ctx context.Context, raw string) error {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil
	}
	parsed, err := url.Parse(trimmed)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return fmt.Errorf("invalid S3 endpoint URL")
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "https" && scheme != "http" {
		return fmt.Errorf("invalid S3 endpoint scheme: %s", parsed.Scheme)
	}
	if parsed.User != nil {
		return fmt.Errorf("S3 endpoint must not contain credentials")
	}
	if port := parsed.Port(); port != "" {
		num, convErr := strconv.Atoi(port)
		if convErr != nil || num <= 0 || num > 65535 {
			return fmt.Errorf("invalid S3 endpoint port: %s", port)
		}
	}
	host := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(parsed.Hostname())), ".")
	if host == "" {
		return fmt.Errorf("invalid S3 endpoint host")
	}
	if isBlockedS3MetadataHost(host) {
		return fmt.Errorf("S3 endpoint host is not allowed: %s", host)
	}
	if ip := net.ParseIP(host); ip != nil {
		if IsBlockedS3MetadataIP(ip) {
			return fmt.Errorf("S3 endpoint IP is not allowed: %s", ip.String())
		}
		return nil
	}
	resolveCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	ips, lookupErr := net.DefaultResolver.LookupIP(resolveCtx, "ip", host)
	if lookupErr != nil {
		return fmt.Errorf("resolve S3 endpoint host %s: %w", host, lookupErr)
	}
	if len(ips) == 0 {
		return fmt.Errorf("S3 endpoint host resolved to no IP: %s", host)
	}
	for _, ip := range ips {
		if IsBlockedS3MetadataIP(ip) {
			return fmt.Errorf("S3 endpoint resolved to blocked IP: %s", ip.String())
		}
	}
	return nil
}

func isBlockedS3MetadataHost(host string) bool {
	switch host {
	case "metadata", "metadata.google.internal", "metadata.goog", "metadata.azure.internal", "instance-data":
		return true
	default:
		return strings.HasSuffix(host, ".metadata.google.internal")
	}
}

var blockedS3MetadataPrefixes = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"), // CGNAT / Alibaba Cloud IMDS (100.100.100.200)
	netip.MustParsePrefix("fd00:ec2::/32"), // AWS EC2 IPv6 IMDS
}

// IsBlockedS3MetadataIP checks whether an IP targets cloud metadata, link-local,
// CGNAT, unspecified, or multicast ranges (including IPv4-mapped IPv6 forms).
func IsBlockedS3MetadataIP(ip net.IP) bool {
	if ip == nil {
		return true
	}
	addr, ok := netip.AddrFromSlice(ip)
	if !ok {
		return true
	}
	addr = addr.Unmap()
	if addr.IsLinkLocalUnicast() || addr.IsLinkLocalMulticast() || addr.IsUnspecified() || addr.IsMulticast() {
		return true
	}
	for _, pfx := range blockedS3MetadataPrefixes {
		if pfx.Contains(addr) {
			return true
		}
	}
	return false
}

// ─── 定时备份管理 ───

func (s *BackupService) GetSchedule(ctx context.Context) (*BackupScheduleConfig, error) {
	raw, err := s.settingRepo.GetValue(ctx, settingKeyBackupSchedule)
	if err != nil && !errors.Is(err, ErrSettingNotFound) {
		return nil, fmt.Errorf("load backup schedule: %w", err)
	}
	if raw == "" {
		return &BackupScheduleConfig{RetainDays: 14, RetainCount: 10}, nil
	}
	var cfg BackupScheduleConfig
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		return nil, infraerrors.InternalServer("BACKUP_SCHEDULE_CORRUPT", "backup schedule data is corrupted")
	}
	return &cfg, nil
}

func (s *BackupService) UpdateSchedule(ctx context.Context, cfg BackupScheduleConfig) (*BackupScheduleConfig, error) {
	if err := validateBackupRetention(&cfg); err != nil {
		return nil, err
	}
	if cfg.Enabled && cfg.CronExpr == "" {
		return nil, infraerrors.BadRequest("INVALID_CRON", "cron expression is required when schedule is enabled")
	}
	// 验证 cron 表达式
	if cfg.CronExpr != "" {
		parser := cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow)
		if _, err := parser.Parse(cfg.CronExpr); err != nil {
			return nil, infraerrors.BadRequest("INVALID_CRON", fmt.Sprintf("invalid cron expression: %v", err))
		}
	}

	data, err := json.Marshal(cfg)
	if err != nil {
		return nil, fmt.Errorf("marshal schedule config: %w", err)
	}
	s.cronMu.Lock()
	defer s.cronMu.Unlock()
	if err := s.settingRepo.Set(ctx, settingKeyBackupSchedule, string(data)); err != nil {
		return nil, fmt.Errorf("save schedule config: %w", err)
	}

	// 应用或停止定时任务
	if err := s.applyCronScheduleLocked(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

func (s *BackupService) applyCronScheduleLocked(cfg *BackupScheduleConfig) error {
	expr := cfg.CronExpr
	if !cfg.Enabled {
		expr = ""
	}
	if expr == s.cronExpr {
		return nil
	}
	if s.cronSched == nil {
		return fmt.Errorf("cron scheduler not initialized")
	}
	var entryID cron.EntryID
	if expr != "" {
		id, err := s.cronSched.AddFunc(expr, func() {
			s.runScheduledBackup(expr)
		})
		if err != nil {
			return infraerrors.BadRequest("INVALID_CRON", fmt.Sprintf("failed to schedule: %v", err))
		}
		entryID = id
		logger.LegacyPrintf("service.backup", "[Backup] 定时备份已启用: %s", expr)
	} else {
		logger.LegacyPrintf("service.backup", "[Backup] 定时备份已停用")
	}
	if s.cronEntryID != 0 {
		s.cronSched.Remove(s.cronEntryID)
	}
	s.cronEntryID, s.cronExpr = entryID, expr
	return nil
}

func (s *BackupService) runScheduledBackup(expr string) {
	s.wg.Add(1)
	defer s.wg.Done()

	ctx, cancel := context.WithTimeout(s.bgCtx, 30*time.Minute)
	defer cancel()

	// 多实例保护: 集群部署时只让 leader 执行定时备份, 避免每个实例各自对同一个
	// 数据库跑一次全量 dump、上传时峰值内存翻倍、以及多份同名对象互相覆盖。
	// 手动触发的备份 (CreateBackup/StartBackup) 不受此限, 运维仍可随时在任一节点强制备份。
	release, ok := tryAcquireSingletonLeaderLock(ctx, s.lockCache, s.db, backupScheduledLeaderLockKey, s.instanceID, backupScheduledLeaderLockTTL)
	if !ok {
		logger.LegacyPrintf("service.backup", "[Backup] 定时备份跳过: 本实例非 leader")
		return
	}
	defer release()

	// 读取定时备份配置中的过期天数
	schedule, err := s.GetSchedule(ctx)
	if err != nil {
		logger.LegacyPrintf("service.backup", "[Backup] 加载备份配置失败: %v", err)
		return
	}
	if !schedule.Enabled || schedule.CronExpr != expr || expr == "" {
		return
	}
	expireDays := schedule.RetainDays

	logger.LegacyPrintf("service.backup", "[Backup] 开始执行定时备份, 过期天数: %d", expireDays)
	record, err := s.createBackup(ctx, "scheduled", expireDays, schedule)
	if err != nil {
		if errors.Is(err, ErrBackupInProgress) {
			logger.LegacyPrintf("service.backup", "[Backup] 定时备份跳过: 已有备份正在进行中")
		} else {
			logger.LegacyPrintf("service.backup", "[Backup] 定时备份失败: %v", err)
		}
		return
	}
	logger.LegacyPrintf("service.backup", "[Backup] 定时备份完成: id=%s size=%d", record.ID, record.SizeBytes)

	// 清理过期备份（复用已加载的 schedule）
	if err := s.cleanupOldBackups(ctx, schedule); err != nil {
		logger.LegacyPrintf("service.backup", "[Backup] 清理过期备份失败: %v", err)
	}
}

// ─── 备份/恢复核心 ───

// CreateBackup 创建全量数据库备份并上传到 S3。
// expireDays: 备份过期天数，0=永不过期，默认14天
func (s *BackupService) CreateBackup(ctx context.Context, triggeredBy string, expireDays int) (*BackupRecord, error) {
	return s.createBackup(ctx, triggeredBy, expireDays, nil)
}

func (s *BackupService) createBackup(ctx context.Context, triggeredBy string, expireDays int, schedule *BackupScheduleConfig) (*BackupRecord, error) {
	if expireDays < 0 {
		return nil, ErrInvalidBackupExpiry
	}
	if s.shuttingDown.Load() {
		return nil, infraerrors.ServiceUnavailable("SERVER_SHUTTING_DOWN", "server is shutting down")
	}

	s.opMu.Lock()
	if s.backingUp {
		s.opMu.Unlock()
		return nil, ErrBackupInProgress
	}
	if s.restoring {
		s.opMu.Unlock()
		return nil, ErrRestoreInProgress
	}
	s.backingUp = true
	s.opMu.Unlock()
	defer func() {
		s.opMu.Lock()
		s.backingUp = false
		s.opMu.Unlock()
	}()

	s3Cfg, objectStore, storage, err := s.backupDestination(ctx)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	backupID := uuid.New().String()[:8]
	fileName := fmt.Sprintf("%s_%s_%s.sql.gz", s.dbCfg.DBName, now.Format("20060102_150405"), backupID)
	var s3Key string
	if storage == "s3" {
		s3Key = s.buildS3Key(s3Cfg, fileName)
	}

	var expiresAt string
	if expireDays > 0 {
		expiresAt = now.AddDate(0, 0, expireDays).Format(time.RFC3339)
	}

	record := &BackupRecord{
		ID:          backupID,
		Status:      "running",
		BackupType:  "postgres",
		Storage:     storage,
		FileName:    fileName,
		S3Key:       s3Key,
		StoreID:     backupStoreID(s3Cfg),
		TriggeredBy: triggeredBy,
		StartedAt:   now.Format(time.RFC3339),
		ExpiresAt:   expiresAt,
	}

	archivePath, sizeBytes, sha256Hex, err := s.createCompressedBackupFile(ctx)
	if err != nil {
		record.Status = "failed"
		record.ErrorMsg = err.Error()
		record.FinishedAt = time.Now().Format(time.RFC3339)
		_ = s.persistBackupState(record)
		return record, err
	}
	defer func() { _ = cleanupBackupFiles(archivePath) }()
	record.SizeBytes = sizeBytes
	record.SHA256 = sha256Hex
	if err := s.saveRecord(ctx, record); err != nil {
		return nil, fmt.Errorf("save initial record: %w", err)
	}
	if err := s.persistBackupArchive(ctx, record, objectStore, s3Cfg, archivePath); err != nil {
		record.Status = "failed"
		record.ErrorMsg = err.Error()
		record.FinishedAt = time.Now().Format(time.RFC3339)
		_ = s.persistBackupState(record)
		return record, err
	}

	record.Status = "completed"
	record.FinishedAt = time.Now().Format(time.RFC3339)
	if err := s.saveRecordWithArchive(ctx, record, schedule); err != nil {
		if record.Storage == "local" {
			_ = s.deleteBackupObjects(context.Background(), record)
		}
		return record, fmt.Errorf("save completed backup: %w", err)
	}

	return record, nil
}

// StartBackup 异步创建备份，立即返回 running 状态的记录
func (s *BackupService) StartBackup(ctx context.Context, triggeredBy string, expireDays int) (*BackupRecord, error) {
	if expireDays < 0 {
		return nil, ErrInvalidBackupExpiry
	}
	if s.shuttingDown.Load() {
		return nil, infraerrors.ServiceUnavailable("SERVER_SHUTTING_DOWN", "server is shutting down")
	}

	s.opMu.Lock()
	if s.backingUp {
		s.opMu.Unlock()
		return nil, ErrBackupInProgress
	}
	if s.restoring {
		s.opMu.Unlock()
		return nil, ErrRestoreInProgress
	}
	s.backingUp = true
	s.opMu.Unlock()

	// 初始化阶段出错时自动重置标志
	launched := false
	defer func() {
		if !launched {
			s.opMu.Lock()
			s.backingUp = false
			s.opMu.Unlock()
		}
	}()

	// 在返回前加载 S3 配置和创建 store，避免 goroutine 中配置被修改
	s3Cfg, objectStore, storage, err := s.backupDestination(ctx)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	backupID := uuid.New().String()[:8]
	fileName := fmt.Sprintf("%s_%s_%s.sql.gz", s.dbCfg.DBName, now.Format("20060102_150405"), backupID)
	var s3Key string
	if storage == "s3" {
		s3Key = s.buildS3Key(s3Cfg, fileName)
	}

	var expiresAt string
	if expireDays > 0 {
		expiresAt = now.AddDate(0, 0, expireDays).Format(time.RFC3339)
	}

	record := &BackupRecord{
		ID:          backupID,
		Status:      "running",
		BackupType:  "postgres",
		Storage:     storage,
		FileName:    fileName,
		S3Key:       s3Key,
		StoreID:     backupStoreID(s3Cfg),
		TriggeredBy: triggeredBy,
		StartedAt:   now.Format(time.RFC3339),
		ExpiresAt:   expiresAt,
		Progress:    "pending",
	}

	if err := s.saveRecord(ctx, record); err != nil {
		return nil, fmt.Errorf("save initial record: %w", err)
	}

	launched = true
	// 在启动 goroutine 前完成拷贝，避免数据竞争
	result := *record

	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		defer func() {
			s.opMu.Lock()
			s.backingUp = false
			s.opMu.Unlock()
		}()
		defer func() {
			if r := recover(); r != nil {
				logger.LegacyPrintf("service.backup", "[Backup] panic recovered: %v", r)
				record.Status = "failed"
				record.ErrorMsg = fmt.Sprintf("internal panic: %v", r)
				record.Progress = ""
				record.FinishedAt = time.Now().Format(time.RFC3339)
				_ = s.persistBackupState(record)
			}
		}()
		s.executeBackup(record, objectStore, s3Cfg)
	}()

	return &result, nil
}

// executeBackup 后台执行备份（独立于 HTTP context）
func (s *BackupService) executeBackup(record *BackupRecord, objectStore BackupObjectStore, s3Cfg *BackupS3Config) {
	ctx, cancel := context.WithTimeout(s.bgCtx, 30*time.Minute)
	defer cancel()

	// 阶段1: pg_dump -> gzip 临时文件
	record.Progress = "dumping"
	_ = s.persistBackupState(record)
	archivePath, sizeBytes, sha256Hex, err := s.createCompressedBackupFile(ctx)
	if err != nil {
		record.Status = "failed"
		record.ErrorMsg = err.Error()
		record.Progress = ""
		record.FinishedAt = time.Now().Format(time.RFC3339)
		_ = s.persistBackupState(record)
		return
	}
	defer func() { _ = cleanupBackupFiles(archivePath) }()
	record.SizeBytes = sizeBytes
	record.SHA256 = sha256Hex

	// 阶段2: 本地持久化或上传到对象存储。
	if record.Storage == "local" {
		record.Progress = "saving"
	} else {
		record.Progress = "uploading"
	}
	_ = s.persistBackupState(record)
	if err := s.persistBackupArchive(ctx, record, objectStore, s3Cfg, archivePath); err != nil {
		record.Status = "failed"
		record.ErrorMsg = err.Error()
		record.Progress = ""
		record.FinishedAt = time.Now().Format(time.RFC3339)
		_ = s.persistBackupState(record)
		return
	}

	record.SizeBytes = sizeBytes
	record.Status = "completed"
	record.Progress = ""
	record.FinishedAt = time.Now().Format(time.RFC3339)
	// 终态落库同样使用有界超时与重试，避免瞬时 DB 抖动把已完成备份永久留在 running 状态。
	var saveErr error
	for attempt := 0; attempt < 3; attempt++ {
		saveCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		saveErr = s.saveRecordWithArchive(saveCtx, record, nil)
		cancel()
		if saveErr == nil {
			break
		}
		time.Sleep(time.Duration(attempt+1) * 200 * time.Millisecond)
	}
	if saveErr != nil {
		logger.LegacyPrintf("service.backup", "[Backup] 保存备份终态记录失败: %v", saveErr)
		// 清理已持久化的本地或对象存储归档，并将记录收敛为 failed 防止孤儿与永久 running。
		cleanCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		_ = s.deleteBackupObjects(cleanCtx, record)
		cancel()
		record.Status = "failed"
		record.ErrorMsg = "persist completed record failed: " + saveErr.Error()
		_ = s.persistBackupState(record)
	}
}

func (s *BackupService) backupDestination(ctx context.Context) (*BackupS3Config, BackupObjectStore, string, error) {
	cfg, err := s.loadS3Config(ctx)
	if err != nil {
		return nil, nil, "", err
	}
	if cfg == nil {
		return nil, nil, "local", nil
	}
	if cfg.IsConfigured() {
		store, err := s.getOrCreateStore(ctx, cfg)
		if err != nil {
			return nil, nil, "", fmt.Errorf("init object store: %w", err)
		}
		return cfg, store, "s3", nil
	}
	if cfg.Endpoint != "" || cfg.Region != "" || cfg.Bucket != "" || cfg.AccessKeyID != "" || cfg.SecretAccessKey != "" || cfg.Prefix != "" || cfg.ForcePathStyle {
		return nil, nil, "", ErrBackupS3ConfigIncomplete
	}
	return nil, nil, "local", nil
}

func localBackupDirectory() string {
	return filepath.Join(config.GetDataDir(), "backups")
}

func localBackupPathForID(id string) (string, error) {
	if len(id) != 8 {
		return "", ErrBackupNotFound
	}
	if _, err := hex.DecodeString(id); err != nil {
		return "", ErrBackupNotFound
	}
	root, err := filepath.Abs(localBackupDirectory())
	if err != nil {
		return "", fmt.Errorf("resolve local backup directory: %w", err)
	}
	path := filepath.Join(root, id+".sql.gz")
	if filepath.Dir(path) != root {
		return "", ErrBackupNotFound
	}
	return path, nil
}

func localBackupPath(record *BackupRecord) (string, error) {
	if record == nil || record.LocalKey != record.ID+".sql.gz" {
		return "", ErrBackupNotFound
	}
	return localBackupPathForID(record.ID)
}

func ensureLocalBackupDirectory(directory string) error {
	if err := makeBackupDirectory(directory); err != nil {
		return fmt.Errorf("create local backup directory: %w", err)
	}
	info, err := os.Lstat(directory)
	if err != nil {
		return fmt.Errorf("inspect local backup directory: %w", err)
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return errors.New("local backup path is not a directory")
	}
	if err := os.Chmod(directory, 0700); err != nil {
		return fmt.Errorf("secure local backup directory: %w", err)
	}
	return nil
}

func persistLocalBackup(record *BackupRecord, archivePath string) error {
	directory := localBackupDirectory()
	if err := ensureLocalBackupDirectory(directory); err != nil {
		return err
	}
	finalPath, err := localBackupPathForID(record.ID)
	if err != nil {
		return err
	}
	temp, err := createBackupTemp(directory, ".backup-"+record.ID+"-*.tmp")
	if err != nil {
		return fmt.Errorf("create local backup file: %w", err)
	}
	tempPath := temp.Name()
	defer func() { _ = os.Remove(tempPath) }()
	if err := temp.Chmod(0600); err != nil {
		_ = temp.Close()
		return fmt.Errorf("secure local backup file: %w", err)
	}
	source, err := os.Open(archivePath)
	if err != nil {
		_ = temp.Close()
		return fmt.Errorf("open backup archive: %w", err)
	}
	_, copyErr := io.Copy(temp, source)
	closeSourceErr := source.Close()
	syncErr := temp.Sync()
	closeTempErr := temp.Close()
	if err := errors.Join(copyErr, closeSourceErr, syncErr, closeTempErr); err != nil {
		return fmt.Errorf("write local backup: %w", err)
	}
	if err := os.Link(tempPath, finalPath); err != nil {
		return fmt.Errorf("publish local backup: %w", err)
	}
	if err := os.Remove(tempPath); err != nil {
		_ = os.Remove(finalPath)
		return fmt.Errorf("remove temporary local backup: %w", err)
	}
	record.LocalKey = record.ID + ".sql.gz"
	return nil
}

func (s *BackupService) persistBackupArchive(ctx context.Context, record *BackupRecord, objectStore BackupObjectStore, cfg *BackupS3Config, archivePath string) error {
	if record.Storage == "local" {
		return persistLocalBackup(record, archivePath)
	}
	if objectStore == nil || cfg == nil {
		return ErrBackupS3NotConfigured
	}
	return s.uploadBackupArchive(ctx, record, objectStore, cfg, archivePath)
}

// OpenLocalBackup opens a completed local archive after validating its generated key.
func (s *BackupService) OpenLocalBackup(ctx context.Context, backupID string) (*os.File, string, error) {
	record, err := s.GetBackupRecord(ctx, backupID)
	if err != nil {
		return nil, "", err
	}
	if record.Status != "completed" || record.Storage != "local" {
		return nil, "", infraerrors.BadRequest("BACKUP_NOT_LOCAL", "backup is not stored locally")
	}
	path, err := localBackupPath(record)
	if err != nil {
		return nil, "", err
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, "", fmt.Errorf("open local backup: %w", err)
	}
	info, err := file.Stat()
	if err != nil {
		_ = file.Close()
		return nil, "", fmt.Errorf("inspect local backup: %w", err)
	}
	if !info.Mode().IsRegular() {
		_ = file.Close()
		return nil, "", ErrBackupNotFound
	}
	return file, filepath.Base(record.FileName), nil
}

func (s *BackupService) createCompressedBackupFile(ctx context.Context) (string, int64, string, error) {
	dumpReader, err := s.dumper.Dump(ctx)
	if err != nil {
		return "", 0, "", fmt.Errorf("pg_dump: %w", err)
	}
	archive, err := createBackupTemp("", "sub2api-backup-*.sql.gz")
	if err != nil {
		_ = dumpReader.Close()
		return "", 0, "", fmt.Errorf("create backup archive: %w", err)
	}
	archivePath := archive.Name()

	hash := sha256.New()
	gzWriter := gzip.NewWriter(io.MultiWriter(archive, hash))
	_, copyErr := io.Copy(gzWriter, dumpReader)
	if closeErr := gzWriter.Close(); copyErr == nil && closeErr != nil {
		copyErr = closeErr
	}
	if closeErr := dumpReader.Close(); copyErr == nil && closeErr != nil {
		copyErr = closeErr
	}
	if closeErr := archive.Close(); copyErr == nil && closeErr != nil {
		copyErr = closeErr
	}
	if copyErr != nil {
		_ = cleanupBackupFiles(archivePath)
		return "", 0, "", fmt.Errorf("gzip/dump failed: %w", copyErr)
	}

	info, err := os.Stat(archivePath)
	if err != nil {
		_ = cleanupBackupFiles(archivePath)
		return "", 0, "", fmt.Errorf("stat backup archive: %w", err)
	}
	return archivePath, info.Size(), hex.EncodeToString(hash.Sum(nil)), nil
}

func (s *BackupService) uploadBackupArchive(ctx context.Context, record *BackupRecord, objectStore BackupObjectStore, cfg *BackupS3Config, archivePath string) error {
	info, err := os.Stat(archivePath)
	if err != nil {
		return fmt.Errorf("stat backup archive: %w", err)
	}
	partSize := s.partSizeBytes
	if partSize <= 0 {
		partSize = defaultBackupPartSizeBytes
	}
	if info.Size() <= partSize {
		if _, err := objectStore.UploadFile(ctx, record.S3Key, archivePath, "application/gzip"); err != nil {
			cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), backupObjectCleanupTimeout)
			cleanupErr := deleteBackupObjectKeys(cleanupCtx, objectStore, record)
			cleanupCancel()
			return errors.Join(fmt.Errorf("backup upload: %w", err), cleanupErr)
		}
		record.Parts = nil
		return nil
	}

	localParts, err := splitBackupFile(archivePath, partSize)
	if err != nil {
		return fmt.Errorf("split backup archive: %w", err)
	}
	defer func() {
		paths := make([]string, 0, len(localParts))
		for _, part := range localParts {
			paths = append(paths, part.Path)
		}
		_ = cleanupBackupFiles(paths...)
	}()
	if cfg == nil {
		return errors.New("backup S3 config is unavailable for split upload")
	}

	record.S3Key = ""
	record.Parts = make([]BackupPart, 0, len(localParts))
	partRoot := strings.TrimRight(s.buildS3Key(cfg, record.ID), "/")
	for _, part := range localParts {
		record.Parts = append(record.Parts, BackupPart{
			Index:     part.Index,
			S3Key:     s.buildBackupPartKey(partRoot, part.Index),
			SizeBytes: part.SizeBytes,
			SHA256:    part.SHA256,
		})
	}
	if err := s.saveRecord(ctx, record); err != nil {
		return fmt.Errorf("save split backup plan: %w", err)
	}
	for i, part := range localParts {
		if _, err := objectStore.UploadFile(ctx, record.Parts[i].S3Key, part.Path, "application/octet-stream"); err != nil {
			// PUT 可能已经在对象存储端成功、但客户端因超时收到错误；
			// 因此失败时清理整份分卷计划，而不只清理此前返回成功的卷。
			cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), backupObjectCleanupTimeout)
			cleanupErr := deleteBackupObjectKeys(cleanupCtx, objectStore, record)
			cleanupCancel()
			return errors.Join(fmt.Errorf("upload backup part %d: %w", part.Index, err), cleanupErr)
		}
	}
	return nil
}

func (s *BackupService) buildBackupPartKey(root string, index int) string {
	return fmt.Sprintf("%s/payload.part-%06d", strings.TrimRight(root, "/"), index)
}

// BackupRestoreOptions 控制备份恢复的安全校验行为。
type BackupRestoreOptions struct {
	// AllowUnverifiedLegacy 允许恢复缺少 SHA-256 完整性校验摘要的历史旧备份。
	// 默认为 false，须由管理员显式破窗确认后方可开启。
	AllowUnverifiedLegacy bool
}

func hasVerifiedBackupChecksum(record *BackupRecord) bool {
	if record == nil {
		return false
	}
	if strings.TrimSpace(record.SHA256) != "" {
		return true
	}
	if len(record.Parts) == 0 {
		return false
	}
	for _, part := range record.Parts {
		if strings.TrimSpace(part.SHA256) == "" {
			return false
		}
	}
	return true
}

// RestoreBackup 同步从指定备份恢复数据库（默认要求具备 SHA-256 完整性校验）。
func (s *BackupService) RestoreBackup(ctx context.Context, backupID string) error {
	return s.RestoreBackupWithOptions(ctx, backupID, BackupRestoreOptions{})
}

// RestoreBackupWithOptions 同步从指定备份恢复数据库。
func (s *BackupService) RestoreBackupWithOptions(ctx context.Context, backupID string, opts BackupRestoreOptions) error {
	if s.shuttingDown.Load() {
		return infraerrors.ServiceUnavailable("SERVER_SHUTTING_DOWN", "server is shutting down")
	}

	s.opMu.Lock()
	if s.restoring {
		s.opMu.Unlock()
		return ErrRestoreInProgress
	}
	if s.backingUp {
		s.opMu.Unlock()
		return ErrBackupInProgress
	}
	s.restoring = true
	s.opMu.Unlock()
	defer func() {
		s.opMu.Lock()
		s.restoring = false
		s.opMu.Unlock()
	}()

	record, err := s.GetBackupRecord(ctx, backupID)
	if err != nil {
		return err
	}
	if record.Status != "completed" {
		return infraerrors.BadRequest("BACKUP_NOT_COMPLETED", "can only restore from a completed backup")
	}
	if record.Storage == "local" {
		if !hasVerifiedBackupChecksum(record) && !opts.AllowUnverifiedLegacy {
			return infraerrors.BadRequest("BACKUP_CHECKSUM_REQUIRED", "backup record is missing SHA-256 checksum; explicitly confirm legacy unverified restore to proceed")
		}
		path, err := localBackupPath(record)
		if err != nil {
			if record.LocalKey != "" {
				return err
			}
			path, err = localBackupPathForID(record.ID)
			if err != nil {
				return err
			}
		}
		return s.restoreArchive(ctx, path, record.SHA256)
	}

	objectStore, err := s.storeForBackup(ctx, record)
	if err != nil {
		return fmt.Errorf("init object store: %w", err)
	}
	if !hasVerifiedBackupChecksum(record) && !opts.AllowUnverifiedLegacy {
		return infraerrors.BadRequest("BACKUP_CHECKSUM_REQUIRED", "backup record is missing SHA-256 checksum; explicitly confirm legacy unverified restore to proceed")
	}

	if len(record.Parts) > 0 {
		archivePath, err := s.downloadBackupParts(ctx, objectStore, record.Parts)
		if err != nil {
			return err
		}
		defer func() { _ = cleanupBackupFiles(archivePath) }()
		return s.restoreArchive(ctx, archivePath, record.SHA256)
	}

	if record.SHA256 != "" {
		archivePath, err := s.downloadSingleBackupWithChecksum(ctx, objectStore, record.S3Key, record.SHA256)
		if err != nil {
			return err
		}
		defer func() { _ = cleanupBackupFiles(archivePath) }()
		return s.restoreArchive(ctx, archivePath, "")
	}

	// 旧记录（无 SHA256）从 S3 流式下载（PgDumper.Restore 仍拦截不安全 psql 元命令）
	body, err := objectStore.Download(ctx, record.S3Key)
	if err != nil {
		return fmt.Errorf("S3 download failed: %w", err)
	}
	defer func() { _ = body.Close() }()

	// 流式解压 gzip -> psql（不将全部数据加载到内存）
	gzReader, err := gzip.NewReader(body)
	if err != nil {
		return fmt.Errorf("gzip reader: %w", err)
	}
	defer func() { _ = gzReader.Close() }()

	// 流式恢复
	if err := s.dumper.Restore(ctx, gzReader); err != nil {
		return fmt.Errorf("pg restore: %w", err)
	}

	return nil
}

// StartRestore 异步恢复备份，立即返回（默认要求具备 SHA-256 完整性校验）。
func (s *BackupService) StartRestore(ctx context.Context, backupID string) (*BackupRecord, error) {
	return s.StartRestoreWithOptions(ctx, backupID, BackupRestoreOptions{})
}

// StartRestoreWithOptions 异步恢复备份，立即返回。
func (s *BackupService) StartRestoreWithOptions(ctx context.Context, backupID string, opts BackupRestoreOptions) (*BackupRecord, error) {
	if s.shuttingDown.Load() {
		return nil, infraerrors.ServiceUnavailable("SERVER_SHUTTING_DOWN", "server is shutting down")
	}

	s.opMu.Lock()
	if s.restoring {
		s.opMu.Unlock()
		return nil, ErrRestoreInProgress
	}
	if s.backingUp {
		s.opMu.Unlock()
		return nil, ErrBackupInProgress
	}
	s.restoring = true
	s.opMu.Unlock()

	// 初始化阶段出错时自动重置标志
	launched := false
	defer func() {
		if !launched {
			s.opMu.Lock()
			s.restoring = false
			s.opMu.Unlock()
		}
	}()

	record, err := s.GetBackupRecord(ctx, backupID)
	if err != nil {
		return nil, err
	}
	if record.Status != "completed" {
		return nil, infraerrors.BadRequest("BACKUP_NOT_COMPLETED", "can only restore from a completed backup")
	}

	var objectStore BackupObjectStore
	if record.Storage != "local" {
		objectStore, err = s.storeForBackup(ctx, record)
		if err != nil {
			return nil, fmt.Errorf("init object store: %w", err)
		}
	}
	if !hasVerifiedBackupChecksum(record) && !opts.AllowUnverifiedLegacy {
		return nil, infraerrors.BadRequest("BACKUP_CHECKSUM_REQUIRED", "backup record is missing SHA-256 checksum; explicitly confirm legacy unverified restore to proceed")
	}

	// Re-read and reserve under the same lock used by cleanup/deletion. A prior
	// read above may have become stale while S3 configuration was being loaded.
	record, err = s.beginBackupRestore(ctx, record)
	if err != nil {
		return nil, err
	}

	launched = true
	result := *record

	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		defer func() {
			s.opMu.Lock()
			s.restoring = false
			s.opMu.Unlock()
		}()
		defer func() {
			if r := recover(); r != nil {
				logger.LegacyPrintf("service.backup", "[Backup] restore panic recovered: %v", r)
				record.RestoreStatus = "failed"
				record.RestoreError = fmt.Sprintf("internal panic: %v", r)
				_ = s.saveRestoreRecord(context.Background(), record)
			}
		}()
		s.executeRestore(record, objectStore)
	}()

	return &result, nil
}

// executeRestore 后台执行恢复
func (s *BackupService) executeRestore(record *BackupRecord, objectStore BackupObjectStore) {
	ctx, cancel := context.WithTimeout(s.bgCtx, 30*time.Minute)
	defer cancel()
	before, loadErr := s.loadRecords(ctx)
	if loadErr != nil {
		record.RestoreStatus = "failed"
		record.RestoreError = "cannot snapshot backup inventory before restore"
		_ = s.saveRestoreRecord(context.Background(), record)
		return
	}
	saveResult := func() error { return s.saveRestoreWithInventory(context.Background(), record, before) }

	if record.Storage == "local" {
		path, err := localBackupPath(record)
		if err == nil {
			err = s.restoreArchive(ctx, path, record.SHA256)
		}
		if err != nil {
			record.RestoreStatus = "failed"
			record.RestoreError = fmt.Sprintf("local restore: %v", err)
		} else {
			record.RestoreStatus = "completed"
			record.RestoredAt = time.Now().Format(time.RFC3339)
		}
		if saveErr := saveResult(); saveErr != nil {
			logger.LegacyPrintf("service.backup", "[Backup] 保存本地恢复记录失败: %v", saveErr)
		}
		return
	}

	if len(record.Parts) > 0 {
		archivePath, err := s.downloadBackupParts(ctx, objectStore, record.Parts)
		if err != nil {
			record.RestoreStatus = "failed"
			record.RestoreError = err.Error()
			_ = saveResult()
			return
		}
		defer func() { _ = cleanupBackupFiles(archivePath) }()
		if err := s.restoreArchive(ctx, archivePath, record.SHA256); err != nil {
			record.RestoreStatus = "failed"
			record.RestoreError = fmt.Sprintf("pg restore: %v", err)
			_ = saveResult()
			return
		}
		record.RestoreStatus = "completed"
		record.RestoredAt = time.Now().Format(time.RFC3339)
		if err := saveResult(); err != nil {
			logger.LegacyPrintf("service.backup", "[Backup] 保存恢复记录失败: %v", err)
		}
		return
	}

	if record.SHA256 != "" {
		archivePath, err := s.downloadSingleBackupWithChecksum(ctx, objectStore, record.S3Key, record.SHA256)
		if err != nil {
			record.RestoreStatus = "failed"
			record.RestoreError = err.Error()
			_ = saveResult()
			return
		}
		defer func() { _ = cleanupBackupFiles(archivePath) }()
		if err := s.restoreArchive(ctx, archivePath, ""); err != nil {
			record.RestoreStatus = "failed"
			record.RestoreError = fmt.Sprintf("pg restore: %v", err)
			_ = saveResult()
			return
		}
		record.RestoreStatus = "completed"
		record.RestoredAt = time.Now().Format(time.RFC3339)
		if err := saveResult(); err != nil {
			logger.LegacyPrintf("service.backup", "[Backup] 保存恢复记录失败: %v", err)
		}
		return
	}

	body, err := objectStore.Download(ctx, record.S3Key)
	if err != nil {
		record.RestoreStatus = "failed"
		record.RestoreError = fmt.Sprintf("S3 download failed: %v", err)
		_ = saveResult()
		return
	}
	defer func() { _ = body.Close() }()

	gzReader, err := gzip.NewReader(body)
	if err != nil {
		record.RestoreStatus = "failed"
		record.RestoreError = fmt.Sprintf("gzip reader: %v", err)
		_ = saveResult()
		return
	}
	defer func() { _ = gzReader.Close() }()

	if err := s.dumper.Restore(ctx, gzReader); err != nil {
		record.RestoreStatus = "failed"
		record.RestoreError = fmt.Sprintf("pg restore: %v", err)
		_ = saveResult()
		return
	}

	record.RestoreStatus = "completed"
	record.RestoredAt = time.Now().Format(time.RFC3339)
	if err := saveResult(); err != nil {
		logger.LegacyPrintf("service.backup", "[Backup] 保存恢复记录失败: %v", err)
	}
}

func (s *BackupService) downloadBackupParts(ctx context.Context, objectStore BackupObjectStore, parts []BackupPart) (path string, err error) {
	if len(parts) == 0 {
		return "", errors.New("backup parts are empty")
	}
	ordered := append([]BackupPart(nil), parts...)
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].Index < ordered[j].Index })
	for i, part := range ordered {
		if part.Index != i+1 || part.S3Key == "" || part.SizeBytes <= 0 {
			return "", fmt.Errorf("invalid backup part metadata at index %d", i+1)
		}
	}

	archive, err := createBackupTemp("", "sub2api-restore-*.sql.gz")
	if err != nil {
		return "", fmt.Errorf("create restore archive: %w", err)
	}
	path = archive.Name()
	cleanup := func() {
		_ = archive.Close()
		_ = cleanupBackupFiles(path)
	}

	for _, part := range ordered {
		body, downloadErr := objectStore.Download(ctx, part.S3Key)
		if downloadErr != nil {
			cleanup()
			return "", fmt.Errorf("download backup part %d: %w", part.Index, downloadErr)
		}
		hash := sha256.New()
		written, copyErr := io.Copy(io.MultiWriter(archive, hash), body)
		closeErr := body.Close()
		if copyErr != nil {
			cleanup()
			return "", fmt.Errorf("read backup part %d: %w", part.Index, copyErr)
		}
		if closeErr != nil {
			cleanup()
			return "", fmt.Errorf("close backup part %d: %w", part.Index, closeErr)
		}
		if written != part.SizeBytes {
			cleanup()
			return "", fmt.Errorf("backup part %d size mismatch: got %d, want %d", part.Index, written, part.SizeBytes)
		}
		if part.SHA256 != "" && !strings.EqualFold(part.SHA256, hex.EncodeToString(hash.Sum(nil))) {
			cleanup()
			return "", fmt.Errorf("backup part %d checksum mismatch", part.Index)
		}
	}
	if err := archive.Close(); err != nil {
		_ = cleanupBackupFiles(path)
		return "", fmt.Errorf("close restore archive: %w", err)
	}
	return path, nil
}

func (s *BackupService) downloadSingleBackupWithChecksum(ctx context.Context, objectStore BackupObjectStore, s3Key, expectedSHA256 string) (string, error) {
	archive, err := createBackupTemp("", "sub2api-restore-*.sql.gz")
	if err != nil {
		return "", fmt.Errorf("create restore archive: %w", err)
	}
	path := archive.Name()
	cleanup := func() {
		_ = archive.Close()
		_ = cleanupBackupFiles(path)
	}

	body, err := objectStore.Download(ctx, s3Key)
	if err != nil {
		cleanup()
		return "", fmt.Errorf("S3 download failed: %w", err)
	}
	hash := sha256.New()
	_, copyErr := io.Copy(io.MultiWriter(archive, hash), body)
	closeBodyErr := body.Close()
	closeArchiveErr := archive.Close()
	if copyErr != nil {
		cleanup()
		return "", fmt.Errorf("read S3 backup: %w", copyErr)
	}
	if closeBodyErr != nil {
		cleanup()
		return "", fmt.Errorf("close S3 backup: %w", closeBodyErr)
	}
	if closeArchiveErr != nil {
		cleanup()
		return "", fmt.Errorf("close restore archive: %w", closeArchiveErr)
	}
	if !strings.EqualFold(expectedSHA256, hex.EncodeToString(hash.Sum(nil))) {
		cleanup()
		return "", errors.New("backup archive checksum mismatch")
	}
	return path, nil
}

func verifyArchiveSHA256(archivePath, expectedSHA256 string) error {
	if expectedSHA256 == "" {
		return nil
	}
	f, err := os.Open(archivePath)
	if err != nil {
		return fmt.Errorf("open archive for checksum: %w", err)
	}
	defer func() { _ = f.Close() }()
	hash := sha256.New()
	if _, err := io.Copy(hash, f); err != nil {
		return fmt.Errorf("hash archive: %w", err)
	}
	if !strings.EqualFold(expectedSHA256, hex.EncodeToString(hash.Sum(nil))) {
		return errors.New("backup archive checksum mismatch")
	}
	return nil
}

func (s *BackupService) restoreArchive(ctx context.Context, archivePath, expectedSHA256 string) error {
	if err := verifyArchiveSHA256(archivePath, expectedSHA256); err != nil {
		return err
	}
	archive, err := os.Open(archivePath)
	if err != nil {
		return fmt.Errorf("open restore archive: %w", err)
	}
	defer func() { _ = archive.Close() }()

	gzReader, err := gzip.NewReader(archive)
	if err != nil {
		return fmt.Errorf("gzip reader: %w", err)
	}
	defer func() { _ = gzReader.Close() }()
	if err := s.dumper.Restore(ctx, gzReader); err != nil {
		return fmt.Errorf("pg restore: %w", err)
	}
	return nil
}

// ─── 备份记录管理 ───

func (s *BackupService) ListBackups(ctx context.Context) ([]BackupRecord, error) {
	records, err := s.loadRecords(ctx)
	if err != nil {
		return nil, err
	}
	// 倒序返回（最新在前）
	sort.Slice(records, func(i, j int) bool {
		return backupStartedAfter(records[i], records[j])
	})
	return records, nil
}

func (s *BackupService) GetBackupRecord(ctx context.Context, backupID string) (*BackupRecord, error) {
	records, err := s.loadRecords(ctx)
	if err != nil {
		return nil, err
	}
	for i := range records {
		if records[i].ID == backupID {
			return &records[i], nil
		}
	}
	return nil, ErrBackupNotFound
}

func (s *BackupService) DeleteBackup(ctx context.Context, backupID string) error {
	return s.deleteBackup(ctx, backupID, false)
}

// DeleteArchivedBackup requires the caller to explicitly confirm archive removal.
func (s *BackupService) DeleteArchivedBackup(ctx context.Context, backupID string) error {
	return s.deleteBackup(ctx, backupID, true)
}

func (s *BackupService) deleteBackup(ctx context.Context, backupID string, deleteArchived bool) error {
	ctx, release, err := s.lockBackupRecordUpdates(ctx)
	if err != nil {
		return err
	}
	defer release()

	records, err := s.loadRecordsLocked(ctx)
	if err != nil {
		return err
	}

	var found *BackupRecord
	var remaining []BackupRecord
	for i := range records {
		if records[i].ID == backupID {
			found = &records[i]
		} else {
			remaining = append(remaining, records[i])
		}
	}
	if found == nil {
		return ErrBackupNotFound
	}
	if found.Status == "running" {
		// 后台上传仍可能依赖 Parts 计划；删除对象会让随后完成的记录引用失效卷。
		return ErrBackupInProgress
	}
	if found.MonthlyArchive != nil && !deleteArchived {
		return ErrBackupArchiveProtected
	}
	if found.RestoreStatus == "running" {
		return ErrRestoreInProgress
	}

	// 从对象存储删除所有单文件或分卷对象。删除不完整时保留记录，便于重试。
	if err := s.deleteBackupObjects(ctx, found); err != nil {
		return err
	}

	return s.saveRecordsLocked(ctx, remaining)
}

// GetBackupDownloadURL 获取备份文件预签名下载 URL
func (s *BackupService) GetBackupDownloadURL(ctx context.Context, backupID string) (BackupDownloadResponse, error) {
	var download BackupDownloadResponse
	record, err := s.GetBackupRecord(ctx, backupID)
	if err != nil {
		return download, err
	}
	if record.Status != "completed" {
		return download, infraerrors.BadRequest("BACKUP_NOT_COMPLETED", "backup is not completed")
	}
	if record.Storage == "local" {
		if _, err := localBackupPath(record); err != nil {
			return download, err
		}
		download.Local = true
		return download, nil
	}

	objectStore, err := s.storeForBackup(ctx, record)
	if err != nil {
		return download, err
	}
	// Legacy archives have no storage identity. Verify content before issuing
	// links, without treating a matching copy as proof of the original bucket.
	if record.StoreID == "" {
		if err := verifyLegacyBackup(ctx, objectStore, record); err != nil {
			return download, err
		}
	}

	if len(record.Parts) > 0 {
		parts := append([]BackupPart(nil), record.Parts...)
		sort.Slice(parts, func(i, j int) bool { return parts[i].Index < parts[j].Index })
		for i, part := range parts {
			if part.Index != i+1 || part.S3Key == "" || part.SizeBytes <= 0 {
				return download, fmt.Errorf("invalid backup part metadata at index %d", i+1)
			}
			url, presignErr := objectStore.PresignURL(ctx, part.S3Key, 1*time.Hour)
			if presignErr != nil {
				return download, fmt.Errorf("presign backup part %d: %w", part.Index, presignErr)
			}
			download.Parts = append(download.Parts, BackupDownloadPart{
				Index:     part.Index,
				SizeBytes: part.SizeBytes,
				URL:       url,
			})
		}
		return download, nil
	}
	if record.S3Key == "" {
		return download, errors.New("backup object key is empty")
	}
	url, err := objectStore.PresignURL(ctx, record.S3Key, 1*time.Hour)
	if err != nil {
		return download, fmt.Errorf("presign url: %w", err)
	}
	download.URL = url
	return download, nil
}

// ─── 内部方法 ───

func (s *BackupService) loadS3Config(ctx context.Context) (*BackupS3Config, error) {
	raw, err := s.settingRepo.GetValue(ctx, settingKeyBackupS3Config)
	if err != nil {
		if errors.Is(err, ErrSettingNotFound) {
			return nil, nil //nolint:nilnil // no config is a valid state
		}
		return nil, fmt.Errorf("load s3 config: %w", err)
	}
	if raw == "" {
		return nil, nil //nolint:nilnil // no config is a valid state
	}
	var cfg BackupS3Config
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		return nil, ErrBackupS3ConfigCorrupt
	}
	// 解密 SecretAccessKey
	if cfg.SecretAccessKey != "" {
		decrypted, err := s.encryptor.Decrypt(cfg.SecretAccessKey)
		if err != nil {
			// 兼容未加密的旧数据：如果解密失败，保持原值
			logger.LegacyPrintf("service.backup", "[Backup] S3 SecretAccessKey 解密失败（可能是旧的未加密数据）: %v", err)
		} else {
			cfg.SecretAccessKey = decrypted
		}
	}
	return &cfg, nil
}

// Object keys already include the prefix. Access keys may rotate without
// changing the physical destination. Never persist credentials in a record.
func backupStoreID(cfg *BackupS3Config) string {
	if cfg == nil {
		return ""
	}
	endpoint := normalizeS3Endpoint(cfg.Endpoint)
	if u, err := url.Parse(endpoint); err == nil {
		u.Host = strings.ToLower(u.Host)
		endpoint = u.String()
	}
	region := cfg.Region
	if region == "" {
		region = "auto" // Match the default in repository.newS3Client.
	}
	identity, _ := json.Marshal([3]string{endpoint, region, cfg.Bucket})
	return fmt.Sprintf("%x", sha256.Sum256(identity))
}

// Unknown destinations may only be read with a matching archive checksum.
// Restore verifies this checksum before passing bytes to the database.
func (s *BackupService) storeForBackup(ctx context.Context, record *BackupRecord) (BackupObjectStore, error) {
	cfg, err := s.loadS3Config(ctx)
	if err != nil {
		return nil, err
	}
	if cfg == nil || !cfg.IsConfigured() {
		return nil, ErrBackupS3NotConfigured
	}
	if record.StoreID == "" {
		if record.SHA256 == "" {
			return nil, ErrBackupStoreUnknown
		}
	} else if record.StoreID != backupStoreID(cfg) {
		return nil, ErrBackupStoreMismatch
	}
	return s.getOrCreateStore(ctx, cfg)
}

func verifyLegacyBackup(ctx context.Context, store BackupObjectStore, record *BackupRecord) error {
	sum := sha256.New()
	for _, key := range backupObjectKeys(record) {
		body, err := store.Download(ctx, key)
		if err != nil {
			return fmt.Errorf("read legacy backup: %w", err)
		}
		_, copyErr := io.Copy(sum, body)
		if err := errors.Join(copyErr, body.Close()); err != nil {
			return err
		}
	}
	if !strings.EqualFold(record.SHA256, hex.EncodeToString(sum.Sum(nil))) {
		return ErrBackupStoreMismatch
	}
	return nil
}

func (s *BackupService) getOrCreateStore(ctx context.Context, cfg *BackupS3Config) (BackupObjectStore, error) {
	s.storeMu.Lock()
	defer s.storeMu.Unlock()

	if cfg == nil {
		return nil, ErrBackupS3NotConfigured
	}
	if s.store != nil && s.s3Cfg != nil && backupS3ConfigsEqual(s.s3Cfg, cfg) {
		return s.store, nil
	}

	store, err := s.storeFactory(ctx, cfg)
	if err != nil {
		return nil, err
	}
	s.store = store
	s.s3Cfg = cloneBackupS3Config(cfg)
	return store, nil
}

func cloneBackupS3Config(cfg *BackupS3Config) *BackupS3Config {
	if cfg == nil {
		return nil
	}
	clone := *cfg
	return &clone
}

func backupS3ConfigsEqual(left, right *BackupS3Config) bool {
	if left == nil || right == nil {
		return left == right
	}
	return left.Endpoint == right.Endpoint &&
		left.Region == right.Region &&
		left.Bucket == right.Bucket &&
		left.AccessKeyID == right.AccessKeyID &&
		left.SecretAccessKey == right.SecretAccessKey &&
		left.Prefix == right.Prefix &&
		left.ForcePathStyle == right.ForcePathStyle
}

func (s *BackupService) buildS3Key(cfg *BackupS3Config, fileName string) string {
	prefix := strings.TrimRight(cfg.Prefix, "/")
	if prefix == "" {
		prefix = "backups"
	}
	return fmt.Sprintf("%s/%s/%s", prefix, time.Now().Format("2006/01/02"), fileName)
}

// loadRecords 加载备份记录，区分"无数据"和"数据损坏"
func (s *BackupService) loadRecords(ctx context.Context) ([]BackupRecord, error) {
	s.recordsMu.Lock()
	defer s.recordsMu.Unlock()
	return s.loadRecordsLocked(ctx)
}

// loadRecordsLocked 在已持有 recordsMu 锁的情况下加载记录
func (s *BackupService) loadRecordsLocked(ctx context.Context) ([]BackupRecord, error) {
	raw, err := s.settingRepo.GetValue(ctx, settingKeyBackupRecords)
	if err != nil && !errors.Is(err, ErrSettingNotFound) {
		return nil, fmt.Errorf("load backup records: %w", err)
	}
	if raw == "" {
		return nil, nil //nolint:nilnil // no records is a valid state
	}
	var records []BackupRecord
	if err := json.Unmarshal([]byte(raw), &records); err != nil {
		return nil, ErrBackupRecordsCorrupt
	}
	return records, nil
}

// saveRecordsLocked 在已持有 recordsMu 锁的情况下保存记录
func (s *BackupService) saveRecordsLocked(ctx context.Context, records []BackupRecord) error {
	data, err := json.Marshal(records)
	if err != nil {
		return err
	}
	return s.settingRepo.Set(ctx, settingKeyBackupRecords, string(data))
}

// saveRecord 保存单条记录（带互斥锁保护）
func (s *BackupService) saveRecord(ctx context.Context, record *BackupRecord) error {
	return s.saveRecordWithArchive(ctx, record, nil)
}

// persistBackupState keeps terminal/progress states durable even when the
// request context has already been canceled. A short bounded retry absorbs
// transient setting-store or distributed-lock failures without blocking the
// backup worker indefinitely.
func (s *BackupService) persistBackupState(record *BackupRecord) error {
	if record == nil {
		return errors.New("backup record is nil")
	}
	const maxAttempts = 3
	var lastErr error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		lastErr = s.saveRecord(ctx, record)
		cancel()
		if lastErr == nil {
			return nil
		}
		if attempt == maxAttempts {
			break
		}
		delay := time.Duration(attempt) * 100 * time.Millisecond
		timer := time.NewTimer(delay)
		<-timer.C
	}
	logger.LegacyPrintf("service.backup", "[Backup] 持久化备份状态失败 id=%s attempts=%d: %v", record.ID, maxAttempts, lastErr)
	return lastErr
}

func (s *BackupService) saveRecordWithArchive(ctx context.Context, record *BackupRecord, schedule *BackupScheduleConfig) error {
	ctx, release, err := s.lockBackupRecordUpdates(ctx)
	if err != nil {
		return err
	}
	defer release()

	records, err := s.loadRecordsLocked(ctx)
	if err != nil {
		return err
	}
	snapshot := *record
	for _, existing := range records {
		if existing.ID == record.ID && existing.MonthlyArchive != nil {
			// Preserve durable protection when a progress/restore writer or retry
			// holds an older record snapshot.
			snapshot.MonthlyArchive = existing.MonthlyArchive
			snapshot.ExpiresAt = ""
			break
		}
	}
	checkpoint, err := s.assignMonthlyArchive(ctx, &snapshot, schedule)
	if err != nil {
		return err
	}

	// 更新已有记录或追加
	found := false
	for i := range records {
		if records[i].ID == record.ID {
			records[i] = snapshot
			found = true
			break
		}
	}
	if !found {
		records = append(records, snapshot)
	}

	// Never discard metadata for retained objects, including permanent archives.
	// The checkpoint and completed record must commit together so retries cannot
	// consume a date without an archive, or archive the same date repeatedly.
	if checkpoint != "" {
		data, err := json.Marshal(records)
		if err != nil {
			return err
		}
		if err := s.settingRepo.SetMultiple(ctx, map[string]string{
			settingKeyBackupRecords:           string(data),
			settingKeyBackupArchiveCheckpoint: checkpoint,
		}); err != nil {
			return err
		}
		*record = snapshot
		return nil
	}

	return s.saveRecordsLocked(ctx, records)
}

func (s *BackupService) cleanupOldBackups(ctx context.Context, schedule *BackupScheduleConfig) error {
	if schedule == nil {
		return nil
	}

	ctx, release, err := s.lockBackupRecordUpdates(ctx)
	if err != nil {
		return err
	}
	defer release()

	records, err := s.loadRecordsLocked(ctx)
	if err != nil {
		return err
	}
	now := time.Now()

	// 按时间倒序
	sort.Slice(records, func(i, j int) bool {
		return backupStartedAfter(records[i], records[j])
	})

	var toDelete []BackupRecord
	var toKeep []BackupRecord

	ordinaryCount, archiveCount := 0, 0
	metadataChanged := false
	for _, r := range records {
		shouldDelete := false
		if r.Status != "completed" {
			toKeep = append(toKeep, r)
			continue
		}
		if r.MonthlyArchive != nil {
			if r.MonthlyArchive.RetainCount > 0 {
				archiveCount++
				// A new finite limit applies to the finite archive pool only while the
				// rule is enabled; a disabled rule leaves every archive on its persisted
				// policy. Permanent archives remain protected even after the
				// configuration changes.
				if cfg := schedule.MonthlyArchive; cfg != nil && cfg.Enabled && cfg.RetainCount > 0 && cfg.RetainCount != r.MonthlyArchive.RetainCount {
					r.MonthlyArchive.RetainCount = cfg.RetainCount
					metadataChanged = true
				}
				shouldDelete = archiveCount > r.MonthlyArchive.RetainCount
			}
		} else {
			// Explicit expiration is authoritative for manual backups and for
			// records created before the retention policy was changed.
			if r.ExpiresAt != "" {
				expiresAt, err := time.Parse(time.RFC3339, r.ExpiresAt)
				if err == nil && !now.Before(expiresAt) {
					shouldDelete = true
				}
			}

			// 按保留天数清理
			if schedule.RetainDays > 0 && r.StartedAt != "" {
				startedAt, err := time.Parse(time.RFC3339, r.StartedAt)
				if err == nil && !now.Before(startedAt.AddDate(0, 0, schedule.RetainDays)) {
					shouldDelete = true
				}
			}
			// 已过期的记录不占用有效备份的保留名额。
			if !shouldDelete && schedule.RetainCount > 0 {
				ordinaryCount++
				shouldDelete = ordinaryCount > schedule.RetainCount
			}
		}

		if shouldDelete && r.RestoreStatus != "running" {
			toDelete = append(toDelete, r)
		} else {
			toKeep = append(toKeep, r)
		}
	}

	var cleanupErrs []error
	deletedCount := 0
	for _, r := range toDelete {
		if err := s.deleteBackupObjects(ctx, &r); err != nil {
			// 对象删除失败时保留记录，避免丢失后续重试所需的 key。
			toKeep = append(toKeep, r)
			cleanupErrs = append(cleanupErrs, fmt.Errorf("cleanup backup %s: %w", r.ID, err))
			continue
		}
		deletedCount++
	}

	if len(toDelete) > 0 || metadataChanged {
		if err := s.saveRecordsLocked(ctx, toKeep); err != nil {
			cleanupErrs = append(cleanupErrs, fmt.Errorf("save backup records after cleanup: %w", err))
		}
		if deletedCount > 0 {
			logger.LegacyPrintf("service.backup", "[Backup] 自动清理了 %d 个过期备份", deletedCount)
		}
		return errors.Join(cleanupErrs...)
	}
	return nil
}

// backupObjectKeys 返回一条备份记录关联的全部对象 key。
// 新记录使用 Parts，旧记录使用 S3Key；两者同时存在时也全部返回，便于清理异常残留对象。
func backupObjectKeys(record *BackupRecord) []string {
	if record == nil {
		return nil
	}
	keys := make([]string, 0, len(record.Parts)+1)
	seen := make(map[string]struct{}, len(record.Parts)+1)
	appendKey := func(key string) {
		if key == "" {
			return
		}
		if _, ok := seen[key]; ok {
			return
		}
		seen[key] = struct{}{}
		keys = append(keys, key)
	}
	appendKey(record.S3Key)
	parts := append([]BackupPart(nil), record.Parts...)
	sort.Slice(parts, func(i, j int) bool { return parts[i].Index < parts[j].Index })
	for _, part := range parts {
		appendKey(part.S3Key)
	}
	return keys
}

// deleteBackupObjects 尝试删除记录关联的所有对象，并聚合删除错误。
func (s *BackupService) deleteBackupObjects(ctx context.Context, record *BackupRecord) error {
	if record == nil {
		return ErrBackupNotFound
	}
	if record.Storage == "local" {
		path, err := localBackupPath(record)
		if err != nil {
			// Failed or legacy local records may not have persisted LocalKey yet.
			// The generated file name is still derived from the validated ID.
			path, err = localBackupPathForID(record.ID)
			if err != nil {
				return err
			}
		}
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("remove local backup: %w", err)
		}
		return nil
	}
	if len(backupObjectKeys(record)) == 0 {
		return nil
	}
	if record.StoreID == "" {
		return ErrBackupStoreUnknown
	}
	objectStore, err := s.storeForBackup(ctx, record)
	if err != nil {
		return err
	}
	return deleteBackupObjectKeys(ctx, objectStore, record)
}

// An unregistered archive may be newer than the restored database. Only
// collect old temporary files belonging to a confirmed interrupted writer.
func cleanupLocalBackupArtifacts(records []BackupRecord) error {
	interrupted := make(map[string]bool)
	for _, r := range records {
		if r.Storage == "local" && r.Status == "failed" && r.MonthlyArchive == nil && r.ErrorMsg == "interrupted by server restart" {
			if _, err := localBackupPathForID(r.ID); err == nil {
				interrupted[r.ID] = true
			}
		}
	}
	if len(interrupted) == 0 {
		return nil
	}
	dir := localBackupDirectory()
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var errs []error
	cutoff := time.Now().Add(-backupScheduledLeaderLockTTL)
	for _, entry := range entries {
		name := entry.Name()
		rest, ok := strings.CutPrefix(name, ".backup-")
		id, _, hasID := strings.Cut(rest, "-")
		if !ok || !hasID || !interrupted[id] || !strings.HasSuffix(name, ".tmp") {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if !info.Mode().IsRegular() || !info.ModTime().Before(cutoff) {
			continue
		}
		if err := os.Remove(filepath.Join(dir, name)); err != nil && !errors.Is(err, os.ErrNotExist) {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func deleteBackupObjectKeys(ctx context.Context, objectStore BackupObjectStore, record *BackupRecord) error {
	keys := backupObjectKeys(record)
	if len(keys) == 0 {
		return nil
	}
	var errs []error
	for _, key := range keys {
		if deleteErr := objectStore.Delete(ctx, key); deleteErr != nil {
			errs = append(errs, fmt.Errorf("delete backup object %q: %w", key, deleteErr))
		}
	}
	return errors.Join(errs...)
}

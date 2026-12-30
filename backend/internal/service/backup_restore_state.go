package service

import (
	"context"
	"os"
	"slices"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

func (s *BackupService) beginBackupRestore(ctx context.Context, expected *BackupRecord) (*BackupRecord, error) {
	ctx, release, err := s.lockBackupRecordUpdates(ctx)
	if err != nil {
		return nil, err
	}
	defer release()
	records, err := s.loadRecordsLocked(ctx)
	if err != nil {
		return nil, err
	}
	for i := range records {
		if records[i].ID != expected.ID {
			continue
		}
		if records[i].Status != "completed" {
			return nil, infraerrors.BadRequest("BACKUP_NOT_COMPLETED", "can only restore from a completed backup")
		}
		if records[i].RestoreStatus == "running" {
			return nil, ErrRestoreInProgress
		}
		// The object client was selected before taking the writer lock. Do not
		// use it with a replacement record, even if the short backup ID matches.
		current := &records[i]
		if current.Storage != expected.Storage || current.StoreID != expected.StoreID ||
			current.S3Key != expected.S3Key || current.LocalKey != expected.LocalKey ||
			current.SHA256 != expected.SHA256 || !slices.Equal(current.Parts, expected.Parts) {
			return nil, infraerrors.Conflict("BACKUP_RECORD_CHANGED", "backup changed; refresh before restoring")
		}
		records[i].RestoreStatus = "running"
		records[i].RestoreStartedAt = time.Now().Format(time.RFC3339)
		records[i].RestoreError = ""
		if err := s.saveRecordsLocked(ctx, records); err != nil {
			return nil, err
		}
		return &records[i], nil
	}
	return nil, ErrBackupNotFound
}

// Failed/panicked restores must not resurrect a removed record. A successful
// full database restore may itself roll back settings and remove its own record,
// so that completion keeps the existing explicit re-registration behavior.
func (s *BackupService) saveRestoreRecord(ctx context.Context, record *BackupRecord) error {
	return s.saveRestoreWithInventory(ctx, record, nil)
}

func (s *BackupService) saveRestoreWithInventory(ctx context.Context, record *BackupRecord, before []BackupRecord) error {
	ctx, release, err := s.lockBackupRecordUpdates(ctx)
	if err != nil {
		return err
	}
	defer release()
	records, err := s.loadRecordsLocked(ctx)
	if err != nil {
		return err
	}
	if record.RestoreStatus == "completed" {
		records = mergeLocalBackupInventory(records, before, record.ID)
	}
	for i := range records {
		if records[i].ID != record.ID {
			continue
		}
		if records[i].RestoreStartedAt != record.RestoreStartedAt &&
			(record.RestoreStatus != "completed" || (records[i].RestoreStatus == "running" && records[i].RestoreStartedAt != "")) {
			return infraerrors.Conflict("BACKUP_RESTORE_STATE_CHANGED", "a newer restore operation owns this backup")
		}
		if record.RestoreStatus == "completed" {
			// Restoring the full database may roll the backup record itself back
			// to its pre-upload state. Re-register the completed snapshot while
			// retaining any archive protection already persisted in the database.
			snapshot := *record
			if records[i].MonthlyArchive != nil {
				snapshot.MonthlyArchive = records[i].MonthlyArchive
				snapshot.ExpiresAt = ""
			}
			records[i] = snapshot
			return s.saveRecordsLocked(ctx, records)
		}
		// Only the restore operation's fields change, preserving current archive
		// metadata and any unrelated progress recorded by another writer.
		records[i].RestoreStatus = record.RestoreStatus
		records[i].RestoreError = record.RestoreError
		records[i].RestoredAt = record.RestoredAt
		return s.saveRecordsLocked(ctx, records)
	}
	if record.RestoreStatus == "completed" {
		return s.saveRecordsLocked(ctx, append(records, *record))
	}
	return ErrBackupNotFound
}

// Re-register only known, completed files still present after the database
// rollback. Never infer ownership or completion from a directory listing.
func mergeLocalBackupInventory(records, before []BackupRecord, restoredID string) []BackupRecord {
	seen := map[string]bool{restoredID: true}
	for _, r := range records {
		seen[r.ID] = true
	}
	for _, r := range before {
		if seen[r.ID] || r.Storage != "local" || r.Status != "completed" || r.RestoreStatus == "running" {
			continue
		}
		path, err := localBackupPath(&r)
		if err != nil {
			continue
		}
		info, err := os.Lstat(path)
		if err != nil || !info.Mode().IsRegular() || info.Size() != r.SizeBytes || info.Size() == 0 {
			continue
		}
		records = append(records, r)
		seen[r.ID] = true
	}
	return records
}

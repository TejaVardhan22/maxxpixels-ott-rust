package worker

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/maxxpixels/go-monolith/internal/backup"
	"github.com/maxxpixels/go-monolith/pkg/config"
	"gorm.io/gorm"
)

type BackupWorker struct {
	db   *gorm.DB
	cfg  *config.AppConfig
	stop chan struct{}
}

var backupInProgress atomic.Bool

func NewBackupWorker(db *gorm.DB, cfg *config.AppConfig) *BackupWorker {
	return &BackupWorker{db: db, cfg: cfg, stop: make(chan struct{})}
}

func (w *BackupWorker) Start() {
	go w.loop()
	log.Println("[backup-worker] started (daily 1:00 AM)")
}

func (w *BackupWorker) Stop() { close(w.stop) }

func (w *BackupWorker) loop() {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("[backup-worker] recovered from panic: %v", r)
		}
	}()
	for {
		next := next1AM(time.Now())
		timer := time.NewTimer(time.Until(next))
		select {
		case <-timer.C:
			if _, err := RunDBBackup(w.db, w.cfg, "scheduled"); err != nil {
				log.Printf("[backup-worker] scheduled backup failed: %v", err)
			} else {
				log.Printf("[backup-worker] scheduled backup completed")
			}
			if err := pruneOperationalLogs(w.db); err != nil {
				log.Printf("[log-retention] %v", err)
			}
		case <-w.stop:
			timer.Stop()
			return
		}
	}
}

func next1AM(now time.Time) time.Time {
	loc := now.Location()
	next := time.Date(now.Year(), now.Month(), now.Day(), 1, 0, 0, 0, loc)
	if !next.After(now) {
		next = next.Add(24 * time.Hour)
	}
	return next
}

func EnsureBackupTable(db *gorm.DB) {
	db.Exec(`CREATE TABLE IF NOT EXISTS db_backups (
		id BIGSERIAL PRIMARY KEY,
		filename TEXT NOT NULL,
		storage TEXT NOT NULL DEFAULT 'local',
		path TEXT,
		url TEXT,
		size_bytes BIGINT DEFAULT 0,
		status TEXT DEFAULT 'completed',
		created_at TIMESTAMPTZ DEFAULT NOW()
	)`)
}

func RunDBBackup(db *gorm.DB, cfg *config.AppConfig, source string) (map[string]interface{}, error) {
	if db == nil || cfg == nil {
		return nil, fmt.Errorf("database backup is not configured")
	}
	if !backupInProgress.CompareAndSwap(false, true) {
		return nil, fmt.Errorf("a database backup is already running")
	}
	defer backupInProgress.Store(false)
	EnsureBackupTable(db)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()

	bunny, err := backup.BunnyFromEnvironment(cfg.BunnyStorageZoneName)
	if err != nil {
		return nil, err
	}
	archive, err := backup.CreateFromEnvironment(ctx)
	if err != nil {
		return nil, err
	}
	filename := archive.Manifest.Filename
	storage, status := "local", "completed"
	if bunny != nil {
		if err := bunny.Upload(ctx, archive); err != nil {
			status = "local_only"
			log.Printf("[backup-worker] encrypted archive retained locally; Bunny upload failed: %v", err)
		} else {
			storage = "bunny-private"
		}
	}
	rec := map[string]interface{}{
		"filename": filename, "storage": storage, "path": archive.Path,
		"url":        "/api/v1/admin/backup/download/" + url.PathEscape(filename),
		"size_bytes": archive.Manifest.Size, "status": status, "created_at": archive.Manifest.SnapshotAt,
	}
	if err := db.Table("db_backups").Create(&rec).Error; err != nil {
		return nil, fmt.Errorf("record database backup: %w", err)
	}
	rec["sizeBytes"] = archive.Manifest.Size
	rec["manifestUrl"] = "/api/v1/admin/backup/download/" + url.PathEscape(filename+".json")
	rec["createdAt"] = rec["created_at"]
	rec["source"] = source
	return rec, nil
}

func pruneOperationalLogs(db *gorm.DB) error {
	if db == nil {
		return nil
	}
	for _, target := range []struct{ table, env string }{
		{"app_error_logs", "APP_ERROR_LOG_RETENTION_DAYS"},
		{"admin_activity_logs", "ADMIN_AUDIT_LOG_RETENTION_DAYS"},
	} {
		raw := strings.TrimSpace(os.Getenv(target.env))
		if raw == "" || raw == "0" {
			continue
		}
		days, err := strconv.Atoi(raw)
		if err != nil || days < 1 || days > 3650 {
			return fmt.Errorf("%s must be between 1 and 3650 days, or 0 to disable", target.env)
		}
		cutoff := time.Now().UTC().AddDate(0, 0, -days)
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		query := fmt.Sprintf(`DELETE FROM %[1]s WHERE id IN (
			SELECT id FROM %[1]s WHERE created_at < ? ORDER BY id LIMIT 10000 FOR UPDATE SKIP LOCKED
		)`, target.table)
		for {
			result := db.WithContext(ctx).Exec(query, cutoff)
			if result.Error != nil {
				cancel()
				return fmt.Errorf("prune %s: %w", target.table, result.Error)
			}
			if result.RowsAffected < 10000 {
				break
			}
		}
		cancel()
	}
	return nil
}

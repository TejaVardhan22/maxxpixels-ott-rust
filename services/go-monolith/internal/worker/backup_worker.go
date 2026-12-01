package worker

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/maxxpixels/go-monolith/pkg/config"
	"gorm.io/gorm"
)

type BackupWorker struct {
	db   *gorm.DB
	cfg  *config.AppConfig
	stop chan struct{}
}

func NewBackupWorker(db *gorm.DB, cfg *config.AppConfig) *BackupWorker {
	return &BackupWorker{db: db, cfg: cfg, stop: make(chan struct{})}
}

func (w *BackupWorker) Start() {
	go w.loop()
	log.Println("[backup-worker] started (daily 1:00 AM)")
}

func (w *BackupWorker) Stop() { close(w.stop) }

func (w *BackupWorker) loop() {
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
	EnsureBackupTable(db)
	dbURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if dbURL == "" {
		dbURL = fmt.Sprintf("postgresql://postgres:%s@%s:%s/%s?sslmode=disable",
			os.Getenv("DB_PASSWORD"), firstNonEmpty(os.Getenv("DB_HOST"), "postgres"), firstNonEmpty(os.Getenv("DB_PORT"), "5432"), firstNonEmpty(os.Getenv("DB_NAME"), "maxxpixels_ott"))
	}
	ts := time.Now().UTC().Format("20060102-150405")
	filename := fmt.Sprintf("maxxpixels-db-%s.sql.gz", ts)
	localDir := "/app/data/backups"
	_ = os.MkdirAll(localDir, 0755)
	localPath := filepath.Join(localDir, filename)

	cmd := exec.Command("sh", "-c", fmt.Sprintf("pg_dump %q | gzip > %q", dbURL, localPath))
	out, err := cmd.CombinedOutput()
	if err != nil {
		_ = os.Remove(localPath)
		return nil, fmt.Errorf("pg_dump failed: %v: %s", err, string(out))
	}
	info, err := os.Stat(localPath)
	if err != nil { return nil, err }
	size := info.Size()

	storageName := "local"
	storedPath := localPath
	publicURL := ""

	if cfg.BunnyStorageZoneName != "" && cfg.BunnyStorageZonePass != "" {
		data, readErr := os.ReadFile(localPath)
		if readErr == nil {
			bunnyPath := "backups/db/" + filename
			upURL := fmt.Sprintf("https://storage.bunnycdn.com/%s/%s", cfg.BunnyStorageZoneName, bunnyPath)
			req, reqErr := http.NewRequest(http.MethodPut, upURL, bytes.NewReader(data))
			if reqErr == nil {
				req.Header.Set("AccessKey", cfg.BunnyStorageZonePass)
				req.Header.Set("Content-Type", "application/gzip")
				resp, doErr := http.DefaultClient.Do(req)
				if doErr == nil {
					b, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
					resp.Body.Close()
					if resp.StatusCode >= 200 && resp.StatusCode < 300 {
						storageName = "bunny"
						storedPath = bunnyPath
						publicURL = fmt.Sprintf("/api/v1/admin/backup/download/%s", url.PathEscape(filename))
						_ = b
					} else {
						log.Printf("[backup] bunny upload failed status=%d body=%s", resp.StatusCode, string(b))
					}
				}
			}
		}
	}

	rec := map[string]interface{}{
		"filename": filename, "storage": storageName, "path": storedPath, "url": publicURL,
		"size_bytes": size, "status": "completed", "created_at": time.Now().UTC(),
	}
	db.Table("db_backups").Create(&rec)
	rec["sizeBytes"] = size
	rec["createdAt"] = rec["created_at"]
	rec["source"] = source
	return rec, nil
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals { if strings.TrimSpace(v) != "" { return v } }
	return ""
}

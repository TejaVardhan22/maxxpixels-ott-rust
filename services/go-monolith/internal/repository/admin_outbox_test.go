package repository

import (
	"context"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestRetryFailedOutboxEventsUpdatesOnlyStatus(t *testing.T) {
	db, err := gorm.Open(postgres.Open("host=localhost sslmode=disable"), &gorm.Config{
		DryRun:                 true,
		DisableAutomaticPing:   true,
		SkipDefaultTransaction: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	var query string
	var args []interface{}
	err = db.Callback().Update().After("gorm:update").Register("test:capture_outbox_update", func(tx *gorm.DB) {
		query = tx.Statement.SQL.String()
		args = tx.Statement.Vars
		tx.RowsAffected = 2
	})
	if err != nil {
		t.Fatal(err)
	}

	repo := NewAdminOpsGormRepository(db, NewSchemaHelper(db), nil)
	retried, err := repo.RetryFailedOutboxEvents(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	const wantQuery = `UPDATE "outbox_events" SET "status"=$1 WHERE UPPER(COALESCE(status,'')) = 'FAILED'`
	if query != wantQuery || len(args) != 1 || args[0] != "PENDING" {
		t.Fatalf("unexpected retry update: %s, args %v", query, args)
	}
	if retried != 2 {
		t.Fatalf("retried = %d, want 2", retried)
	}
}

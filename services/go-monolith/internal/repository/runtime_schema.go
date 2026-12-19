package repository

import (
	"log/slog"
	"os"
	"strings"

	"gorm.io/gorm"
)

// Production uses a restricted runtime login. Schema migrations must be run
// separately by the table owner; IF NOT EXISTS still requires ownership.
func runtimeDDLAllowed() bool {
	env := strings.TrimSpace(os.Getenv("GO_ENV"))
	if env == "" {
		env = strings.TrimSpace(os.Getenv("RUST_ENV"))
	}
	return env == "" || strings.EqualFold(env, "development")
}

func checkRuntimeIndex(db *gorm.DB, name string) {
	var valid bool
	err := db.Raw(`SELECT EXISTS (SELECT 1 FROM pg_catalog.pg_index
		WHERE indexrelid = to_regclass(?) AND indisvalid)`, "public."+name).Scan(&valid).Error
	if err != nil || !valid {
		slog.Warn("database index missing or unavailable; apply owner migration", "index", name)
	}
}

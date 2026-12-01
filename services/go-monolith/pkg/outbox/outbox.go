package outbox

import "time"

// ServiceLog represents a centralized log entry stored in service_logs table.
type ServiceLog struct {
	Service    string
	Level      string
	RequestID  *string
	Method     *string
	Path       *string
	Status     *int
	DurationMs *float64
	Message    string
	CreatedAt  time.Time
}

// RecordLog writes a service log entry to the database.
func RecordLog(db interface{}, log ServiceLog) error {
	// Minimal stub: in production this inserts into service_logs table.
	_ = db
	_ = log
	return nil
}

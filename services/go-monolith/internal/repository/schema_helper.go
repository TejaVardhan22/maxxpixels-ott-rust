package repository

import (
	"context"
	"fmt"
	"regexp"
	"sync"
	"time"

	"gorm.io/gorm"
)

// SubSchemaInfo describes which date and Razorpay subscription ID columns exist in public.subscriptions.
type SubSchemaInfo struct {
	HasStartDate         bool
	HasEndDate           bool
	HasCurrentStartAt    bool
	HasCurrentEndAt      bool
	HasRzpSubID          bool
	HasRzpSubscriptionID bool
}

// SchemaHelper caches table column metadata and builds schema-safe SQL expressions.
type SchemaHelper struct {
	db            *gorm.DB
	tableColsMu   sync.RWMutex
	tableCols     map[string]map[string]bool
	subSchemaOnce sync.Once
	subSchemaData SubSchemaInfo
}

// NewSchemaHelper creates a SchemaHelper for the given GORM DB.
func NewSchemaHelper(db *gorm.DB) *SchemaHelper {
	return &SchemaHelper{
		db:        db,
		tableCols: make(map[string]map[string]bool),
	}
}

// TableColumns returns a cached set of column names for a public schema table.
func (h *SchemaHelper) TableColumns(table string) map[string]bool {
	if h == nil || h.db == nil || table == "" {
		return nil
	}
	h.tableColsMu.RLock()
	cached, ok := h.tableCols[table]
	h.tableColsMu.RUnlock()
	if ok {
		return cached
	}
	var cols []string
	_ = h.db.Raw(`
		SELECT column_name FROM information_schema.columns
		WHERE table_schema = 'public' AND table_name = ?
	`, table).Scan(&cols).Error
	if len(cols) == 0 {
		return nil
	}
	m := make(map[string]bool, len(cols))
	for _, col := range cols {
		m[col] = true
	}
	h.tableColsMu.Lock()
	h.tableCols[table] = m
	h.tableColsMu.Unlock()
	return m
}

// InvalidateTable evicts cached column metadata for a table (e.g., after runtime ALTER TABLE).
func (h *SchemaHelper) InvalidateTable(table string) {
	if h == nil || table == "" {
		return
	}
	h.tableColsMu.Lock()
	delete(h.tableCols, table)
	h.tableColsMu.Unlock()
}

var safeColumnName = regexp.MustCompile(`^[a-z_][a-z0-9_]*$`)

// FilterColumns strips keys that do not exist in the target table.
func (h *SchemaHelper) FilterColumns(table string, data map[string]interface{}) map[string]interface{} {
	if data == nil {
		return nil
	}
	cols := h.TableColumns(table)
	if len(cols) == 0 {
		return nil
	}
	filtered := make(map[string]interface{}, len(data))
	for k, v := range data {
		if cols[k] && safeColumnName.MatchString(k) {
			filtered[k] = v
		}
	}
	return filtered
}

// SubSchema inspects public.subscriptions once and caches its schema layout.
func (h *SchemaHelper) SubSchema() SubSchemaInfo {
	if h == nil {
		return SubSchemaInfo{HasStartDate: true, HasEndDate: true, HasRzpSubscriptionID: true}
	}
	h.subSchemaOnce.Do(func() {
		if h.db == nil {
			h.subSchemaData = SubSchemaInfo{HasStartDate: true, HasEndDate: true, HasRzpSubscriptionID: true}
			return
		}
		var cols []string
		_ = h.db.Raw(`
			SELECT column_name FROM information_schema.columns
			WHERE table_schema = 'public' AND table_name = 'subscriptions'
		`).Scan(&cols).Error
		for _, col := range cols {
			switch col {
			case "start_date":
				h.subSchemaData.HasStartDate = true
			case "end_date":
				h.subSchemaData.HasEndDate = true
			case "current_start_at":
				h.subSchemaData.HasCurrentStartAt = true
			case "current_end_at":
				h.subSchemaData.HasCurrentEndAt = true
			case "razorpay_sub_id":
				h.subSchemaData.HasRzpSubID = true
			case "razorpay_subscription_id":
				h.subSchemaData.HasRzpSubscriptionID = true
			}
		}
		if !h.subSchemaData.HasEndDate && !h.subSchemaData.HasCurrentEndAt {
			h.subSchemaData.HasStartDate = true
			h.subSchemaData.HasEndDate = true
		}
	})
	return h.subSchemaData
}

// SubEndExpr returns the SQL expression for subscription expiry timestamp.
func (h *SchemaHelper) SubEndExpr(alias string) string {
	s := h.SubSchema()
	p := ""
	if alias != "" {
		p = alias + "."
	}
	switch {
	case s.HasEndDate && s.HasCurrentEndAt:
		return fmt.Sprintf("COALESCE(%send_date, %scurrent_end_at)", p, p)
	case s.HasEndDate:
		return p + "end_date"
	case s.HasCurrentEndAt:
		return p + "current_end_at"
	default:
		return "NULL"
	}
}

// SubActiveWhere returns the SQL predicate for active subscriptions.
func (h *SchemaHelper) SubActiveWhere(alias string) string {
	p := ""
	if alias != "" {
		p = alias + "."
	}
	endExpr := h.SubEndExpr(alias)
	if endExpr == "NULL" {
		return fmt.Sprintf("UPPER(COALESCE(%sstatus,'')) IN ('ACTIVE','TRIALING','AUTHENTICATED')", p)
	}
	return fmt.Sprintf("UPPER(COALESCE(%sstatus,'')) IN ('ACTIVE','TRIALING','AUTHENTICATED') AND (%s IS NULL OR %s > NOW())", p, endExpr, endExpr)
}

// SubEffectiveStatus reflects elapsed access periods even before a status is reconciled.
func (h *SchemaHelper) SubEffectiveStatus(alias string) string {
	status := "UPPER(COALESCE(" + alias + ".status,''))"
	end := h.SubEndExpr(alias)
	return "CASE WHEN " + status + " IN ('ACTIVE','TRIALING','AUTHENTICATED') AND " +
		end + " <= NOW() THEN 'EXPIRED' ELSE " + status + " END"
}

// SubWriteDates populates whichever start/end date columns exist in subscriptions.
func (h *SchemaHelper) SubWriteDates(m map[string]interface{}, start, end time.Time) {
	s := h.SubSchema()
	if s.HasStartDate {
		m["start_date"] = start
	}
	if s.HasEndDate {
		m["end_date"] = end
	}
	if s.HasCurrentStartAt {
		m["current_start_at"] = start
	}
	if s.HasCurrentEndAt {
		m["current_end_at"] = end
	}
}

// SubWriteRzpID populates whichever Razorpay subscription ID column(s) exist.
func (h *SchemaHelper) SubWriteRzpID(m map[string]interface{}, rzpSubID string) {
	if rzpSubID == "" {
		return
	}
	s := h.SubSchema()
	if s.HasRzpSubscriptionID {
		m["razorpay_subscription_id"] = rzpSubID
	}
	if s.HasRzpSubID {
		m["razorpay_sub_id"] = rzpSubID
	}
}

// SubFindByRzpID returns the local subscription ID matching the given Razorpay subscription ID.
func (h *SchemaHelper) SubFindByRzpID(ctx context.Context, rzpSubID string) int64 {
	if rzpSubID == "" || h == nil || h.db == nil {
		return 0
	}
	s := h.SubSchema()
	var existing struct{ ID int64 }
	q := h.db.WithContext(ctx).Table("subscriptions").Select("id")
	switch {
	case s.HasRzpSubscriptionID && s.HasRzpSubID:
		q = q.Where("razorpay_subscription_id = ? OR razorpay_sub_id = ?", rzpSubID, rzpSubID)
	case s.HasRzpSubscriptionID:
		q = q.Where("razorpay_subscription_id = ?", rzpSubID)
	case s.HasRzpSubID:
		q = q.Where("razorpay_sub_id = ?", rzpSubID)
	default:
		return 0
	}
	q.Order("id DESC").Limit(1).Scan(&existing)
	return existing.ID
}

// WatchHistoryTimeExpr returns the schema-safe SQL timestamp expression for watch_history rows.
func (h *SchemaHelper) WatchHistoryTimeExpr(alias string) string {
	cols := h.TableColumns("watch_history")
	p := ""
	if alias != "" {
		p = alias + "."
	}
	hasLW := cols["last_watched_at"]
	hasUp := cols["updated_at"]
	switch {
	case hasLW && hasUp:
		return fmt.Sprintf("COALESCE(%slast_watched_at, %supdated_at)", p, p)
	case hasLW:
		return p + "last_watched_at"
	case hasUp:
		return p + "updated_at"
	default:
		return "NOW()"
	}
}

func hasActiveSubscriptionQuery(ctx context.Context, db *gorm.DB, schema *SchemaHelper, userID int64) (bool, map[string]interface{}) {
	row, err := lookupActiveSubscription(ctx, db, schema, userID)
	return err == nil && row != nil, row
}

func lookupActiveSubscription(ctx context.Context, db *gorm.DB, schema *SchemaHelper, userID int64) (map[string]interface{}, error) {
	if userID <= 0 || db == nil {
		return nil, nil
	}
	where := schema.SubActiveWhere("s")
	endExpr := schema.SubEndExpr("s")
	var row map[string]interface{}
	err := db.WithContext(ctx).Raw(`
		SELECT s.id, s.user_id, s.plan_id, UPPER(COALESCE(s.status,'')) AS status,
		       `+endExpr+` AS end_date,
		       COALESCE(s.auto_renew, false) AS auto_renew,
		       COALESCE(p.name, 'VIP Membership') AS plan_name,
		       COALESCE(p.price, 0) AS plan_price,
		       COALESCE(p.currency, 'INR') AS currency,
		       COALESCE(p.billing_period, '') AS billing_period
		FROM subscriptions s
		LEFT JOIN plans p ON p.id = s.plan_id
		WHERE s.user_id = ? AND `+where+`
		ORDER BY s.id DESC
		LIMIT 1
	`, userID).Scan(&row).Error
	if err != nil {
		return nil, err
	}
	if ToInt64(row["id"]) == 0 {
		return nil, nil
	}
	return NormalizeRow(row), nil
}

func recordNotificationHistoryRow(ctx context.Context, db *gorm.DB, channel, target, title, body, status, response string) {
	if db == nil {
		return
	}
	_ = db.WithContext(ctx).Exec(
		"INSERT INTO notification_history(channel,target,title,body,status,response,created_at) VALUES (?,?,?,?,?,?,NOW())",
		channel, target, title, body, status, response,
	).Error
}

package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"strconv"
	"strings"
	"time"

	"firebase.google.com/go/v4/messaging"
	"golang.org/x/sync/errgroup"
	"gorm.io/gorm"
)

type PushCampaignInput struct {
	Title       string     `json:"title"`
	Body        string     `json:"body"`
	ImageURL    string     `json:"imageUrl"`
	ContentID   int64      `json:"contentId"`
	Category    string     `json:"category"`
	Audience    string     `json:"audience"`
	UserID      int64      `json:"userId"`
	Language    string     `json:"language"`
	ScheduledAt *time.Time `json:"scheduledAt"`
}

type PushPreferences struct {
	Releases   bool `json:"releases"`
	Promotions bool `json:"promotions"`
}

func (s *AdminOpsDomainService) CreatePushCampaign(ctx context.Context, input PushCampaignInput) (int64, error) {
	input.Title, input.Body = strings.TrimSpace(input.Title), strings.TrimSpace(input.Body)
	input.Language = strings.ToLower(strings.TrimSpace(input.Language))
	if input.Title == "" || input.Body == "" || len([]rune(input.Title)) > 120 || len([]rune(input.Body)) > 1000 {
		return 0, BadRequestErr("Enter a title up to 120 characters and a message up to 1,000 characters.")
	}
	if input.ImageURL != "" {
		image, err := url.Parse(input.ImageURL)
		if err != nil || image.Scheme != "https" || image.Hostname() == "" || image.User != nil {
			return 0, BadRequestErr("Enter an HTTPS image URL.")
		}
	}
	switch input.Audience {
	case "all":
	case "user":
		if input.UserID <= 0 {
			return 0, BadRequestErr("Enter a numeric user ID.")
		}
		var userCount int64
		if err := s.db.WithContext(ctx).Table("users").Where("id = ?", input.UserID).Count(&userCount).Error; err != nil {
			return 0, err
		}
		if userCount == 0 {
			return 0, NotFoundErr("User not found.")
		}
	case "language":
		if input.Language == "" || input.ContentID <= 0 {
			return 0, BadRequestErr("Enter a language and a linked title.")
		}
	case "watchlist":
		if input.ContentID <= 0 {
			return 0, BadRequestErr("Choose a title for the watchlist audience.")
		}
	default:
		return 0, BadRequestErr("Choose an audience.")
	}
	switch input.Category {
	case "release", "promotion":
	case "account":
		if input.Audience != "user" {
			return 0, BadRequestErr("Account alerts require a specific user.")
		}
	default:
		return 0, BadRequestErr("Choose a notification category.")
	}
	if input.ContentID < 0 {
		return 0, BadRequestErr("Enter a valid title ID.")
	}
	if input.ContentID > 0 {
		var count int64
		if err := s.db.WithContext(ctx).Table("contents").Where("id = ?", input.ContentID).Count(&count).Error; err != nil {
			return 0, err
		}
		if count == 0 {
			return 0, NotFoundErr("Title not found.")
		}
	}
	when := time.Now().UTC()
	if input.ScheduledAt != nil && input.ScheduledAt.After(when) {
		when = input.ScheduledAt.UTC()
	}
	var id int64
	err := s.db.WithContext(ctx).Raw(`INSERT INTO push_campaigns(title,body,image_url,content_id,category,audience,target_user_id,language,scheduled_at)
		VALUES (?,?,?,NULLIF(?,0),?,?,NULLIF(?,0),?,?) RETURNING id`, input.Title, input.Body, input.ImageURL,
		input.ContentID, input.Category, input.Audience, input.UserID, input.Language, when).Scan(&id).Error
	return id, err
}

func (s *AdminOpsDomainService) ListPushCampaigns(ctx context.Context) ([]map[string]interface{}, error) {
	rows := make([]map[string]interface{}, 0)
	err := s.db.WithContext(ctx).Raw(`SELECT c.id,c.title,c.category,c.audience,c.scheduled_at,
		CASE WHEN c.expanded_at IS NULL THEN 'queued' WHEN r.pending > 0 THEN 'sending' ELSE 'processed' END AS state,
		r.recipients,r.accepted,r.failed,r.received,r.opened
		FROM (SELECT * FROM push_campaigns ORDER BY id DESC LIMIT 100) c
		CROSS JOIN LATERAL (SELECT COUNT(*) recipients, COUNT(*) FILTER (WHERE state IN ('queued','sending')) pending,
			COALESCE(SUM(accepted),0) accepted, COALESCE(SUM(failed),0) failed,COUNT(received_at) received,COUNT(opened_at) opened
			FROM push_campaign_recipients WHERE campaign_id=c.id) r ORDER BY c.id DESC`).Scan(&rows).Error
	return rows, err
}

func (s *AdminOpsDomainService) ViewerPushPreferences(ctx context.Context, uid int64, update *PushPreferences) (PushPreferences, error) {
	p := PushPreferences{Releases: true, Promotions: true}
	if uid <= 0 {
		return p, UnauthorizedErr("Sign in to manage notifications.")
	}
	if update != nil {
		err := s.db.WithContext(ctx).Exec(`INSERT INTO push_preferences (user_id,releases,promotions) VALUES (?,?,?)
			ON CONFLICT (user_id) DO UPDATE SET releases=EXCLUDED.releases,promotions=EXCLUDED.promotions`, uid, update.Releases, update.Promotions).Error
		return *update, err
	}
	err := s.db.WithContext(ctx).Table("push_preferences").Where("user_id=?", uid).Take(&p).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		err = nil
	}
	return p, err
}

func (s *AdminOpsDomainService) ViewerReleaseReminders(ctx context.Context, uid int64) ([]int64, error) {
	if uid <= 0 {
		return nil, UnauthorizedErr("Sign in to manage reminders.")
	}
	rows := make([]int64, 0)
	err := s.db.WithContext(ctx).Table("push_release_reminders").Where("user_id=?", uid).Pluck("content_id", &rows).Error
	return rows, err
}

func (s *AdminOpsDomainService) SetViewerReleaseReminder(ctx context.Context, uid, cid int64, enabled bool) error {
	if uid <= 0 {
		return UnauthorizedErr("Sign in to manage reminders.")
	}
	if cid <= 0 {
		return BadRequestErr("Enter a valid title ID.")
	}
	db := s.db.WithContext(ctx)
	if !enabled {
		return db.Exec("DELETE FROM push_release_reminders WHERE user_id=? AND content_id=?", uid, cid).Error
	}
	var count int64
	if err := db.Table("contents").Where("id=?", cid).Count(&count).Error; err != nil {
		return err
	}
	if count == 0 {
		return NotFoundErr("Title not found.")
	}
	result := db.Exec(`INSERT INTO push_release_reminders(user_id,content_id) SELECT ?,id FROM contents WHERE id=?
		ON CONFLICT DO NOTHING`, uid, cid)
	return result.Error
}

func (s *AdminOpsDomainService) RunPushCampaigns(ctx context.Context) error {
	db := s.db.WithContext(ctx)
	if err := db.Exec(`INSERT INTO push_campaigns(title,body,content_id,category,audience,target_user_id,reminder_key)
		SELECT LEFT(c.title,255),'Your saved title is ready to watch.',c.id,'release','user',r.user_id,r.user_id||':'||r.content_id
		FROM push_release_reminders r JOIN contents c ON c.id=r.content_id
		WHERE UPPER(c.status)='PUBLISHED' AND (c.release_date IS NULL OR c.release_date <= (NOW() AT TIME ZONE 'Asia/Kolkata')::date)
			AND NOT EXISTS (SELECT 1 FROM push_campaigns p WHERE p.reminder_key=r.user_id||':'||r.content_id)
		LIMIT 100 ON CONFLICT (reminder_key) DO NOTHING`).Error; err != nil {
		return err
	}
	for range 8 {
		expanded, err := s.expandPushCampaign(ctx)
		if err != nil {
			return err
		}
		if !expanded {
			break
		}
	}
	if s.fcm == nil || !s.fcm.Enabled() {
		return nil
	}
	group, deliveryCtx := errgroup.WithContext(ctx)
	for range 4 {
		group.Go(func() error {
			for range 25 {
				processed, err := s.deliverPushRecipient(deliveryCtx)
				if err != nil || !processed {
					return err
				}
			}
			return nil
		})
	}
	return group.Wait()
}

type QueuedPushCampaign struct {
	ID                    int64
	Title, Body, Category string
	ContentID             *int64
	Slug, ContentType     string
}

func pushTitlePath(cid *int64, slug, contentType string) string {
	if cid == nil {
		return "/notifications"
	}
	if slug == "" {
		slug = strconv.FormatInt(*cid, 10)
	}
	prefix := "/movies/"
	switch strings.ToUpper(contentType) {
	case "SERIES", "TV_SHOW", "SHOW":
		prefix = "/shows/"
	}
	return prefix + url.PathEscape(slug)
}

func (s *AdminOpsDomainService) expandPushCampaign(ctx context.Context) (bool, error) {
	var camp QueuedPushCampaign
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Raw(`SELECT p.id,p.title,p.body,p.category,p.content_id,COALESCE(c.slug,'') slug,
			COALESCE(c.content_type,'') content_type FROM push_campaigns p LEFT JOIN contents c ON c.id=p.content_id
			WHERE p.expanded_at IS NULL AND p.scheduled_at <= NOW() AND (p.content_id IS NULL OR UPPER(c.status)='PUBLISHED') ORDER BY p.scheduled_at,p.id LIMIT 1 FOR UPDATE OF p SKIP LOCKED`).Scan(&camp)
		if result.Error != nil || camp.ID == 0 {
			return result.Error
		}
		notificationID, err := insertCampaignNotification(tx, camp)
		if err != nil {
			return err
		}
		if err := tx.Exec(`WITH audience AS (
			SELECT u.id FROM users u JOIN push_campaigns p ON p.id=?
			LEFT JOIN push_preferences f ON f.user_id=u.id
			WHERE UPPER(COALESCE(u.status,'ACTIVE'))='ACTIVE'
				AND (p.category='account' OR (p.category='release' AND COALESCE(f.releases,true)) OR (p.category='promotion' AND COALESCE(f.promotions,true)))
				AND (p.audience='all' OR (p.audience='user' AND u.id=p.target_user_id)
					OR (p.audience='watchlist' AND EXISTS (SELECT 1 FROM watchlist w WHERE w.user_id=u.id AND w.content_id=p.content_id))
					OR (p.audience='language' AND EXISTS (
						SELECT 1 FROM watchlist w JOIN contents c ON c.id=w.content_id
						WHERE w.user_id=u.id AND LOWER(c.original_language_code)=p.language)))
		), inbox AS (
			INSERT INTO user_notifications(user_id,notification_id) SELECT id,? FROM audience RETURNING id,user_id
		) INSERT INTO push_campaign_recipients(campaign_id,user_id,inbox_id) SELECT ?,user_id,id FROM inbox`, camp.ID, notificationID, camp.ID).Error; err != nil {
			return err
		}
		return tx.Exec("UPDATE push_campaigns SET expanded_at=NOW() WHERE id=?", camp.ID).Error
	})
	return camp.ID > 0, err
}

// The deployed notifications schema stores text in message and does not have
// body/type. Keep compatibility with older installations that have those fields.
func insertCampaignNotification(tx *gorm.DB, camp QueuedPushCampaign) (int64, error) {
	var optional []string
	if err := tx.Raw(`SELECT attname FROM pg_attribute WHERE attrelid = 'notifications'::regclass
		AND attnum > 0 AND NOT attisdropped AND attname IN ('body','type')`).Scan(&optional).Error; err != nil {
		return 0, fmt.Errorf("inspect notification columns: %w", err)
	}
	query, args := campaignNotificationInsert(camp, optional)
	var id int64
	if err := tx.Raw(query, args...).Scan(&id).Error; err != nil {
		return 0, fmt.Errorf("create campaign notification: %w", err)
	}
	if id <= 0 {
		return 0, errors.New("create campaign notification: missing returned ID")
	}
	return id, nil
}

func campaignNotificationInsert(camp QueuedPushCampaign, optional []string) (string, []interface{}) {
	columns := "title,message,channel,action_url"
	values := "?,?,?,?"
	args := []interface{}{camp.Title, camp.Body, "PUSH", pushTitlePath(camp.ContentID, camp.Slug, camp.ContentType)}
	for _, column := range optional {
		switch column {
		case "body":
			columns += ",body"
			args = append(args, camp.Body)
		case "type":
			columns += ",type"
			args = append(args, camp.Category)
		default:
			continue
		}
		values += ",?"
	}
	return "INSERT INTO notifications(" + columns + ") VALUES (" + values + ") RETURNING id", args
}

type claimedPush struct {
	QueuedPushCampaign
	UserID, InboxID int64
	ImageURL        string
	Attempts        int
}

func (s *AdminOpsDomainService) deliverPushRecipient(ctx context.Context) (bool, error) {
	db := s.db.WithContext(ctx)
	var p claimedPush
	if err := db.Raw(`WITH due AS (
		SELECT campaign_id,user_id FROM push_campaign_recipients WHERE state IN ('queued','sending') AND next_attempt_at<=NOW()
		ORDER BY next_attempt_at LIMIT 1 FOR UPDATE SKIP LOCKED
	), claim AS (
		UPDATE push_campaign_recipients r SET state='sending',attempts=r.attempts+1,next_attempt_at=NOW()+INTERVAL '2 minutes'
		FROM due WHERE r.campaign_id=due.campaign_id AND r.user_id=due.user_id RETURNING r.*
	) SELECT c.id,c.title,c.body,c.category,c.image_url,c.content_id,COALESCE(t.slug,'') slug,COALESCE(t.content_type,'') content_type,
		r.user_id,r.inbox_id,r.attempts FROM claim r JOIN push_campaigns c ON c.id=r.campaign_id LEFT JOIN contents t ON t.id=c.content_id`).Scan(&p).Error; err != nil {
		return false, err
	}
	if p.ID == 0 {
		return false, nil
	}
	var eligible bool
	if err := db.Raw(`SELECT EXISTS (SELECT 1 FROM users u LEFT JOIN push_preferences f ON f.user_id=u.id
		WHERE u.id=? AND UPPER(COALESCE(u.status,'ACTIVE'))='ACTIVE'
		AND CASE ? WHEN 'release' THEN COALESCE(f.releases,true) WHEN 'promotion' THEN COALESCE(f.promotions,true) ELSE true END)`, p.UserID, p.Category).Scan(&eligible).Error; err != nil {
		return false, err
	}
	var accepted, failed int
	var transient bool
	state := "no_devices"
	if eligible && p.Attempts <= 3 {
		var tokens []string
		if err := db.Table("devices").Distinct().Where("user_id=? AND COALESCE(is_active,true) AND NULLIF(BTRIM(fcm_token),'') IS NOT NULL", p.UserID).
			Limit(10).Pluck("fcm_token", &tokens).Error; err != nil {
			return false, err
		}
		data := map[string]string{"notificationId": strconv.FormatInt(p.InboxID, 10), "url": pushTitlePath(p.ContentID, p.Slug, p.ContentType)}
		if p.ContentID != nil {
			data["contentId"] = strconv.FormatInt(*p.ContentID, 10)
		}
		sendCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
		for _, token := range tokens {
			if _, err := s.fcm.SendToToken(sendCtx, token, p.Title, p.Body, p.ImageURL, data); err != nil {
				failed++
				transient = transient || messaging.IsInternal(err) || messaging.IsUnavailable(err) || messaging.IsQuotaExceeded(err)
				if messaging.IsUnregistered(err) {
					if err := db.Exec("UPDATE devices SET fcm_token=NULL WHERE user_id=? AND fcm_token=?", p.UserID, token).Error; err != nil {
						slog.Warn("could not clear expired push registration", "user_id", p.UserID)
					}
				}
			} else {
				accepted++
			}
		}
		cancel()
		switch {
		case accepted > 0 && failed > 0:
			state = "partial"
		case accepted > 0:
			state = "accepted"
		case transient && p.Attempts < 3:
			state = "queued"
		case failed > 0:
			state = "failed"
		}
	} else if !eligible {
		state = "skipped"
	} else {
		state = "failed"
	}
	return true, db.Exec(`UPDATE push_campaign_recipients SET state=?,accepted=?,failed=?,next_attempt_at=NOW()+INTERVAL '1 minute'
		WHERE campaign_id=? AND user_id=? AND attempts=?`, state, accepted, failed, p.ID, p.UserID, p.Attempts).Error
}

func (s *AdminOpsDomainService) RecordPushEvent(ctx context.Context, uid, inboxID int64, event string) error {
	if uid <= 0 {
		return UnauthorizedErr("Sign in to open notifications.")
	}
	if inboxID <= 0 {
		return BadRequestErr("Invalid notification ID.")
	}
	db := s.db.WithContext(ctx)
	if event == "received" {
		return db.Exec(`UPDATE push_campaign_recipients SET received_at=COALESCE(received_at,NOW()) WHERE user_id=? AND inbox_id=?`, uid, inboxID).Error
	}
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`UPDATE push_campaign_recipients SET opened_at=COALESCE(opened_at,NOW()) WHERE user_id=? AND inbox_id=?`, uid, inboxID).Error; err != nil {
			return err
		}
		return tx.Exec(`UPDATE user_notifications SET is_read=true,read_at=COALESCE(read_at,NOW()) WHERE user_id=? AND id=?`, uid, inboxID).Error
	})
}

package service

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
	"github.com/maxxpixels/go-monolith/internal/repository"
)

// AdsDomainService handles ad queue assembly, targeting, provider management, and ad events.
type AdsDomainService struct {
	repo     repositories.AdsAdminRepository
	settings repositories.SettingsAdminRepository
}

// NewAdsDomainService creates an AdsDomainService.
func NewAdsDomainService(repo repositories.AdsAdminRepository) *AdsDomainService {
	return &AdsDomainService{repo: repo}
}

const avodVASTSettingKey = "avod_vast_tag_url"
const inmobiVASTSettingKey = "avod_inmobi_vast_tag_url"
const avodVASTHost = "ads.maxxpixels.com"

func (s *AdsDomainService) SetVASTSettings(settings repositories.SettingsAdminRepository) {
	s.settings = settings
}

func validAVODVASTTag(tag string) bool {
	u, err := url.Parse(tag)
	return err == nil && u.Scheme == "https" && strings.EqualFold(u.Host, avodVASTHost) &&
		u.User == nil && u.Fragment == "" && u.Path != "" && u.Path != "/"
}

func (s *AdsDomainService) AVODVASTTag(ctx context.Context) (string, error) {
	if s.settings == nil {
		return "", nil
	}
	return s.settings.GetSettingValue(ctx, avodVASTSettingKey)
}

func validInMobiVASTTag(tag string) bool {
	u, err := url.Parse(tag)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" ||
		u.Fragment != "" || u.Path == "" || u.Path == "/" {
		return false
	}
	host := strings.ToLower(u.Hostname())
	return host == "inmobi.com" || strings.HasSuffix(host, ".inmobi.com")
}

func (s *AdsDomainService) InMobiVASTTag(ctx context.Context) (string, error) {
	if s.settings == nil {
		return "", nil
	}
	return s.settings.GetSettingValue(ctx, inmobiVASTSettingKey)
}

func (s *AdsDomainService) SaveInMobiVASTTag(ctx context.Context, tag string) error {
	tag = strings.TrimSpace(tag)
	if tag != "" && !validInMobiVASTTag(tag) {
		return BadRequestErr("Enter the full HTTPS video VAST tag supplied by InMobi.")
	}
	return s.saveVASTSetting(ctx, inmobiVASTSettingKey, tag)
}

func (s *AdsDomainService) SaveAVODVASTTag(ctx context.Context, tag string) error {
	tag = strings.TrimSpace(tag)
	if tag != "" && !validAVODVASTTag(tag) {
		return BadRequestErr("Enter the full HTTPS VAST tag URL on ads.maxxpixels.com, including its path.")
	}
	return s.saveVASTSetting(ctx, avodVASTSettingKey, tag)
}

func (s *AdsDomainService) saveVASTSetting(ctx context.Context, key, tag string) error {
	if s.settings == nil {
		return fmt.Errorf("ad settings repository unavailable")
	}
	updated, err := s.settings.UpsertSettings(ctx, map[string]interface{}{key: tag})
	if err != nil {
		return err
	}
	if updated != 1 {
		return fmt.Errorf("could not save the AVOD VAST tag")
	}
	return nil
}

func (s *AdsDomainService) avodVASTSources(ctx context.Context) []string {
	var tags []string
	if tag, err := s.AVODVASTTag(ctx); err == nil && validAVODVASTTag(tag) {
		tags = append(tags, tag)
	}
	if tag, err := s.InMobiVASTTag(ctx); err == nil && validInMobiVASTTag(tag) {
		tags = append(tags, tag)
	}
	return tags
}

func adSupportedPlayback(mode string) bool {
	switch strings.ToUpper(strings.TrimSpace(mode)) {
	case "AVOD", "FREE":
		return true
	default:
		return false
	}
}

func emptyAdQueue() map[string]interface{} {
	return map[string]interface{}{
		"enabled": false, "pre_roll": []map[string]interface{}{},
		"mid_roll": []map[string]interface{}{}, "post_roll": []map[string]interface{}{},
	}
}

// BuildAdQueue evaluates active ad campaigns against device/language/content targeting filters.
func (s *AdsDomainService) BuildAdQueue(ctx context.Context, contentID int64, deviceType, langCode, contentType string) (map[string]interface{}, interface{}, bool) {
	preRoll := make([]map[string]interface{}, 0)
	midRoll := make([]map[string]interface{}, 0)
	postRoll := make([]map[string]interface{}, 0)
	var firstVast interface{}
	if s == nil || s.repo == nil {
		return map[string]interface{}{"pre_roll": preRoll, "mid_roll": midRoll, "post_roll": postRoll}, nil, false
	}

	// A configured first-party tag supplies pre-roll for every AVOD title. Existing
	// campaign breaks remain the fallback when the standalone tag is cleared.
	if tags := s.avodVASTSources(ctx); len(tags) > 0 {
		tag := tags[0]
		queue := emptyAdQueue()
		queue["enabled"] = true
		queue["vast_tag_urls"] = tags
		queue["pre_roll"] = []map[string]interface{}{{
			"title": "Advertisement", "tag_url": tag, "tagUrl": tag, "vast_tag_urls": tags,
		}}
		return queue, tag, true
	}

	// Check the content's own VAST tag URL (e.g. from series AVOD configuration).
	var contentVastURL string
	var contentVastErr error
	if contentID > 0 && s != nil && s.repo != nil {
		contentVastURL, contentVastErr = s.repo.GetContentVASTTag(ctx, contentID)
		if contentVastErr != nil {
			contentVastURL = ""
		}
	}
	if contentVastURL != "" {
		queue := emptyAdQueue()
		queue["enabled"] = true
		queue["vast_tag_urls"] = []string{contentVastURL}
		queue["pre_roll"] = []map[string]interface{}{{
			"title": "Advertisement", "tag_url": contentVastURL, "tagUrl": contentVastURL, "vast_tag_urls": []string{contentVastURL},
		}}
		return queue, contentVastURL, true
	}

	rows, err := s.repo.ListActiveCampaigns(ctx)
	if err != nil {
		return map[string]interface{}{"pre_roll": preRoll, "mid_roll": midRoll, "post_roll": postRoll}, nil, false
	}

	cdnHost := strings.TrimRight(strings.TrimSpace(os.Getenv("BUNNY_STREAM_CDN_HOSTNAME")), "/")
	devUpper := strings.ToUpper(strings.TrimSpace(deviceType))
	langLower := strings.ToLower(strings.TrimSpace(langCode))
	typeUpper := strings.ToUpper(strings.TrimSpace(contentType))

	for _, row := range rows {
		n := repository.NormalizeRow(row)
		if target := repository.ToInt64(n["impressionsTarget"]); target > 0 {
			if delivered := repository.ToInt64(n["impressionsDelivered"]); delivered >= target {
				continue
			}
		}
		if td, ok := n["targetDevices"].(string); ok && strings.TrimSpace(td) != "" && !strings.EqualFold(strings.TrimSpace(td), "ALL") && devUpper != "" {
			if !strings.Contains(strings.ToUpper(td), devUpper) &&
				!(devUpper == "ANDROID" && strings.Contains(strings.ToUpper(td), "MOBILE")) &&
				!(devUpper == "IOS" && strings.Contains(strings.ToUpper(td), "MOBILE")) {
				continue
			}
		}
		if tl, ok := n["targetLanguage"].(string); ok && strings.TrimSpace(tl) != "" && !strings.EqualFold(strings.TrimSpace(tl), "ALL") && langLower != "" {
			if !strings.Contains(strings.ToLower(tl), langLower) {
				continue
			}
		}
		if tc, ok := n["targetContentType"].(string); ok && strings.TrimSpace(tc) != "" && !strings.EqualFold(strings.TrimSpace(tc), "ALL") && typeUpper != "" {
			if !strings.Contains(strings.ToUpper(tc), typeUpper) {
				continue
			}
		}

		videoURL := ""
		for _, k := range []string{"videoUrl", "video_url"} {
			if sv, ok := n[k].(string); ok && strings.TrimSpace(sv) != "" {
				videoURL = strings.TrimSpace(sv)
				break
			}
		}
		vastURL := ""
		for _, k := range []string{"vastTagUrl", "vast_tag_url"} {
			if sv, ok := n[k].(string); ok && strings.TrimSpace(sv) != "" {
				vastURL = strings.TrimSpace(sv)
				break
			}
		}
		if videoURL == "" && cdnHost != "" {
			for _, k := range []string{"bunnyVideoGuid", "bunny_video_guid", "streamVideoId", "stream_video_id"} {
				if sv, ok := n[k].(string); ok && strings.TrimSpace(sv) != "" {
					videoURL = fmt.Sprintf("https://%s/%s/playlist.m3u8", cdnHost, strings.TrimSpace(sv))
					break
				}
			}
		}
		if videoURL == "" && vastURL == "" {
			continue
		}
		if vastURL != "" && firstVast == nil {
			firstVast = vastURL
		}

		title := fmt.Sprintf("%v", repository.FirstNonNil(n["campaignName"], n["name"], n["advertiserName"], "Advertisement"))
		if title == "<nil>" || strings.TrimSpace(title) == "" {
			title = "Advertisement"
		}
		skipAfter := int64(5)
		if v := repository.FirstNonNil(n["skipOffsetSeconds"], n["skip_offset_seconds"]); v != nil {
			skipAfter = repository.ToInt64(v)
		}
		dur := repository.ToInt64(repository.FirstNonNil(n["durationSeconds"], n["duration_seconds"]))
		clickURL, _ := repository.FirstNonNil(n["clickUrl"], n["click_url"]).(string)
		adID := repository.ToInt64(n["id"])

		item := map[string]interface{}{
			"id": adID, "ad_id": adID, "campaign_id": adID,
			"title": title, "name": title,
			"video_url": videoURL, "videoUrl": videoURL, "stream_url": videoURL,
			"tag_url": vastURL, "tagUrl": vastURL,
			"click_url": clickURL, "clickUrl": clickURL,
			"skip_after": skipAfter, "skipAfter": skipAfter,
			"duration_seconds": dur, "durationSeconds": dur,
		}

		breakType := strings.ToUpper(fmt.Sprintf("%v", repository.FirstNonNil(n["adBreakType"], n["ad_break_type"], n["adType"], n["ad_type"], "PRE_ROLL")))
		switch {
		case strings.Contains(breakType, "MID"):
			item["time_markers"] = []int{120, 300, 600, 900}
			midRoll = append(midRoll, item)
		case strings.Contains(breakType, "POST"):
			postRoll = append(postRoll, item)
		default:
			preRoll = append(preRoll, item)
		}
	}

	hasAds := len(preRoll) > 0 || len(midRoll) > 0 || len(postRoll) > 0
	queue := map[string]interface{}{
		"enabled":   hasAds,
		"pre_roll":  preRoll,
		"mid_roll":  midRoll,
		"post_roll": postRoll,
	}
	return queue, firstVast, hasAds
}

// GetPublicAdQueue returns the formatted ad queue payload for public clients.
func (s *AdsDomainService) GetPublicAdQueue(ctx context.Context, contentID int64, devType string) map[string]interface{} {
	queue := emptyAdQueue()
	var firstVast interface{}
	hasAds := false
	if contentID > 0 && s != nil && s.repo != nil {
		langCode, contentType, mode := s.repo.GetContentTargetingMeta(ctx, contentID)
		if adSupportedPlayback(mode) {
			queue, firstVast, hasAds = s.BuildAdQueue(ctx, contentID, devType, langCode, contentType)
		}
	}
	return map[string]interface{}{
		"enabled":       hasAds,
		"vast_tag_url":  firstVast,
		"vast_tag_urls": queue["vast_tag_urls"],
		"pre_roll":      queue["pre_roll"],
		"mid_roll":      queue["mid_roll"],
		"post_roll":     queue["post_roll"],
		"queue":         queue,
		"data":          queue,
		"result":        queue,
	}
}

func (s *AdsDomainService) ListCampaigns(ctx context.Context) ([]map[string]interface{}, error) {
	return s.repo.ListCampaigns(ctx)
}

func (s *AdsDomainService) ListProviders(ctx context.Context) ([]map[string]interface{}, error) {
	return s.repo.ListProviders(ctx)
}

func (s *AdsDomainService) CreateProvider(ctx context.Context, body map[string]interface{}) (map[string]interface{}, error) {
	clean := repository.NormalizeSnakeBody(body, map[string]bool{
		"code": true, "name": true, "type": true, "network_code": true, "publisher_id": true,
		"app_id": true, "account_id": true, "is_active": true, "is_bidding_enabled": true,
		"status": true, "created_at": true, "updated_at": true,
	})
	return s.repo.CreateProvider(ctx, clean)
}

func (s *AdsDomainService) UpdateProvider(ctx context.Context, id int64, body map[string]interface{}) error {
	clean := repository.NormalizeSnakeBody(body, map[string]bool{
		"code": true, "name": true, "type": true, "network_code": true, "publisher_id": true,
		"app_id": true, "account_id": true, "is_active": true, "is_bidding_enabled": true,
		"status": true, "updated_at": true,
	})
	return s.repo.UpdateProvider(ctx, id, clean)
}

func (s *AdsDomainService) GetAdPerformance(ctx context.Context) map[string]interface{} {
	total, imp, clicks, rev := s.repo.GetAdPerformance(ctx)
	return map[string]interface{}{
		"totalEvents":  total,
		"impressions":  imp,
		"clicks":       clicks,
		"revenuePaise": rev,
	}
}

func (s *AdsDomainService) ListAdEvents(ctx context.Context) ([]map[string]interface{}, error) {
	return s.repo.ListAdEvents(ctx)
}

func IsAdMobClick(provider, eventType string) bool {
	if !strings.EqualFold(strings.TrimSpace(provider), "admob") {
		return false
	}
	switch strings.ToUpper(strings.TrimSpace(eventType)) {
	case "CLICK", "CLICKED", "AD_CLICKED":
		return true
	default:
		return false
	}
}

func (s *AdsDomainService) CreateAdEvent(ctx context.Context, body map[string]interface{}) (map[string]interface{}, error) {
	norm := map[string]interface{}{}
	for k, v := range body {
		norm[k] = v
	}
	if norm["campaign_id"] == nil && norm["campaignId"] == nil && norm["ad_id"] != nil {
		norm["campaign_id"] = norm["ad_id"]
	}
	if norm["content_id"] == nil && norm["contentId"] == nil && norm["video_id"] != nil {
		norm["content_id"] = norm["video_id"]
	}
	if norm["session_token"] == nil && norm["sessionToken"] == nil && norm["session_id"] != nil {
		norm["session_token"] = norm["session_id"]
	}
	if norm["event_type"] == nil && norm["eventType"] == nil {
		norm["event_type"] = "IMPRESSION"
	}
	if m, ok := norm["metadata"]; ok && m != nil {
		if _, isStr := m.(string); !isStr {
			norm["metadata"] = repository.MustJSON(m)
		}
	}
	clean := repository.NormalizeSnakeBody(norm, map[string]bool{
		"session_token": true, "campaign_id": true, "provider_code": true, "event_type": true,
		"content_id": true, "producer_id": true, "dedup_key": true, "revenue_paise": true,
		"metadata": true, "created_at": true,
	})
	provider, _ := clean["provider_code"].(string)
	eventType, _ := clean["event_type"].(string)
	if IsAdMobClick(provider, eventType) {
		return nil, nil
	}
	if sessionToken, _ := clean["session_token"].(string); strings.TrimSpace(sessionToken) == "" {
		clean["session_token"] = "ad-event-" + uuid.NewString()
	}
	if dk, ok := clean["dedup_key"].(string); !ok || strings.TrimSpace(dk) == "" {
		clean["dedup_key"] = fmt.Sprintf("ad_%v_%d", clean["campaign_id"], time.Now().UnixNano())
	}
	if err := s.repo.CreateAdEvent(ctx, clean); err != nil {
		return nil, err
	}
	if strings.EqualFold(eventType, "IMPRESSION") {
		if cid := repository.ToInt64(repository.FirstNonNil(clean["campaign_id"], clean["campaignId"])); cid > 0 {
			_ = s.repo.IncrementCampaignImpressions(ctx, cid)
		}
	}
	return repository.NormalizeRow(clean), nil
}

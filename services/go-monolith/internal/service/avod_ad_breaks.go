package service

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

const avodAdBreaksSettingKey = "avod_ssai_ad_breaks"

type AVODAdTags struct {
	MaxxPixels string `json:"maxxPixels"`
	InMobi     string `json:"inMobi"`
}

type AVODAdBreakSettings struct {
	MidRollSeconds []int64    `json:"midRollSeconds"`
	MidRoll        AVODAdTags `json:"midRoll"`
	PostRoll       AVODAdTags `json:"postRoll"`
}

func (s *AdsDomainService) AVODAdBreakSettings(ctx context.Context) (AVODAdBreakSettings, error) {
	var settings AVODAdBreakSettings
	if s.settings == nil {
		return settings, nil
	}
	raw, err := s.settings.GetSettingValue(ctx, avodAdBreaksSettingKey)
	if err == nil && raw != "" {
		err = json.Unmarshal([]byte(raw), &settings)
	}
	return settings, err
}

func (s *AdsDomainService) SaveAVODAdBreakSettings(ctx context.Context, settings AVODAdBreakSettings) (AVODAdBreakSettings, error) {
	for _, tags := range []*AVODAdTags{&settings.MidRoll, &settings.PostRoll} {
		tags.MaxxPixels, tags.InMobi = strings.TrimSpace(tags.MaxxPixels), strings.TrimSpace(tags.InMobi)
		if tags.MaxxPixels != "" && !validAVODVASTTag(tags.MaxxPixels) {
			return settings, BadRequestErr("Enter the full HTTPS VAST URL from ads.maxxpixels.com.")
		}
		if tags.InMobi != "" && !validInMobiVASTTag(tags.InMobi) {
			return settings, BadRequestErr("Enter the full HTTPS video VAST tag supplied by InMobi.")
		}
	}
	for _, seconds := range settings.MidRollSeconds {
		if seconds <= 0 {
			return settings, BadRequestErr("Mid-roll times must be positive whole seconds.")
		}
	}
	if len(settings.MidRoll.sources()) > 0 && len(settings.MidRollSeconds) == 0 {
		return settings, BadRequestErr("Enter at least one mid-roll time to use the mid-roll tags.")
	}
	slices.Sort(settings.MidRollSeconds)
	settings.MidRollSeconds = slices.Compact(settings.MidRollSeconds)
	raw, err := json.Marshal(settings)
	if err != nil {
		return settings, err
	}
	return settings, s.saveVASTSetting(ctx, avodAdBreaksSettingKey, string(raw))
}

func (tags AVODAdTags) sources() []string {
	var result []string
	if validAVODVASTTag(tags.MaxxPixels) {
		result = append(result, tags.MaxxPixels)
	}
	if validInMobiVASTTag(tags.InMobi) {
		result = append(result, tags.InMobi)
	}
	return result
}

type SSAIAdBreak struct {
	ID     string
	Offset string
	Tags   []string
}

func (s *AdsDomainService) avodAdBreaks(ctx context.Context, durationSeconds int64) []SSAIAdBreak {
	var breaks []SSAIAdBreak
	if tags := s.avodVASTSources(ctx); len(tags) > 0 {
		breaks = append(breaks, SSAIAdBreak{ID: "pre", Offset: "start", Tags: tags})
	}
	settings, err := s.AVODAdBreakSettings(ctx)
	if err != nil {
		return breaks
	}
	if tags := settings.MidRoll.sources(); len(tags) > 0 {
		for _, seconds := range settings.MidRollSeconds {
			if seconds <= 0 || seconds >= durationSeconds {
				continue
			}
			breaks = append(breaks, SSAIAdBreak{
				ID:     fmt.Sprintf("mid-%d", seconds),
				Offset: fmt.Sprintf("%02d:%02d:%02d.000", seconds/3600, seconds/60%60, seconds%60),
				Tags:   tags,
			})
		}
	}
	if tags := settings.PostRoll.sources(); len(tags) > 0 {
		breaks = append(breaks, SSAIAdBreak{ID: "post", Offset: "end", Tags: tags})
	}
	return breaks
}

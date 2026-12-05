package repository

import (
	"reflect"
	"strings"
	"testing"
)

func TestSnakeCamelConversions(t *testing.T) {
	if got := SnakeToCamel("poster_url"); got != "posterUrl" {
		t.Fatalf("SnakeToCamel(poster_url) = %q, want posterUrl", got)
	}
	if got := SnakeToCamel("already"); got != "already" {
		t.Fatalf("SnakeToCamel(already) = %q, want already", got)
	}
	if got := CamelToSnake("bannerImageUrl"); got != "banner_image_url" {
		t.Fatalf("CamelToSnake(bannerImageUrl) = %q, want banner_image_url", got)
	}
}

func TestParseHHMMSSToSeconds(t *testing.T) {
	cases := []struct {
		in     interface{}
		want   int
		wantOK bool
	}{
		{"90", 90, true},
		{"01:30", 90, true},
		{"01:02:03", 3723, true},
		{"", 0, false},
		{"bad:val", 0, false},
	}
	for _, tc := range cases {
		got, ok := ParseHHMMSSToSeconds(tc.in)
		if ok != tc.wantOK || got != tc.want {
			t.Fatalf("ParseHHMMSSToSeconds(%v) = (%d, %v), want (%d, %v)", tc.in, got, ok, tc.want, tc.wantOK)
		}
	}
}

func TestNormalizeRow(t *testing.T) {
	orig := map[string]interface{}{
		"id":                     int64(7),
		"original_language_code": "te",
		"skip_intro_start":       95,
		"poster_url":             "https://cdn.example.com/poster.jpg",
	}
	got := NormalizeRow(orig)

	// Ensure original map was not mutated.
	if _, exists := orig["posterUrl"]; exists {
		t.Fatalf("NormalizeRow mutated caller map")
	}
	if _, exists := orig["originalLanguage"]; exists {
		t.Fatalf("NormalizeRow mutated caller map with originalLanguage")
	}

	if got["originalLanguage"] != "Telugu" || got["language"] != "Telugu" || got["languageName"] != "Telugu" {
		t.Fatalf("unexpected language display values: %#v", got)
	}
	if got["skipIntroStart"] != "00:01:35" {
		t.Fatalf("skipIntroStart = %v, want 00:01:35", got["skipIntroStart"])
	}
	if got["skip_intro_start"] != 95 {
		t.Fatalf("skip_intro_start = %v, want 95 preserved", got["skip_intro_start"])
	}
	if got["posterUrl"] != "https://cdn.example.com/poster.jpg" {
		t.Fatalf("posterUrl = %v", got["posterUrl"])
	}
}

func TestLanguageWhere(t *testing.T) {
	w, args := LanguageWhere("kannada")
	if !strings.Contains(w, "IN (?,?)") || !reflect.DeepEqual(args, []interface{}{"kannada", "kn"}) {
		t.Fatalf("kannada where = (%q, %#v)", w, args)
	}

	w, args = LanguageWhere("non-kannada")
	if !strings.Contains(w, "NOT IN (?,?)") || !reflect.DeepEqual(args, []interface{}{"kannada", "kn"}) {
		t.Fatalf("non-kannada where = (%q, %#v)", w, args)
	}

	for _, key := range []string{"hindi", "hi"} {
		w, args = LanguageWhere(key)
		if !strings.Contains(w, "IN (?,?)") || !reflect.DeepEqual(args, []interface{}{"hindi", "hi"}) {
			t.Fatalf("%s where = (%q, %#v)", key, w, args)
		}
	}

	w, args = LanguageWhere("all")
	if w != "1=1" || args != nil {
		t.Fatalf("all where = (%q, %#v)", w, args)
	}
}

func TestNormalizeContentWriteBody(t *testing.T) {
	in := map[string]interface{}{
		"title":             "Sample Movie",
		"masterPlaylistUrl": "https://cdn.example.com/hls/master.m3u8",
		"skipIntroStart":    "00:01:30",
		"subtitles":         []interface{}{map[string]interface{}{"lang": "en", "url": "https://cdn.example.com/en.vtt"}},
		"originalLanguage":  "Kannada",
		"duration_seconds":  "   ",
		"publishedAt":       "",
	}
	got := NormalizeContentWriteBody(in)

	if got["master_playlist_url"] != "https://cdn.example.com/hls/master.m3u8" {
		t.Fatalf("master_playlist_url = %v", got["master_playlist_url"])
	}
	if got["stream_url"] != "https://cdn.example.com/hls/master.m3u8" || got["hls_url"] != "https://cdn.example.com/hls/master.m3u8" {
		t.Fatalf("expected stream_url and hls_url populated from master_playlist_url, got %#v", got)
	}
	if got["skip_intro_start"] != 90 {
		t.Fatalf("skip_intro_start = %v, want 90", got["skip_intro_start"])
	}
	if _, ok := got["subtitles_json"].(string); !ok {
		t.Fatalf("expected subtitles_json string, got %#v", got["subtitles_json"])
	}
	if got["original_language_code"] != "kn" {
		t.Fatalf("original_language_code = %v, want kn", got["original_language_code"])
	}
	if val, exists := got["duration_seconds"]; !exists || val != nil {
		t.Fatalf("expected empty duration_seconds to map to nil, got (%v, %v)", val, exists)
	}
	if val, exists := got["published_at"]; !exists || val != nil {
		t.Fatalf("expected empty published_at to map to nil, got (%v, %v)", val, exists)
	}
}

func TestNormalizePlanBody(t *testing.T) {
	in := map[string]interface{}{
		"name":           "Gold",
		"autopayEnabled": true,
		"active":         true,
		"maxStreams":     4,
		"maxResolution":  "4K",
	}
	got := NormalizePlanBody(in)

	if got["is_autopay_eligible"] != true {
		t.Fatalf("is_autopay_eligible = %v", got["is_autopay_eligible"])
	}
	if got["is_active"] != true {
		t.Fatalf("is_active = %v", got["is_active"])
	}
	if got["max_concurrent_streams"] != 4 {
		t.Fatalf("max_concurrent_streams = %v", got["max_concurrent_streams"])
	}
	if got["max_resolution"] != "4K" || got["max_video_quality"] != "4K" {
		t.Fatalf("expected both max_resolution and max_video_quality to be 4K, got %#v", got)
	}
}

func TestNormalizeContentWriteBody_CastAndWarningsMarshaled(t *testing.T) {
	in := map[string]interface{}{
		"title":           "Test",
		"cast":            []interface{}{"Actor A", "Actor B"},
		"contentWarnings": []interface{}{"Violence", "Language"},
		"qualityBadges":   []interface{}{"4K", "Dolby"},
	}
	got := NormalizeContentWriteBody(in)

	if _, exists := got["cast"]; exists {
		t.Fatalf("expected raw cast key removed")
	}
	if got["cast_json"] != `["Actor A","Actor B"]` {
		t.Fatalf("cast_json = %v, want JSON array string", got["cast_json"])
	}
	if got["content_warnings"] != `["Violence","Language"]` {
		t.Fatalf("content_warnings = %v, want JSON array string", got["content_warnings"])
	}
	if got["quality_badges"] != `["4K","Dolby"]` {
		t.Fatalf("quality_badges = %v, want JSON array string", got["quality_badges"])
	}
}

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
	for _, test := range []struct {
		key     string
		values  []interface{}
		exclude bool
	}{
		{"kannada", []interface{}{"kannada", "kn", "kan"}, false},
		{"non-kannada", []interface{}{"kannada", "kn", "kan"}, true},
		{"hi", []interface{}{"hindi", "hi"}, false},
		{"od", []interface{}{"odia", "or", "od", "oriya", "ori"}, false},
		{"gon", []interface{}{"gon"}, false},
	} {
		where, args := LanguageWhere(test.key)
		expectedArgs := append(append(append([]interface{}{}, test.values...), test.values...), test.values...)
		if !strings.Contains(where, "FROM languages lang") || strings.HasPrefix(where, "NOT (") != test.exclude ||
			!reflect.DeepEqual(args, expectedArgs) || strings.Count(where, "?") != len(args) {
			t.Fatalf("%s where = (%q, %#v)", test.key, where, args)
		}
	}
	if where, args := LanguageWhere("all"); where != "1=1" || args != nil {
		t.Fatalf("all where = (%q, %#v)", where, args)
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

func TestSeriesTypeNormalization(t *testing.T) {
	for _, alias := range []string{"SERIES", "Web Series", "web-series", "WEB_SERIES", "TV_SHOW", "TV Series", "shows"} {
		normalized := NormalizeRow(map[string]interface{}{"content_type": alias, "type": "MOVIE"})
		if normalized["contentType"] != "SERIES" || normalized["isSeries"] != true {
			t.Fatalf("alias %q: %v", alias, normalized)
		}
		write := NormalizeContentWriteBody(map[string]interface{}{"contentType": alias})
		if write["content_type"] != "SERIES" || write["type"] != "SERIES" {
			t.Fatalf("write %q: %v", alias, write)
		}
	}
	movie := NormalizeRow(map[string]interface{}{"content_type": "MOVIE", "catalog_is_series": false})
	if movie["contentType"] != "MOVIE" {
		t.Fatal("movie misclassified")
	}
	mapped := NormalizeRow(map[string]interface{}{"content_type": "MOVIE", "catalog_is_series": true})
	if mapped["contentType"] != "SERIES" {
		t.Fatal("mapped series not classified")
	}
}

func TestSeriesBannerAliases(t *testing.T) {
	const banner = "https://cdn.example.com/banner.jpg"
	row := NormalizeRow(map[string]interface{}{"content_type": "SERIES", "banner_image_url": banner, "landscape_image_url": ""})
	for _, key := range []string{"bannerUrl", "landscapeImageUrl", "backdropUrl", "bannerImageUrl"} {
		if row[key] != banner {
			t.Fatalf("%s = %v", key, row[key])
		}
	}
	body := NormalizeContentWriteBody(map[string]interface{}{"bannerImageUrl": banner})
	NormalizeSeriesBanner(body)
	for _, key := range []string{"banner_image_url", "landscape_image_url", "backdrop_url"} {
		if body[key] != banner {
			t.Fatalf("%s = %v", key, body[key])
		}
	}
	body = NormalizeContentWriteBody(map[string]interface{}{"title": "Updated", "bannerUrl": "", "backdropUrl": nil})
	NormalizeSeriesBanner(body)
	for _, key := range []string{"banner_image_url", "landscape_image_url", "backdrop_url"} {
		if _, ok := body[key]; ok {
			t.Fatalf("blank update retained %s", key)
		}
	}
}

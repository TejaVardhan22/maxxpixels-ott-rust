package service

import (
	"context"
	"net/url"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const PlaybackSSAIPath = PlaybackMediaPath + "ssai/"
const playbackSSAIAudience = "maxxpixels:avod-ssai"

type playbackSSAITicket struct {
	VideoID         string `json:"videoId"`
	DurationSeconds int64  `json:"durationSeconds,omitempty"`
	jwt.RegisteredClaims
}

// ConfigureAVODSSAI enables the MediaTailor HLS playback configuration.
func (s *PlaybackDomainService) ConfigureAVODSSAI(prefix string) {
	s.ssaiPrefix = ""
	u, err := url.Parse(strings.TrimSpace(prefix))
	if err == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil &&
		u.RawQuery == "" && !u.ForceQuery && u.Fragment == "" && strings.Contains(u.Path, "/v1/master/") {
		s.ssaiPrefix = strings.TrimRight(u.String(), "/")
	}
}

func (s *PlaybackDomainService) stitchedPlaybackURL(ctx context.Context, raw, sessionID string, durationSeconds int64, lifetime time.Duration) string {
	if s.ssaiPrefix == "" || s.bunnyTokenKey == "" || s.adsService == nil {
		return ""
	}
	origin, err := url.Parse(s.mediaOrigin)
	if err != nil || origin.Scheme != "https" || origin.Hostname() == "" || origin.User != nil ||
		(origin.Path != "" && origin.Path != "/") || origin.RawQuery != "" || origin.Fragment != "" {
		return ""
	}
	target, err := url.Parse(raw)
	if err != nil || target.Scheme != "https" || !strings.EqualFold(target.Host, s.bunnyHost) || target.User != nil {
		return ""
	}
	video, asset, _ := strings.Cut(strings.TrimPrefix(target.Path, "/"), "/")
	if !bunnyVideoID.MatchString(video) || !validPlaybackAsset(asset) || !strings.HasSuffix(strings.ToLower(asset), ".m3u8") {
		return ""
	}
	if len(s.adsService.avodAdBreaks(ctx, durationSeconds)) == 0 {
		return ""
	}
	claims := playbackSSAITicket{
		VideoID: video, DurationSeconds: durationSeconds,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject: sessionID, Audience: jwt.ClaimStrings{playbackSSAIAudience},
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(lifetime)),
		},
	}
	ticket, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(s.bunnyTokenKey))
	if err != nil {
		return ""
	}
	return s.mediaOrigin + PlaybackSSAIPath + "play/" + ticket + (&url.URL{Path: "/" + asset}).EscapedPath()
}

func (s *PlaybackDomainService) parseSSAITicket(ticket string) (playbackSSAITicket, error) {
	var claims playbackSSAITicket
	if s.ssaiPrefix == "" || s.bunnyTokenKey == "" || len(ticket) > 1024 {
		return claims, NotFoundErr("AVOD stream not found")
	}
	parsed, err := jwt.ParseWithClaims(ticket, &claims, func(*jwt.Token) (interface{}, error) {
		return []byte(s.bunnyTokenKey), nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), jwt.WithAudience(playbackSSAIAudience), jwt.WithExpirationRequired())
	if err != nil || !parsed.Valid || !bunnyVideoID.MatchString(claims.VideoID) || !strings.HasPrefix(claims.Subject, "sess_") {
		return claims, NotFoundErr("AVOD stream not found")
	}
	return claims, nil
}

type SSAIPlayback struct {
	Manifest string
	Origin   string
	Bunny    string
}

func (s *PlaybackDomainService) SSAIPlaybackURLs(ticket, asset string) (SSAIPlayback, error) {
	var result SSAIPlayback
	if !validPlaybackAsset(asset) {
		return result, NotFoundErr("AVOD media not found")
	}
	claims, err := s.parseSSAITicket(ticket)
	if err != nil {
		return result, err
	}
	assetPath := (&url.URL{Path: "/" + asset}).EscapedPath()
	bunny := (&url.URL{Scheme: "https", Host: s.bunnyHost, Path: "/" + claims.VideoID + "/" + asset}).String()
	bunny, err = signBunnyPlayback(bunny, s.bunnyHost, s.bunnyTokenKey, claims.ExpiresAt.Time)
	if err != nil {
		return result, err
	}
	query := url.Values{"ads.ticket": {ticket}}
	return SSAIPlayback{
		Manifest: s.ssaiPrefix + "/" + ticket + assetPath + "?" + query.Encode(),
		Origin:   s.mediaOrigin + PlaybackSSAIPath + "origin/" + ticket + assetPath,
		Bunny:    bunny,
	}, nil
}

func (s *PlaybackDomainService) SSAIAdBreaks(ctx context.Context, ticket string) ([]SSAIAdBreak, error) {
	claims, err := s.parseSSAITicket(ticket)
	if err != nil {
		return nil, err
	}
	if s.adsService == nil {
		return nil, nil
	}
	return s.adsService.avodAdBreaks(ctx, claims.DurationSeconds), nil
}

func (s *PlaybackDomainService) SSAIAdDecisionURL() string {
	return s.mediaOrigin + PlaybackSSAIPath + "vast"
}

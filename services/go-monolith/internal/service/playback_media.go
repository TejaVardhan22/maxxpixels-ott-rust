package service

import (
	"context"
	"fmt"
	"net/url"
	"path"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const PlaybackMediaPath = "/api/v1/playback/media/"
const playbackMediaAudience = "maxxpixels:playback-media"

type playbackMediaTicket struct {
	VideoID      string `json:"videoId"`
	UserID       int64  `json:"userId"`
	AdminPreview bool   `json:"adminPreview,omitempty"`
	jwt.RegisteredClaims
}

func (s *PlaybackDomainService) protectedPlaybackURL(raw, sessionID string, userID int64, lifetime time.Duration, adminPreview bool) (string, error) {
	if raw == "" || s.bunnyHost == "" {
		return raw, nil
	}
	target, err := url.Parse(raw)
	if err != nil {
		return "", err
	}
	if !strings.EqualFold(target.Hostname(), s.bunnyHost) {
		return raw, nil
	}
	origin, originErr := url.Parse(s.mediaOrigin)
	if s.bunnyTokenKey == "" || originErr != nil || origin.Host == "" || origin.User != nil ||
		(origin.Scheme != "https" && origin.Scheme != "http") || origin.RawQuery != "" || origin.Fragment != "" || (origin.Path != "" && origin.Path != "/") {
		return "", fmt.Errorf("protected media delivery is not configured")
	}
	video, asset, _ := strings.Cut(strings.TrimPrefix(target.Path, "/"), "/")
	if target.Scheme != "https" || target.User != nil || target.Port() != "" || !bunnyVideoID.MatchString(video) || !validPlaybackAsset(asset) {
		return "", fmt.Errorf("invalid protected media URL")
	}
	claims := playbackMediaTicket{VideoID: video, UserID: userID, AdminPreview: adminPreview, RegisteredClaims: jwt.RegisteredClaims{
		Subject: sessionID, Audience: jwt.ClaimStrings{playbackMediaAudience}, ExpiresAt: jwt.NewNumericDate(time.Now().Add(lifetime)),
	}}
	ticket, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(s.bunnyTokenKey))
	if err != nil {
		return "", err
	}
	return s.mediaOrigin + PlaybackMediaPath + ticket + (&url.URL{Path: "/" + asset}).EscapedPath(), nil
}

func validPlaybackAsset(asset string) bool {
	return asset != "" && asset != "." && asset != ".." && len(asset) <= 512 &&
		!strings.HasPrefix(asset, "../") && !strings.HasPrefix(asset, "/") &&
		!strings.ContainsAny(asset, "\\%\x00\r\n") && path.Clean(asset) == asset
}

type PlaybackMediaAccess struct {
	Upstream  string
	SessionID string
	base      *url.URL
	scope     string
	proxy     string
}

// ManifestReference keeps every media reference within the authorized video directory.
func (a PlaybackMediaAccess) ManifestReference(ref *url.URL) string {
	resolved := a.base.ResolveReference(ref)
	if !strings.EqualFold(resolved.Host, a.base.Host) || resolved.Scheme != "https" || resolved.User != nil ||
		!strings.HasPrefix(resolved.Path, a.scope) {
		return ""
	}
	asset := strings.TrimPrefix(resolved.Path, a.scope)
	if !validPlaybackAsset(asset) {
		return ""
	}
	return a.proxy + (&url.URL{Path: "/" + asset}).EscapedPath()
}

func (s *PlaybackDomainService) PlaybackMedia(ctx context.Context, ticket, asset string) (PlaybackMediaAccess, error) {
	var result PlaybackMediaAccess
	if len(ticket) > 1024 || !validPlaybackAsset(asset) || s.bunnyTokenKey == "" || s.bunnyHost == "" {
		return result, NotFoundErr("Playback media not found")
	}
	claims := playbackMediaTicket{}
	parsed, err := jwt.ParseWithClaims(ticket, &claims, func(*jwt.Token) (interface{}, error) { return []byte(s.bunnyTokenKey), nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), jwt.WithAudience(playbackMediaAudience), jwt.WithExpirationRequired())
	if err != nil || !parsed.Valid || !bunnyVideoID.MatchString(claims.VideoID) || claims.UserID <= 0 || !strings.HasPrefix(claims.Subject, "sess_") {
		return result, NotFoundErr("Playback media not found")
	}
	allowed, err := s.repo.PlaybackMediaAllowed(ctx, claims.Subject, claims.UserID)
	if err != nil {
		return result, fmt.Errorf("check playback media session: %w", err)
	}
	if !allowed || (claims.AdminPreview && !s.repo.IsAdminUser(ctx, claims.UserID)) {
		return result, ForbiddenErr("Playback session has ended")
	}
	if !claims.AdminPreview {
		denial, err := s.repo.PlaybackEntitlementDenial(ctx, claims.Subject, claims.UserID)
		if err != nil {
			return result, fmt.Errorf("check playback entitlement: %w", err)
		}
		if denial != "" {
			return result, ForbiddenErr("Your playback access has expired")
		}
	}
	scope := "/" + claims.VideoID + "/"
	base := &url.URL{Scheme: "https", Host: s.bunnyHost, Path: scope + asset}
	upstream, err := signBunnyPlayback(base.String(), s.bunnyHost, s.bunnyTokenKey, time.Now().Add(time.Minute))
	if err != nil {
		return result, NewServiceErrorWithCause(502, "Unable to prepare playback media", err)
	}
	return PlaybackMediaAccess{Upstream: upstream, SessionID: claims.Subject, base: base, scope: scope,
		proxy: s.mediaOrigin + PlaybackMediaPath + ticket}, nil
}

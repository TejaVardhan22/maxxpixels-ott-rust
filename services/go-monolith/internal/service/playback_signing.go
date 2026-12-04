package service

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var bunnyVideoID = regexp.MustCompile(`^[a-fA-F0-9]{8}(-[a-fA-F0-9]{4}){3}-[a-fA-F0-9]{12}$`)

func signBunnyPlayback(raw, host, key string, expiry time.Time) (string, error) {
	if raw == "" || host == "" || key == "" {
		return raw, nil
	}
	target, err := url.Parse(raw)
	if err != nil {
		return "", err
	}
	if !strings.EqualFold(target.Hostname(), host) {
		return raw, nil
	}
	videoID, mediaPath, _ := strings.Cut(strings.TrimPrefix(target.Path, "/"), "/")
	if target.Scheme != "https" || target.User != nil || target.Port() != "" ||
		!bunnyVideoID.MatchString(videoID) || mediaPath == "" || path.Clean(target.Path) != target.Path {
		return "", fmt.Errorf("invalid Bunny video path")
	}

	scope := "/" + videoID + "/"
	expires := strconv.FormatInt(expiry.Unix(), 10)
	params := "token_ignore_params=true&token_path="
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte(scope + expires + params + scope))
	token := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	origin := target.Scheme + "://" + target.Host
	// Keep the asset path intact for Bunny Stream's pull zone. The same
	// directory-scoped signature is supported as a query token.
	query := url.Values{
		"token":               {"HS256-" + token},
		"expires":             {expires},
		"token_ignore_params": {"true"},
		"token_path":          {scope},
	}
	return origin + target.EscapedPath() + "?" + query.Encode(), nil
}

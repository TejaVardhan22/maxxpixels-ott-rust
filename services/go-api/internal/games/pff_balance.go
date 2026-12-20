package games

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	pffBalancePath = "/api/public/coins/balance"

	// PlayforFun allows 60 requests / 60s per tenant, shared with coins/grant.
	// Balance reads are capped at 40/min so recharge grants always have headroom.
	pffBalancePerMinute = 40
	pffBalanceCacheTTL  = 15 * time.Second
	pffBalanceTimeout   = 4 * time.Second
	pffRateLimitBackoff = 60 * time.Second

	balanceSourcePFF   = "playforfun"
	balanceSourceLocal = "local"
)

type pffBalanceEntry struct {
	balance   int64
	notFound  bool
	fetchedAt time.Time
}

type pffBalanceCache struct {
	mu           sync.Mutex
	entries      map[string]pffBalanceEntry
	blockedUntil time.Time
}

func (c *pffBalanceCache) get(userID string, now time.Time) (pffBalanceEntry, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.entries[userID]
	if !ok || now.Sub(e.fetchedAt) > pffBalanceCacheTTL {
		return pffBalanceEntry{}, false
	}
	return e, true
}

func (c *pffBalanceCache) put(userID string, e pffBalanceEntry) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.entries == nil {
		c.entries = make(map[string]pffBalanceEntry)
	}
	if len(c.entries) > 10000 {
		for k, v := range c.entries {
			if time.Since(v.fetchedAt) > pffBalanceCacheTTL {
				delete(c.entries, k)
			}
		}
	}
	c.entries[userID] = e
}

func (c *pffBalanceCache) blocked(now time.Time) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return now.Before(c.blockedUntil)
}

func (c *pffBalanceCache) block(until time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.blockedUntil = until
}

// errPFFPlayerNotFound means the player has never launched a PlayforFun game.
var errPFFPlayerNotFound = fmt.Errorf("player has not entered PlayforFun yet")

// fetchPFFBalance performs a read-only GET /api/public/coins/balance for one player.
func (s *Service) fetchPFFBalance(ctx context.Context, userID string) (int64, error) {
	reqCtx, cancel := context.WithTimeout(ctx, pffBalanceTimeout)
	defer cancel()
	endpoint := PlayForFunBaseURL + pffBalancePath + "?userId=" + url.QueryEscape(userID)
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, endpoint, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("x-pff-tenant", s.Config.PFFTenant)
	req.Header.Set("x-pff-secret", s.Config.PFFSecret)
	req.Header.Set("Accept", "application/json")

	client := *s.HTTP
	client.Timeout = pffBalanceTimeout
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := client.Do(req)
	if err != nil {
		return 0, fmt.Errorf("PlayforFun balance unreachable: %w", err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound:
		return 0, errPFFPlayerNotFound
	case http.StatusTooManyRequests:
		s.pffBalances.block(time.Now().Add(pffRateLimitBackoff))
		return 0, fmt.Errorf("PlayforFun balance rate limited (HTTP 429)")
	default:
		return 0, fmt.Errorf("PlayforFun balance rejected (HTTP %d)", resp.StatusCode)
	}

	var body struct {
		Success bool   `json:"success"`
		UserID  string `json:"userId"`
		Balance *int64 `json:"balance"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 16<<10)).Decode(&body); err != nil {
		return 0, fmt.Errorf("PlayforFun balance response unreadable")
	}
	if !body.Success || body.Balance == nil {
		return 0, fmt.Errorf("PlayforFun balance response missing balance")
	}
	if body.UserID != "" && body.UserID != userID {
		return 0, fmt.Errorf("PlayforFun balance returned a different player")
	}
	return *body.Balance, nil
}

// pffGrantUserID mirrors the user ID used in launch links and coin grants.
func pffGrantUserID(player *Player) string {
	if player == nil || player.GamerUID == nil {
		return ""
	}
	return strings.TrimSpace(*player.GamerUID)
}

// LivePFFBalance returns the player's live PlayforFun wallet balance.
// ok=false means the caller should fall back to the local ledger balance.
func (s *Service) LivePFFBalance(ctx context.Context, player *Player) (balance int64, notFound bool, fetchedAt time.Time, ok bool) {
	if s.Config.PFFTenant == "" || s.Config.PFFSecret == "" {
		return 0, false, time.Time{}, false
	}
	userID := pffGrantUserID(player)
	if userID == "" {
		return 0, false, time.Time{}, false
	}
	now := time.Now()
	if e, hit := s.pffBalances.get(userID, now); hit {
		return e.balance, e.notFound, e.fetchedAt, !e.notFound
	}
	if s.pffBalances.blocked(now) || !s.pffBalanceBudget.allow(now) {
		return 0, false, time.Time{}, false
	}

	v, err, _ := s.pffBalanceSync.Do(userID, func() (any, error) {
		bal, err := s.fetchPFFBalance(context.WithoutCancel(ctx), userID)
		if err == errPFFPlayerNotFound {
			e := pffBalanceEntry{notFound: true, fetchedAt: time.Now()}
			s.pffBalances.put(userID, e)
			return e, nil
		}
		if err != nil {
			return nil, err
		}
		e := pffBalanceEntry{balance: bal, fetchedAt: time.Now()}
		s.pffBalances.put(userID, e)
		return e, nil
	})
	if err != nil {
		slog.Warn("PFF balance read failed — showing local balance", "user", userID, "err", err)
		return 0, false, time.Time{}, false
	}
	e := v.(pffBalanceEntry)
	return e.balance, e.notFound, e.fetchedAt, !e.notFound
}

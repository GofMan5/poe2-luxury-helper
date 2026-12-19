// Package trade2 implements the official Path of Exile 2 Trade Web API client,
// header-driven adaptive rate limiter, and Live Search WebSocket consumer.
package trade2

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gofman5/poe2-luxury-helper/internal/domain"
)

type rateRule struct {
	MaxHits int
	Window  time.Duration
	Penalty time.Duration
}

type policyState struct {
	rulesByScope  map[string][]rateRule
	hits          []time.Time
	cooldownUntil time.Time
	lastHeaderMax int
	lastHeaderWin time.Duration
}

// RateLimiter enforces GGG's dynamic X-Rate-Limit-* headers per policy.
// It leaves a safety margin of 1 slot in short windows so the user's browser trade tabs
// sharing the same IP pool do not get unexpectedly rate-limited.
type RateLimiter struct {
	mu           sync.Mutex
	policies     map[string]*policyState
	safetyMargin int
	nowFn        func() time.Time
}

// NewRateLimiter creates an adaptive header-driven rate limiter.
func NewRateLimiter(safetyMargin int) *RateLimiter {
	if safetyMargin < 0 {
		safetyMargin = 0
	}
	return &RateLimiter{
		policies:     make(map[string]*policyState),
		safetyMargin: safetyMargin,
		nowFn:        time.Now,
	}
}

// Wait blocks until a request slot is allowed under policy or ctx is cancelled.
func (rl *RateLimiter) Wait(ctx context.Context, policy string) error {
	for {
		waitDur := rl.tryAcquire(policy)
		if waitDur <= 0 {
			return nil
		}
		timer := time.NewTimer(waitDur)
		select {
		case <-ctx.Done():
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			return ctx.Err()
		case <-timer.C:
		}
	}
}

func (rl *RateLimiter) tryAcquire(policy string) time.Duration {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := rl.nowFn()
	ps := rl.getOrCreate(policy)

	if now.Before(ps.cooldownUntil) {
		return ps.cooldownUntil.Sub(now)
	}

	// Prune timestamps older than the largest tracked window across all scopes.
	maxWin := 10 * time.Second
	for _, rules := range ps.rulesByScope {
		for _, r := range rules {
			if r.Window > maxWin {
				maxWin = r.Window
			}
		}
	}
	cutoff := now.Add(-maxWin)
	kept := ps.hits[:0]
	for _, t := range ps.hits {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	ps.hits = kept

	var longestWait time.Duration
	for _, rules := range ps.rulesByScope {
		for _, r := range rules {
			effectiveMax := r.MaxHits
			if effectiveMax > 2 && rl.safetyMargin > 0 {
				effectiveMax -= rl.safetyMargin
			}
			if effectiveMax < 1 {
				effectiveMax = 1
			}
			winStart := now.Add(-r.Window)
			count := 0
			var oldestInWin time.Time
			for _, t := range ps.hits {
				if t.After(winStart) {
					if oldestInWin.IsZero() {
						oldestInWin = t
					}
					count++
				}
			}
			if count >= effectiveMax && !oldestInWin.IsZero() {
				wait := oldestInWin.Add(r.Window).Sub(now) + 50*time.Millisecond
				if wait > longestWait {
					longestWait = wait
				}
			}
		}
	}

	if longestWait > 0 {
		return longestWait
	}
	ps.hits = append(ps.hits, now)
	return 0
}

// Observe updates limiter rules and cooldown state from GGG HTTP response headers.
func (rl *RateLimiter) Observe(fallbackPolicy string, statusCode int, h http.Header) {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := rl.nowFn()
	policy := strings.TrimSpace(h.Get("X-Rate-Limit-Policy"))
	if policy == "" {
		policy = fallbackPolicy
	}
	ps := rl.getOrCreate(policy)

	if statusCode == http.StatusTooManyRequests {
		retrySec := parseRetryAfter(h.Get("Retry-After"))
		if retrySec <= 0 {
			retrySec = 10
		}
		cd := now.Add(time.Duration(retrySec)*time.Second + 250*time.Millisecond)
		if cd.After(ps.cooldownUntil) {
			ps.cooldownUntil = cd
		}
	}

	// Track per-window deficit across scopes using max() so ip+account don't double-seed.
	windowDeficit := make(map[time.Duration]int)
	rulesList := strings.Split(h.Get("X-Rate-Limit-Rules"), ",")
	updatedScopes := make(map[string][]rateRule)

	for _, rawName := range rulesList {
		name := strings.ToLower(strings.TrimSpace(rawName))
		if name == "" {
			continue
		}
		headerName := "X-Rate-Limit-" + titleCaseRule(name)
		stateHeaderName := headerName + "-State"
		rules := ParseRuleHeader(h.Get(headerName))
		if len(rules) == 0 {
			continue
		}
		updatedScopes[name] = rules
		states := ParseRuleHeader(h.Get(stateHeaderName))

		for i, st := range states {
			if st.Penalty > 0 {
				cd := now.Add(st.Penalty + 250*time.Millisecond)
				if cd.After(ps.cooldownUntil) {
					ps.cooldownUntil = cd
				}
			}
			if i == 0 {
				ps.lastHeaderMax = rules[0].MaxHits
				ps.lastHeaderWin = rules[0].Window
			}
			if i < len(rules) {
				win := rules[i].Window
				local := countHitsInWindow(ps.hits, now.Add(-win))
				if deficit := st.MaxHits - local; deficit > windowDeficit[win] {
					windowDeficit[win] = deficit
				}
			}
		}
	}

	if len(updatedScopes) > 0 {
		ps.rulesByScope = updatedScopes
	}
	// Apply only the largest observed external hit deficit (e.g., from user's browser tabs).
	maxDeficit := 0
	for _, d := range windowDeficit {
		if d > maxDeficit {
			maxDeficit = d
		}
	}
	for range maxDeficit {
		ps.hits = append(ps.hits, now)
	}
}

// Statuses returns a snapshot of all tracked rate limit policies for overlay HUD display.
func (rl *RateLimiter) Statuses() []domain.RateLimitStatus {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := rl.nowFn()
	out := make([]domain.RateLimitStatus, 0, len(rl.policies))
	for name, ps := range rl.policies {
		maxH := ps.lastHeaderMax
		win := ps.lastHeaderWin
		if win <= 0 {
			for _, rules := range ps.rulesByScope {
				if len(rules) > 0 && rules[0].Window > 0 {
					maxH = rules[0].MaxHits
					win = rules[0].Window
					break
				}
			}
		}
		active := 0
		if win > 0 {
			active = countHitsInWindow(ps.hits, now.Add(-win))
		}
		out = append(out, domain.RateLimitStatus{
			Policy:        name,
			ActiveHits:    active,
			MaxHits:       maxH,
			Window:        win,
			CooldownUntil: ps.cooldownUntil,
			Throttled:     now.Before(ps.cooldownUntil),
		})
	}
	return out
}

func (rl *RateLimiter) getOrCreate(policy string) *policyState {
	ps, ok := rl.policies[policy]
	if !ok {
		ps = &policyState{
			rulesByScope: map[string][]rateRule{
				"default": {
					{MaxHits: 4, Window: 5 * time.Second, Penalty: 60 * time.Second},
					{MaxHits: 12, Window: 60 * time.Second, Penalty: 300 * time.Second},
				},
			},
		}
		rl.policies[policy] = ps
	}
	return ps
}

// ParseRuleHeader parses comma-separated "count:windowSec:penaltySec" tuples.
func ParseRuleHeader(val string) []rateRule {
	val = strings.TrimSpace(val)
	if val == "" {
		return nil
	}
	parts := strings.Split(val, ",")
	rules := make([]rateRule, 0, len(parts))
	for _, p := range parts {
		nums := strings.Split(strings.TrimSpace(p), ":")
		if len(nums) != 3 {
			continue
		}
		maxH, err1 := strconv.Atoi(strings.TrimSpace(nums[0]))
		winS, err2 := strconv.Atoi(strings.TrimSpace(nums[1]))
		penS, err3 := strconv.Atoi(strings.TrimSpace(nums[2]))
		if err1 != nil || err2 != nil || err3 != nil || maxH < 0 || winS <= 0 || penS < 0 {
			continue
		}
		rules = append(rules, rateRule{
			MaxHits: maxH,
			Window:  time.Duration(winS) * time.Second,
			Penalty: time.Duration(penS) * time.Second,
		})
	}
	return rules
}

func parseRetryAfter(val string) int {
	val = strings.TrimSpace(val)
	if val == "" {
		return 0
	}
	n, err := strconv.Atoi(val)
	if err != nil || n < 0 {
		return 0
	}
	return n
}

func titleCaseRule(s string) string {
	s = strings.ToLower(s)
	if s == "" {
		return ""
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func countHitsInWindow(hits []time.Time, start time.Time) int {
	n := 0
	for _, t := range hits {
		if t.After(start) {
			n++
		}
	}
	return n
}

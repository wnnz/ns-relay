package api

import (
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

type ipRateEntry struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

type ipRateLimiter struct {
	mu      sync.Mutex
	clients map[string]*ipRateEntry
	limit   rate.Limit
	burst   int
}

func newLoginRateLimiter() *ipRateLimiter {
	return &ipRateLimiter{
		clients: make(map[string]*ipRateEntry),
		limit:   rate.Every(6 * time.Second),
		burst:   10,
	}
}

func (l *ipRateLimiter) middleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ip := clientIP(r)
		if !l.allow(ip) {
			writeError(w, http.StatusTooManyRequests, "RATE_LIMITED", "认证请求过于频繁，请稍后再试")
			return
		}
		next(w, r)
	}
}

func (l *ipRateLimiter) allow(ip string) bool {
	now := time.Now()
	l.mu.Lock()
	defer l.mu.Unlock()

	if len(l.clients) >= 2048 {
		for k, v := range l.clients {
			if now.Sub(v.lastSeen) > 15*time.Minute {
				delete(l.clients, k)
			}
		}
	}
	entry, ok := l.clients[ip]
	if !ok {
		entry = &ipRateEntry{limiter: rate.NewLimiter(l.limit, l.burst)}
		l.clients[ip] = entry
	}
	entry.lastSeen = now
	return entry.limiter.Allow()
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil && host != "" {
		return host
	}
	if r.RemoteAddr != "" {
		return strings.TrimSpace(r.RemoteAddr)
	}
	return "unknown"
}

// sameOriginGuard blocks cross-site state-mutating requests (CSRF defense in depth alongside SameSite=Lax).
func sameOriginGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			next.ServeHTTP(w, r)
			return
		}

		secSite := strings.ToLower(strings.TrimSpace(r.Header.Get("Sec-Fetch-Site")))
		if secSite == "cross-site" {
			writeError(w, http.StatusForbidden, "CSRF_BLOCKED", "拒绝跨站修改请求")
			return
		}
		if secSite == "same-origin" || secSite == "none" {
			next.ServeHTTP(w, r)
			return
		}

		if origin := strings.TrimSpace(r.Header.Get("Origin")); origin != "" {
			u, err := url.Parse(origin)
			if err != nil || u.Host == "" || !matchesRequestHost(u.Host, r) {
				writeError(w, http.StatusForbidden, "CSRF_BLOCKED", "请求来源域名校验未通过")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func matchesRequestHost(originHost string, r *http.Request) bool {
	if strings.EqualFold(originHost, strings.TrimSpace(r.Host)) {
		return true
	}
	if fwd := strings.TrimSpace(r.Header.Get("X-Forwarded-Host")); fwd != "" {
		first, _, _ := strings.Cut(fwd, ",")
		if strings.EqualFold(originHost, strings.TrimSpace(first)) {
			return true
		}
	}
	return false
}

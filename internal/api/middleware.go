package api

import (
	"net"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"
)

// securityHeaders applies HSTS and browser hardening headers to every response.
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Strict-Transport-Security", "max-age=63072000; includeSubDomains")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "same-origin")
		h.Set("Permissions-Policy", "camera=(self), microphone=(), geolocation=()") // camera: live barcode scanning
		h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; "+
			"style-src 'self'; script-src 'self'; connect-src 'self'; frame-ancestors 'none'; base-uri 'self'")
		next.ServeHTTP(w, r)
	})
}

// noStore stops browsers, service workers and Cloudflare from caching API data.
func noStore(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Pragma", "no-cache")
		next.ServeHTTP(w, r)
	})
}

// cors allows only explicitly configured origins; same-origin needs nothing.
func cors(origins []string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			if origin != "" && slices.Contains(origins, origin) {
				h := w.Header()
				h.Set("Access-Control-Allow-Origin", origin)
				h.Set("Access-Control-Allow-Credentials", "true")
				h.Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE")
				h.Set("Access-Control-Allow-Headers", "Content-Type, X-RecipeBank")
				h.Add("Vary", "Origin")
				if r.Method == http.MethodOptions {
					w.WriteHeader(http.StatusNoContent)
					return
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

// csrfGuard requires a custom header on state-changing requests. Browsers
// cannot send custom headers cross-site without a CORS preflight, which the
// cors middleware only approves for configured origins.
func csrfGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
		default:
			if r.Header.Get("X-RecipeBank") != "1" {
				writeErr(w, http.StatusForbidden, "missing X-RecipeBank header")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// realIP rewrites RemoteAddr to the visitor's own address, so limits count each visitor and not the tunnel.
// Anyone who reaches RecipeBank directly can fake the headers that carry it (and so dodge the sign-in limit), so
// they are believed only from this same machine, where the built-in tunnel connects from, unless
// RECIPEBANK_TRUST_PROXY says a proxy elsewhere is the only way in.
func realIP(trust bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if trust || net.ParseIP(remoteHost(r)).IsLoopback() {
				if ip := clientIP(r); ip != "" {
					r.RemoteAddr = net.JoinHostPort(ip, "0")
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

func clientIP(r *http.Request) string {
	if ip := strings.TrimSpace(r.Header.Get("CF-Connecting-IP")); net.ParseIP(ip) != nil {
		return ip
	}
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		// The last one is what the nearest proxy saw; the ones before it are whatever the visitor sent.
		last := strings.TrimSpace(xff[strings.LastIndex(xff, ",")+1:])
		if net.ParseIP(last) != nil {
			return last
		}
	}
	if ip := strings.TrimSpace(r.Header.Get("X-Real-IP")); net.ParseIP(ip) != nil {
		return ip
	}
	return ""
}

func remoteHost(r *http.Request) string {
	h, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return h
}

// loginLimiter allows a fixed number of login attempts per IP per window.
type loginLimiter struct {
	mu       sync.Mutex
	attempts map[string][]time.Time
	max      int
	window   time.Duration
}

func newLoginLimiter() *loginLimiter {
	return &loginLimiter{attempts: map[string][]time.Time{}, max: 10, window: 5 * time.Minute}
}

func (l *loginLimiter) allow(ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	kept := l.attempts[ip][:0]
	for _, t := range l.attempts[ip] {
		if now.Sub(t) < l.window {
			kept = append(kept, t)
		}
	}
	if len(kept) >= l.max {
		l.attempts[ip] = kept
		return false
	}
	l.attempts[ip] = append(kept, now)
	if len(l.attempts) > 10000 { // bound memory under attack
		l.attempts = map[string][]time.Time{ip: l.attempts[ip]}
	}
	return true
}

// newRateLimiter allows max tries per address in windowSeconds.
func newRateLimiter(max, windowSeconds int) *loginLimiter {
	return &loginLimiter{attempts: map[string][]time.Time{}, max: max, window: time.Duration(windowSeconds) * time.Second}
}

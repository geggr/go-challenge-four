package httpx

import (
	"net"
	"net/http"
	"strings"

	"challenge-6/internal/limiter"
)

type Middleware struct {
	lim *limiter.Limiter
}

func NewMiddleware(l *limiter.Limiter) *Middleware {
	return &Middleware{lim: l}
}

func (m *Middleware) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := clientIP(r)
		token := strings.TrimSpace(r.Header.Get("API_KEY"))

		res, err := m.lim.Check(r.Context(), limiter.Input{IP: ip, Token: token})
		if err != nil {
			// Conservative behavior: fail closed.
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(limiter.ExceededBody))
			return
		}
		if !res.Allowed {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(limiter.ExceededBody))
			return
		}

		next.ServeHTTP(w, r)
	})
}

func clientIP(r *http.Request) string {
	// If behind a proxy, allow common forwarding headers.
	if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
		// First entry is the original client.
		parts := strings.Split(xff, ",")
		if len(parts) > 0 {
			ip := strings.TrimSpace(parts[0])
			if ip != "" {
				return ip
			}
		}
	}
	if xrip := strings.TrimSpace(r.Header.Get("X-Real-IP")); xrip != "" {
		return xrip
	}

	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil && host != "" {
		return host
	}
	return r.RemoteAddr
}

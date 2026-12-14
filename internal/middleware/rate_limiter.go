package middleware

import (
	"net"
	"net/http"
	"secureshare/internal/limiter"
)

type RateLimiterMiddleware struct {
	rl *limiter.RateLimiter
}

func NewRateLimiterMiddleware(rl *limiter.RateLimiter) *RateLimiterMiddleware {
	return &RateLimiterMiddleware{rl: rl}
}

func (m *RateLimiterMiddleware) Handle(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			ip = r.RemoteAddr
		}
		allow, err := m.rl.Allow(r.Context(), ip)
		if allow == true && err == nil {
			next.ServeHTTP(w, r)
		} else {
			http.Error(w, "", http.StatusTooManyRequests)
		}
	})
}

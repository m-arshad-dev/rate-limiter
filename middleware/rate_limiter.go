package middleware

import (
	"net"
	"net/http"
	"strings"

	limiter "github.com/m-arshad-dev/rate-limiter/ratelimiter"
)

func RateLimiterMiddleware(rl *limiter.RateLimiter) func(http.HandlerFunc) http.HandlerFunc {

	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			ip := getClientIp(r)

			if !rl.Allow(ip) {
				w.Header().Set("Retry-After", "1")
				http.Error(w, "too many requests", http.StatusTooManyRequests)
				return
			}
			next(w, r)

		}
	}

}

func getClientIp(r *http.Request) string {

	//in production check for hte X-forwarded for

	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		return strings.TrimSpace(parts[0])
	}

	ip, _, err := net.SplitHostPort(r.RemoteAddr)

	if err != nil {
		return r.RemoteAddr
	}
	return ip

}

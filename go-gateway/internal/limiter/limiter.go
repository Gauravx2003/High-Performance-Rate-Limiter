package limiter

import (
	"fmt"
	"net"
	"net/http"
	"sync"

	"github.com/Gauravx2003/go-gateway/internal/config"
)

type RateLimiter struct {
	sync.Mutex
	buckets map[string]int
	con     config.Config
}

func NewRateLimiter(con config.Config) *RateLimiter {
	return &RateLimiter{
		buckets: make(map[string]int),
		con:     con,
	}
}

func (l *RateLimiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			ip = r.RemoteAddr // Fallback if no port
		}

		r.Header.Add("X-Gateway-User-IP", ip)

		l.Lock()
		if _, exists := l.buckets[ip]; !exists {
			fmt.Printf("[RateLimiter] New IP detected: %q. Giving %d tokens.\n", ip, l.con.MaxTokens)
			l.buckets[ip] = l.con.MaxTokens
		}

		fmt.Printf("[RateLimiter] IP %q has %d tokens left.\n", ip, l.buckets[ip])

		if l.buckets[ip] > 0 {
			l.buckets[ip]--
			l.Unlock()

			next.ServeHTTP(w, r)
		} else {
			l.Unlock()
			http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
		}
	})
}

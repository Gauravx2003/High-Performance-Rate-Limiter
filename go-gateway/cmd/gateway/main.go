package main

import (
	"fmt"
	"net/http"

	"github.com/Gauravx2003/go-gateway/internal/config"
	"github.com/Gauravx2003/go-gateway/internal/limiter"
	"github.com/Gauravx2003/go-gateway/internal/proxy"
)

func main() {
	con := config.LoadConfig()

	lb := proxy.NewLoadBalancer(con.Targets)
	
	// Start health checks in the background
	go lb.HealthCheck()

	rateLimiter := limiter.NewRateLimiter(con)

	mainHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := lb.GetNextProxy()
		if p != nil {
			p.ServeHTTP(w, r)
		} else {
			http.Error(w, "Service Unavailable", http.StatusServiceUnavailable)
		}
	})

	finalHandler := rateLimiter.Middleware(mainHandler)

	fmt.Printf("Gateway running on %s balancing between %d targets\n", con.Port, lb.ProxyCount())
	http.ListenAndServe(con.Port, finalHandler)
}

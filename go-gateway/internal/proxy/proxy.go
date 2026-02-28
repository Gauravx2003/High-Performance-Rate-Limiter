package proxy

import (
	"fmt"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync"
	"time"
)

type Backend struct {
	URL          *url.URL
	Alive        bool
	mux          sync.RWMutex
	ReverseProxy *httputil.ReverseProxy
}

func (b *Backend) SetAlive(alive bool) {
	b.mux.Lock()
	b.Alive = alive
	b.mux.Unlock()
}

func (b *Backend) IsAlive() bool {
	b.mux.RLock()
	alive := b.Alive
	b.mux.RUnlock()
	return alive
}

type LoadBalancer struct {
	sync.Mutex
	index    int
	backends []*Backend
}

func NewLoadBalancer(targets []string) *LoadBalancer {
	lb := &LoadBalancer{}
	for _, targetStr := range targets {
		targetURL, _ := url.Parse(targetStr)
		proxy := httputil.NewSingleHostReverseProxy(targetURL)

		originalDirector := proxy.Director
		proxy.Director = func(req *http.Request) {
			originalDirector(req)
			req.Host = targetURL.Host
		}

		backend := &Backend{
			URL:          targetURL,
			Alive:        true, // Assume alive initially
			ReverseProxy: proxy,
		}
		lb.backends = append(lb.backends, backend)
	}
	return lb
}

func (lb *LoadBalancer) GetNextProxy() *httputil.ReverseProxy {
	lb.Lock()
	defer lb.Unlock()

	for i := 0; i < len(lb.backends); i++ {
		idx := (lb.index + i) % len(lb.backends)
		if lb.backends[idx].IsAlive() {
			lb.index = (idx + 1) % len(lb.backends)
			return lb.backends[idx].ReverseProxy
		}
	}
	return nil
}

func (lb *LoadBalancer) HealthCheck() {
	for {
		for _, b := range lb.backends {
			timeout := 2 * time.Second
			conn, err := net.DialTimeout("tcp", b.URL.Host, timeout)
			
			if err != nil {
				fmt.Printf("Backend %s is DOWN\n", b.URL.Host)
				b.SetAlive(false)
			} else {
				conn.Close()
				b.SetAlive(true)
			}
		}
		time.Sleep(10 * time.Second)
	}
}

func (lb *LoadBalancer) ProxyCount() int {
	return len(lb.backends)
}

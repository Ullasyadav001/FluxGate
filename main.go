package main

import (
"context"
"log"
"net/http"
"net/http/httputil"
"net/url"
"sync"
"sync/atomic"
"time"
)

type Backend struct {
URL         *url.URL
Proxy       *httputil.ReverseProxy
Failures    atomic.Int32
CircuitOpen atomic.Bool
OpenUntil   atomic.Int64
}

type Gateway struct {
backends  []*Backend
counter   atomic.Uint64
limiter   *RateLimiter
mu        sync.RWMutex
apiKeys   map[string]bool
rateLimit int
}

func NewGateway(targets []string, limiter *RateLimiter) *Gateway {
gw := &Gateway{
limiter:   limiter,
apiKeys:   map[string]bool{"test-key-123": true},
rateLimit: 10,
}

for _, rawURL := range targets {
parsed, _ := url.Parse(rawURL)
backend := &Backend{URL: parsed}

proxy := httputil.NewSingleHostReverseProxy(parsed)
proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
fails := backend.Failures.Add(1)
if fails >= 5 {
backend.CircuitOpen.Store(true)
backend.OpenUntil.Store(time.Now().Add(15 * time.Second).Unix())
log.Printf("[CIRCUIT OPEN] %s tripped after 5 failures", backend.URL)
}
http.Error(w, "Bad Gateway", http.StatusBadGateway)
}

backend.Proxy = proxy
gw.backends = append(gw.backends, backend)
}

return gw
}

func (gw *Gateway) getNextHealthyBackend() *Backend {
n := uint64(len(gw.backends))
now := time.Now().Unix()

for i := uint64(0); i < n; i++ {
idx := gw.counter.Add(1) % n
b := gw.backends[idx]

if b.CircuitOpen.Load() {
if now > b.OpenUntil.Load() {
b.CircuitOpen.Store(false)
b.Failures.Store(0)
log.Printf("[CIRCUIT CLOSED] %s recovered", b.URL)
} else {
continue
}
}
return b
}
return nil
}

func (gw *Gateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
apiKey := r.Header.Get("X-API-Key")
gw.mu.RLock()
valid := gw.apiKeys[apiKey]
limit := gw.rateLimit
gw.mu.RUnlock()

if apiKey == "" || !valid {
http.Error(w, "401 Unauthorized", http.StatusUnauthorized)
return
}

allowed, err := gw.limiter.Allow(context.Background(), apiKey, limit)
if err != nil {
http.Error(w, "500 Rate Limiter Error", http.StatusInternalServerError)
return
}
if !allowed {
http.Error(w, "429 Too Many Requests", http.StatusTooManyRequests)
return
}

backend := gw.getNextHealthyBackend()
if backend == nil {
http.Error(w, "503 Service Unavailable", http.StatusServiceUnavailable)
return
}

backend.Proxy.ServeHTTP(w, r)
}

func main() {
limiter := NewRateLimiter("localhost:6379")
targets := []string{
"http://localhost:8081",
"http://localhost:8082",
}

gw := NewGateway(targets, limiter)
	gw.StartFirebaseSync("serviceAccountKey.json")

log.Println("FluxGate Reverse Proxy running on http://localhost:8000")
if err := http.ListenAndServe(":8000", gw); err != nil {
log.Fatal(err)
}
}

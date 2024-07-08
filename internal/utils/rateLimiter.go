package utils

import (
	"fmt"
	"golang.org/x/time/rate"
	"net/http"
	"sync"
	"time"
)

var (
	ipRateLimiters = make(map[string]*rate.Limiter)
	ipMutex        sync.Mutex
)

func getIPRateLimiter(ip string) *rate.Limiter {
	ipMutex.Lock()
	defer ipMutex.Unlock()

	limiter, exists := ipRateLimiters[ip]
	if !exists {
		limiter = rate.NewLimiter(2, 6)
		ipRateLimiters[ip] = limiter
		go cleanupRateLimiter(ip)
	}
	return limiter
}

func cleanupRateLimiter(ip string) {
	time.Sleep(time.Minute * 10)
	ipMutex.Lock()
	defer ipMutex.Unlock()
	delete(ipRateLimiters, ip)
}

func RateLimiter(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := r.RemoteAddr
		limiter := getIPRateLimiter(ip)

		if !limiter.Allow() {
			http.Redirect(w, r, fmt.Sprintf("/error?code=429&message=%s", "Too Many Requests"), http.StatusSeeOther)
			return
		}
		next.ServeHTTP(w, r)
	})
}

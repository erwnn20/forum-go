package utils

import (
	"fmt"
	"golang.org/x/time/rate"
	"net/http"
	"sync"
	"time"
)

// Map to store rate limiters for each IP address
var (
	ipRateLimiters = make(map[string]*rate.Limiter)
	ipMutex        sync.Mutex
)

// getIPRateLimiter retrieves or creates a rate limiter for the given IP address
func getIPRateLimiter(ip string) *rate.Limiter {
	ipMutex.Lock()
	defer ipMutex.Unlock()

	limiter, exists := ipRateLimiters[ip]
	if !exists {
		limiter = rate.NewLimiter(4, 10) // Allow 4 requests per second with a burst limit of 10
		ipRateLimiters[ip] = limiter
		go cleanupRateLimiter(ip)
	}
	return limiter
}

// cleanupRateLimiter removes the rate limiter associated with the IP address after 10 minutes
func cleanupRateLimiter(ip string) {
	time.Sleep(time.Minute * 10)
	ipMutex.Lock()
	defer ipMutex.Unlock()
	delete(ipRateLimiters, ip)
}

// RateLimiter is a middleware that limits the request rate per IP address
func RateLimiter(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := r.RemoteAddr
		limiter := getIPRateLimiter(ip)

		// Check if the request is allowed by the rate limiter
		if !limiter.Allow() {
			http.Redirect(w, r, fmt.Sprintf("/error?code=429&message=%s", "Too Many Requests"), http.StatusSeeOther)
			return
		}
		next.ServeHTTP(w, r)
	})
}

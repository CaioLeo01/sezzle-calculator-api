package httpapi

import (
	"math"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	defaultRateRefillPerSecond = 0.5
	defaultRateBurst           = 10.0
	maxRateLimitClients        = 10000
	rateLimitInactiveAfter     = 10 * time.Minute
	rateLimitCleanupInterval   = time.Minute
)

type rateLimitBucket struct {
	tokens     float64
	lastRefill time.Time
	lastSeen   time.Time
}

type ipRateLimiter struct {
	mu              sync.Mutex
	clients         map[string]*rateLimitBucket
	refillPerSecond float64
	burst           float64
	maxClients      int
	inactiveAfter   time.Duration
	cleanupInterval time.Duration
	lastCleanup     time.Time
}

func newIPRateLimiter(refillPerSecond, burst float64, maxClients int, inactiveAfter, cleanupInterval time.Duration) *ipRateLimiter {
	return &ipRateLimiter{
		clients:         make(map[string]*rateLimitBucket),
		refillPerSecond: refillPerSecond,
		burst:           burst,
		maxClients:      maxClients,
		inactiveAfter:   inactiveAfter,
		cleanupInterval: cleanupInterval,
	}
}

func (limiter *ipRateLimiter) allow(client string) (bool, time.Duration) {
	return limiter.allowAt(client, time.Now())
}

func (limiter *ipRateLimiter) allowAt(client string, now time.Time) (bool, time.Duration) {
	if client == "" {
		client = "unknown"
	}

	limiter.mu.Lock()
	defer limiter.mu.Unlock()

	if limiter.lastCleanup.IsZero() || now.Sub(limiter.lastCleanup) >= limiter.cleanupInterval {
		for address, bucket := range limiter.clients {
			if now.Sub(bucket.lastSeen) >= limiter.inactiveAfter {
				delete(limiter.clients, address)
			}
		}
		limiter.lastCleanup = now
	}

	bucket, exists := limiter.clients[client]
	if !exists {
		if len(limiter.clients) >= limiter.maxClients {
			return false, time.Second
		}
		bucket = &rateLimitBucket{tokens: limiter.burst, lastRefill: now, lastSeen: now}
		limiter.clients[client] = bucket
	}

	if elapsed := now.Sub(bucket.lastRefill).Seconds(); elapsed > 0 {
		bucket.tokens = math.Min(limiter.burst, bucket.tokens+elapsed*limiter.refillPerSecond)
		bucket.lastRefill = now
	}
	bucket.lastSeen = now
	if bucket.tokens < 1 {
		wait := time.Duration(math.Ceil((1 - bucket.tokens) / limiter.refillPerSecond * float64(time.Second)))
		if wait < time.Second {
			wait = time.Second
		}
		return false, wait
	}
	bucket.tokens--
	return true, 0
}

func rateLimitAPI(next http.Handler, limiter *ipRateLimiter) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/api/") {
			next.ServeHTTP(w, r)
			return
		}

		client := r.RemoteAddr
		if host, _, err := net.SplitHostPort(client); err == nil {
			client = host
		}
		allowed, retryAfter := limiter.allow(client)
		if !allowed {
			seconds := int(math.Ceil(retryAfter.Seconds()))
			if seconds < 1 {
				seconds = 1
			}
			w.Header().Set("Retry-After", strconv.Itoa(seconds))
			writeError(w, http.StatusTooManyRequests, "rate_limited", "Too many requests; try again later")
			return
		}
		next.ServeHTTP(w, r)
	})
}

package httpapi

import (
	"sync"
	"testing"
	"time"
)

func TestIPRateLimiterUsesIndependentTokenBuckets(t *testing.T) {
	now := time.Date(2026, time.December, 31, 0, 0, 0, 0, time.UTC)
	limiter := newIPRateLimiter(1, 1, 10, time.Minute, time.Minute)

	if allowed, _ := limiter.allowAt("203.0.113.1", now); !allowed {
		t.Fatal("first request should be allowed")
	}
	if allowed, retry := limiter.allowAt("203.0.113.1", now); allowed || retry <= 0 {
		t.Fatalf("second immediate request = %v, retry = %v; expected limited", allowed, retry)
	}
	if allowed, _ := limiter.allowAt("203.0.113.2", now); !allowed {
		t.Fatal("a different client should have an independent bucket")
	}
	if allowed, _ := limiter.allowAt("203.0.113.1", now.Add(time.Second)); !allowed {
		t.Fatal("bucket should refill after one second")
	}
}

func TestIPRateLimiterBoundsAndCleansInactiveClients(t *testing.T) {
	now := time.Date(2026, time.December, 31, 0, 0, 0, 0, time.UTC)
	limiter := newIPRateLimiter(1, 1, 1, 5*time.Second, time.Second)

	if allowed, _ := limiter.allowAt("203.0.113.1", now); !allowed {
		t.Fatal("first client should be allowed")
	}
	if allowed, _ := limiter.allowAt("203.0.113.2", now); allowed {
		t.Fatal("new clients should be rejected when state is at capacity")
	}
	if allowed, _ := limiter.allowAt("203.0.113.2", now.Add(5*time.Second)); !allowed {
		t.Fatal("inactive client should be pruned so a new client can be tracked")
	}
	if got := len(limiter.clients); got != 1 {
		t.Fatalf("tracked clients = %d, want 1", got)
	}
}

func TestIPRateLimiterAllowsAtMostBurstForConcurrentRequests(t *testing.T) {
	const workers = 100
	now := time.Date(2026, time.December, 31, 0, 0, 0, 0, time.UTC)
	limiter := newIPRateLimiter(1, 1, workers, time.Minute, time.Minute)
	start := make(chan struct{})
	allowed := make(chan bool, workers)
	var group sync.WaitGroup
	group.Add(workers)
	for range workers {
		go func() {
			defer group.Done()
			<-start
			ok, _ := limiter.allowAt("203.0.113.9", now)
			allowed <- ok
		}()
	}
	close(start)
	group.Wait()
	close(allowed)

	count := 0
	for ok := range allowed {
		if ok {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("allowed concurrent requests = %d, want 1", count)
	}
}

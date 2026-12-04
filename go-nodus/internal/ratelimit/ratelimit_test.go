package ratelimit

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func newTestLimiter(limit int, period time.Duration) (*Limiter, *time.Time) {
	clock := time.Date(2026, 11, 14, 0, 0, 0, 0, time.UTC)
	limiter := New(limit, period)
	limiter.now = func() time.Time { return clock }

	return limiter, &clock
}

func TestAttempt(t *testing.T) {
	limiter, clock := newTestLimiter(2, time.Minute)

	if !limiter.Attempt("a") || !limiter.Attempt("a") {
		t.Fatal("two attempts of two must pass")
	}

	if limiter.Attempt("a") {
		t.Fatal("the third attempt must be refused")
	}

	if !limiter.Attempt("b") {
		t.Fatal("keys must be counted apart")
	}

	*clock = clock.Add(time.Minute)
	if !limiter.Attempt("a") {
		t.Fatal("a new window must allow again")
	}

	limiter.Attempt("a")
	limiter.Reset("a")
	if !limiter.Attempt("a") {
		t.Fatal("reset must allow again")
	}
}

// Refund gives back one attempt only, never more than were counted.
func TestRefund(t *testing.T) {
	limiter, _ := newTestLimiter(2, time.Minute)

	limiter.Attempt("a")
	limiter.Attempt("a")
	limiter.Refund("a")
	if !limiter.Attempt("a") {
		t.Fatal("a refunded attempt must allow one more")
	}

	if limiter.Attempt("a") {
		t.Fatal("refund must give back one attempt, not reset the count")
	}

	limiter.Refund("b")
	limiter.Refund("b")
	if _, ok := limiter.windows["b"]; ok {
		t.Fatal("refunding an unknown key must not add it")
	}

	limiter.Attempt("c")
	limiter.Refund("c")
	limiter.Refund("c")
	if !limiter.Attempt("c") || !limiter.Attempt("c") || limiter.Attempt("c") {
		t.Fatal("extra refunds must not raise the limit")
	}
}

// Many attempts at the same moment: exactly `limit` of them pass.
func TestAttemptIsAtomic(t *testing.T) {
	limiter := New(5, time.Minute)

	var allowed atomic.Int32
	var group sync.WaitGroup
	for range 100 {
		group.Add(1)
		go func() {
			defer group.Done()
			if limiter.Attempt("same-email") {
				allowed.Add(1)
			}
		}()
	}
	group.Wait()

	if allowed.Load() != 5 {
		t.Fatalf("allowed = %d, want 5", allowed.Load())
	}
}

// Expired windows stay until a sweep is due: attempts in between do not scan the map.
func TestSweepOncePerPeriod(t *testing.T) {
	limiter, clock := newTestLimiter(1, time.Minute)

	for i := range 1000 {
		limiter.Attempt(fmt.Sprintf("old-%d", i))
	}

	*clock = clock.Add(30 * time.Second)
	limiter.Attempt("halfway")
	if len(limiter.windows) != 1001 {
		t.Fatalf("keys = %d, want no sweep before the period ends", len(limiter.windows))
	}

	*clock = clock.Add(31 * time.Second)
	limiter.Attempt("after")
	if len(limiter.windows) != 2 {
		t.Fatalf("keys = %d, want the 1000 expired windows dropped", len(limiter.windows))
	}
}

// A crowded map is swept early, but at most once per sweepGap.
func TestSweepWhenCrowded(t *testing.T) {
	limiter, clock := newTestLimiter(1, time.Hour)

	for i := range maxKeysBeforeSweep {
		limiter.Attempt(fmt.Sprintf("key-%d", i))
	}

	// Every window has expired, but the last sweep was too recent: the map is left alone.
	*clock = clock.Add(time.Hour + sweepGap)
	limiter.lastSweep = clock.Add(-sweepGap / 2)
	limiter.Attempt("too-soon")
	if len(limiter.windows) != maxKeysBeforeSweep+1 {
		t.Fatalf("keys = %d, want no sweep within sweepGap", len(limiter.windows))
	}

	// Only the two fresh windows ("too-soon" and "new") are left.
	limiter.lastSweep = clock.Add(-sweepGap)
	limiter.Attempt("new")
	if len(limiter.windows) != 2 {
		t.Fatalf("keys = %d, want the crowded map swept", len(limiter.windows))
	}
}

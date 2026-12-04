// Package ratelimit counts attempts per key in a fixed time window, in memory.
// Enough for one API instance; move to a shared store when the API runs on several.
package ratelimit

import (
	"sync"
	"time"
)

// Past this many keys, expired windows are dropped sooner than once per period, but never more than once per
// sweepGap, so a flood of new keys cannot make every attempt scan the whole map.
const (
	maxKeysBeforeSweep = 10_000
	sweepGap           = time.Second
)

type window struct {
	count   int
	startAt time.Time
}

type Limiter struct {
	limit     int
	period    time.Duration
	now       func() time.Time
	mutex     sync.Mutex
	windows   map[string]window
	lastSweep time.Time
}

// New allows `limit` attempts per key in each `period`.
func New(limit int, period time.Duration) *Limiter {
	return &Limiter{limit: limit, period: period, now: time.Now, windows: map[string]window{}}
}

// Attempt counts one attempt for key and reports whether it is still within the limit. Counting and checking happen
// under one lock, so concurrent attempts cannot all pass a check made before any of them was counted.
func (limiter *Limiter) Attempt(key string) bool {
	limiter.mutex.Lock()
	defer limiter.mutex.Unlock()

	now := limiter.now()
	limiter.sweepIfDue(now)

	current, ok := limiter.windows[key]
	if !ok || now.Sub(current.startAt) >= limiter.period {
		current = window{startAt: now}
	}

	current.count++
	limiter.windows[key] = current

	return current.count <= limiter.limit
}

// Reset forgets the attempts of key, for instance after a successful login.
func (limiter *Limiter) Reset(key string) {
	limiter.mutex.Lock()
	defer limiter.mutex.Unlock()

	delete(limiter.windows, key)
}

// Refund gives back one attempt of key, so only failures count; unlike Reset, the other attempts are kept.
func (limiter *Limiter) Refund(key string) {
	limiter.mutex.Lock()
	defer limiter.mutex.Unlock()

	current, ok := limiter.windows[key]
	if !ok {
		return
	}

	current.count--
	if current.count <= 0 {
		delete(limiter.windows, key)
		return
	}

	limiter.windows[key] = current
}

// sweepIfDue drops expired windows once per period (or sooner when the map is large), not on every attempt.
func (limiter *Limiter) sweepIfDue(now time.Time) {
	sinceLastSweep := now.Sub(limiter.lastSweep)
	isDue := sinceLastSweep >= limiter.period
	isCrowded := len(limiter.windows) >= maxKeysBeforeSweep && sinceLastSweep >= sweepGap

	if !isDue && !isCrowded {
		return
	}

	limiter.lastSweep = now

	for key, current := range limiter.windows {
		if now.Sub(current.startAt) >= limiter.period {
			delete(limiter.windows, key)
		}
	}
}

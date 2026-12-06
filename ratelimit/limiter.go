// Package ratelimit provides an in-memory, per-key attempt limiter.
//
// Each key gets a bucket holding up to max attempts. The bucket's window starts
// at the first attempt and empties once window has elapsed since then. Reset
// clears a key's bucket immediately, e.g. after a successful login.
//
// State lives in process memory, so limits do not apply across multiple
// server instances or survive a restart.
package ratelimit

import (
	"math"
	"sync"
	"time"

	"github.com/binary141/rest-template/logger"
)

type bucket struct {
	count       int
	windowStart time.Time
}

// Limiter counts attempts per key. Use New to create one.
type Limiter struct {
	mu      sync.Mutex
	max     int
	window  time.Duration
	buckets map[string]*bucket
	now     func() time.Time
}

// New returns a Limiter allowing max attempts per key in each window.
// Expired buckets are swept in the background every window.
func New(max int, window time.Duration) *Limiter {
	l := &Limiter{
		max:     max,
		window:  window,
		buckets: make(map[string]*bucket),
		now:     time.Now,
	}
	go l.sweep()
	return l
}

// Allow records an attempt for key. It returns false, along with how long until
// the key may try again, if the bucket is already full.
func (l *Limiter) Allow(key string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	b, ok := l.buckets[key]
	if !ok || now.Sub(b.windowStart) >= l.window {
		b = &bucket{windowStart: now}
		l.buckets[key] = b
	}

	if b.count >= l.max {
		retryAfter := b.windowStart.Add(l.window).Sub(now)
		return false, retryAfter
	}

	b.count++
	return true, 0
}

// Reset clears the bucket for key.
func (l *Limiter) Reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.buckets, key)
}

// RetryAfterSeconds rounds a duration up to whole seconds, for a Retry-After header.
func RetryAfterSeconds(d time.Duration) int {
	return int(math.Ceil(d.Seconds()))
}

// sweep runs for the life of the process. It runs outside the HTTP recovery middleware,
// so each pass is guarded by sweepExpired.
func (l *Limiter) sweep() {
	ticker := time.NewTicker(l.window)
	defer ticker.Stop()
	for range ticker.C {
		l.sweepExpired()
	}
}

// sweepExpired deletes expired buckets. A panic is logged and dropped, so one bad pass
// does not stop later passes or crash the process.
func (l *Limiter) sweepExpired() {
	defer func() {
		if r := recover(); r != nil {
			logger.Errorf("ratelimit sweep panicked: %v", r)
		}
	}()

	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	for key, b := range l.buckets {
		if now.Sub(b.windowStart) >= l.window {
			delete(l.buckets, key)
		}
	}
}

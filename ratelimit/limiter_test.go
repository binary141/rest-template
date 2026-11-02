package ratelimit

import (
	"testing"
	"time"
)

func newTestLimiter(max int, window time.Duration, clock *time.Time) *Limiter {
	l := New(max, window)
	l.now = func() time.Time { return *clock }
	return l
}

func TestAllowsMaxAttemptsThenBlocks(t *testing.T) {
	now := time.Now()
	l := newTestLimiter(10, 5*time.Minute, &now)

	for i := 0; i < 10; i++ {
		if ok, _ := l.Allow("1.2.3.4"); !ok {
			t.Fatalf("attempt %d blocked, want allowed", i+1)
		}
	}
	ok, retry := l.Allow("1.2.3.4")
	if ok {
		t.Fatal("11th attempt allowed, want blocked")
	}
	if retry <= 0 || retry > 5*time.Minute {
		t.Fatalf("retryAfter = %v, want within (0, 5m]", retry)
	}
}

func TestWindowStartsAtFirstAttemptNotLastAttempt(t *testing.T) {
	now := time.Now()
	l := newTestLimiter(2, 5*time.Minute, &now)

	l.Allow("ip")
	now = now.Add(4 * time.Minute)
	l.Allow("ip") // full now; window still anchored at the first attempt
	if ok, _ := l.Allow("ip"); ok {
		t.Fatal("third attempt allowed inside window")
	}

	now = now.Add(1 * time.Minute) // 5 minutes after the first attempt
	if ok, _ := l.Allow("ip"); !ok {
		t.Fatal("attempt blocked after window expired")
	}
}

func TestResetClearsBucket(t *testing.T) {
	now := time.Now()
	l := newTestLimiter(1, 5*time.Minute, &now)

	l.Allow("ip")
	if ok, _ := l.Allow("ip"); ok {
		t.Fatal("second attempt allowed, want blocked")
	}
	l.Reset("ip")
	if ok, _ := l.Allow("ip"); !ok {
		t.Fatal("attempt blocked after reset")
	}
}

func TestKeysAreIndependent(t *testing.T) {
	now := time.Now()
	l := newTestLimiter(1, 5*time.Minute, &now)

	l.Allow("a")
	if ok, _ := l.Allow("a"); ok {
		t.Fatal("a blocked twice")
	}
	if ok, _ := l.Allow("b"); !ok {
		t.Fatal("b blocked by a's bucket")
	}
}

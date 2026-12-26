// Package ratelimit is the in-process fixed-window limiter shared by the
// features that send email or read other sites.
package ratelimit

import (
	"sync"
	"time"
)

// Limiter is an in-process fixed-window counter per key. One process serves
// Familista, so no shared store is needed; limits reset on restart.
type Limiter struct {
	mu     sync.Mutex
	max    int
	window time.Duration
	hits   map[string]window
	sweep  time.Time
}

type window struct {
	count int
	reset time.Time
}

// New builds a limiter allowing max hits per key every per.
func New(max int, per time.Duration) *Limiter {
	return &Limiter{max: max, window: per, hits: map[string]window{}}
}

// Allow records one hit for key at now and reports whether it is within the
// limit; when not, it also returns how long until the window resets.
func (l *Limiter) Allow(key string, now time.Time) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if now.After(l.sweep) {
		for k, w := range l.hits {
			if !now.Before(w.reset) {
				delete(l.hits, k)
			}
		}
		l.sweep = now.Add(l.window)
	}
	w, ok := l.hits[key]
	if !ok || !now.Before(w.reset) {
		w = window{reset: now.Add(l.window)}
	}
	if w.count >= l.max {
		return false, w.reset.Sub(now)
	}
	w.count++
	l.hits[key] = w
	return true, 0
}

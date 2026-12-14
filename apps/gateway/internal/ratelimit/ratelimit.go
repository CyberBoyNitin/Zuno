// Package ratelimit implements Redis-backed fixed-window limits with an
// in-process fallback so the gateway keeps serving when Redis is down.
package ratelimit

import (
	"context"
	"strconv"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

type Limiter struct {
	rdb       *redis.Client
	mu        sync.Mutex
	window    map[string][]time.Time
	calls     int
	maxWindow time.Duration
}

func New(rdb *redis.Client) *Limiter {
	return &Limiter{rdb: rdb, window: map[string][]time.Time{}, maxWindow: time.Minute}
}

// Allow reports whether key may proceed under limit requests per minute.
func (l *Limiter) Allow(ctx context.Context, key string, limitPerMin int) bool {
	return l.AllowWindow(ctx, key, limitPerMin, time.Minute)
}

// AllowWindow reports whether key may proceed under limit requests per
// window. It is used for low-volume public actions such as signup, where a
// per-minute limit would still allow too many accounts per hour.
func (l *Limiter) AllowWindow(ctx context.Context, key string, limit int, window time.Duration) bool {
	if limit <= 0 {
		return true
	}
	if window < time.Second {
		window = time.Second
	}
	if l.rdb != nil {
		bucket := time.Now().Unix() / int64(window.Seconds())
		redisKey := "rlw:" + key + ":" + strconv.FormatInt(bucket, 10)
		n, err := l.rdb.Incr(ctx, redisKey).Result()
		if err == nil {
			if n == 1 {
				_ = l.rdb.Expire(ctx, redisKey, window).Err()
			}
			return n <= int64(limit)
		}
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	if window > l.maxWindow {
		l.maxWindow = window
	}
	l.calls++
	// Periodically drop idle keys so a public endpoint cannot grow the
	// fallback map without bound as unique IPs arrive.
	if l.calls%1024 == 0 {
		cutoff := now.Add(-l.maxWindow)
		for k, times := range l.window {
			if len(times) == 0 || !times[len(times)-1].After(cutoff) {
				delete(l.window, k)
			}
		}
	}
	cut := now.Add(-window)
	kept := []time.Time{}
	for _, t := range l.window[key] {
		if t.After(cut) {
			kept = append(kept, t)
		}
	}
	if len(kept) >= limit {
		l.window[key] = kept
		return false
	}
	l.window[key] = append(kept, now)
	return true
}

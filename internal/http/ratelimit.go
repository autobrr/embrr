package http

import (
	"math"
	"net/http"
	"strconv"
	"sync"
	"time"
)

// maxRateClients caps the buckets rateLimiter keeps: 7 MiB of them with IPv6 keys, measured on Go
// 1.27 amd64. A bucket goes away once it has refilled, so the cap holds the clients seen within
// about a minute.
const maxRateClients = 1 << 16

// rateLimiter keeps a token bucket per client key. A bucket holds a minute's worth of requests and
// refills at the same rate, so a client may send them in a burst and then one at a time.
//
// At maxRateClients, a client without a bucket shares one with every other such client until
// buckets free up. An attacker with more addresses than that throttles new clients together instead
// of growing the map, and clients the limiter already knows keep their own buckets.
type rateLimiter struct {
	m        sync.Mutex
	buckets  map[string]*bucket
	overflow bucket

	// rate is in tokens per second. burst is the size of a bucket.
	rate  float64
	burst float64

	maxClients int
	lastSweep  time.Time

	now func() time.Time
}

func newRateLimiter(perMinute int, now func() time.Time) *rateLimiter {
	return &rateLimiter{
		buckets:    map[string]*bucket{},
		rate:       float64(perMinute) / 60,
		burst:      float64(perMinute),
		maxClients: maxRateClients,
		now:        now,
	}
}

// take spends a token of key's bucket. It returns how long to wait for one when there is none,
// and zero when the request may go on.
func (l *rateLimiter) take(key string) time.Duration {
	l.m.Lock()
	defer l.m.Unlock()

	now := l.now()
	l.sweep(now)

	b, ok := l.buckets[key]
	if !ok {
		if len(l.buckets) >= l.maxClients {
			b = &l.overflow
		} else {
			b = &bucket{}
			l.buckets[key] = b
		}
	}

	return b.take(now, l.rate, l.burst)
}

// sweep drops the buckets that have refilled, since a full bucket is the same as a new one. It runs
// at most once per refill time, which is when the oldest of them can have refilled.
func (l *rateLimiter) sweep(now time.Time) {
	refill := time.Duration(l.burst / l.rate * float64(time.Second))
	if now.Sub(l.lastSweep) < refill {
		return
	}

	l.lastSweep = now

	for key, b := range l.buckets {
		if b.full(now, l.rate, l.burst) {
			delete(l.buckets, key)
		}
	}
}

// bucket is full in its zero value.
type bucket struct {
	tokens float64
	last   time.Time
}

func (b *bucket) take(now time.Time, rate, burst float64) time.Duration {
	b.tokens = b.level(now, rate, burst)
	b.last = now

	if b.tokens >= 1 {
		b.tokens--
		return 0
	}

	return time.Duration((1 - b.tokens) / rate * float64(time.Second))
}

func (b *bucket) full(now time.Time, rate, burst float64) bool {
	return b.level(now, rate, burst) >= burst
}

func (b *bucket) level(now time.Time, rate, burst float64) float64 {
	if b.last.IsZero() {
		return burst
	}

	return min(burst, b.tokens+now.Sub(b.last).Seconds()*rate)
}

// limitRate answers 429 to a client that has used up its requests.
func (l *rateLimiter) limitRate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if wait := l.take(limiterKey(r)); wait > 0 {
			setRetryAfter(w, wait)
			writeError(w, http.StatusTooManyRequests, "too many requests from your address, try again in "+strconv.Itoa(retryAfterSeconds(wait))+"s")
			return
		}

		next.ServeHTTP(w, r)
	})
}

func setRetryAfter(w http.ResponseWriter, wait time.Duration) {
	w.Header().Set("Retry-After", strconv.Itoa(retryAfterSeconds(wait)))
}

// retryAfterSeconds rounds up, so a client that waits as told finds what it waited for.
func retryAfterSeconds(wait time.Duration) int {
	return max(1, int(math.Ceil(wait.Seconds())))
}

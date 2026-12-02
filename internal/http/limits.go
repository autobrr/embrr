package http

import (
	"sync"
	"time"
)

const (
	// transfersRetryAfter is what a client over its transfers hears. Most transfers end within
	// seconds, and the client knows best when its own have.
	transfersRetryAfter = 5 * time.Second

	// budgetRetryAfter is what a client hears when the server holds as many bytes as it may.
	budgetRetryAfter = 10 * time.Second
)

// byteBudget caps the bytes of the uploads and downloads the process holds in memory at once. A
// request reserves its size before the body moves, and one that does not fit is refused, never
// queued: a queue would hold the connection and the client would not know how long.
type byteBudget struct {
	m    sync.Mutex
	used int64
	max  int64
}

func newByteBudget(maxBytes int64) *byteBudget {
	return &byteBudget{max: maxBytes}
}

func (b *byteBudget) reserve(n int64) bool {
	b.m.Lock()
	defer b.m.Unlock()

	if b.used+n > b.max {
		return false
	}

	b.used += n

	return true
}

func (b *byteBudget) release(n int64) {
	b.m.Lock()
	defer b.m.Unlock()

	b.used -= n
}

// transferLimiter caps the uploads and downloads in progress per client, so one client cannot hold
// the whole byte budget. An entry lives only while its client has a transfer in progress, so the
// map is never larger than the requests in flight. A nil transferLimiter limits nothing.
type transferLimiter struct {
	m      sync.Mutex
	active map[string]int
	max    int
}

func newTransferLimiter(maxTransfers int) *transferLimiter {
	if maxTransfers <= 0 {
		return nil
	}

	return &transferLimiter{active: map[string]int{}, max: maxTransfers}
}

func (l *transferLimiter) acquire(key string) bool {
	if l == nil {
		return true
	}

	l.m.Lock()
	defer l.m.Unlock()

	if l.active[key] >= l.max {
		return false
	}

	l.active[key]++

	return true
}

func (l *transferLimiter) release(key string) {
	if l == nil {
		return
	}

	l.m.Lock()
	defer l.m.Unlock()

	l.active[key]--
	if l.active[key] <= 0 {
		delete(l.active, key)
	}
}

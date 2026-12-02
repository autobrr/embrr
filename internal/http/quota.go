package http

import (
	"hash/maphash"
	"sync"
	"time"

	"github.com/autobrr/embrr/pkg/secret"

	"github.com/pkg/errors"
)

const (
	// quotaMinCost is the least a secret counts toward its client's quota, or the largest secret when
	// that is smaller. It bounds the secrets one client can have stored, 26624 at the default quota,
	// and with it that client's share of maxQuotaSecrets, so that one address alone cannot fill the
	// tracker with tiny secrets.
	quotaMinCost = 4 << 10

	// maxQuotaSecrets caps the secrets storedQuota tracks: 23 to 33 MiB of entries at the cap,
	// measured on Go 1.27 amd64, more when each secret has a client of its own. At the default quota
	// it takes 10 clients, and 5 fill the memory store first.
	maxQuotaSecrets = 1 << 18

	// quotaSweepInterval is how often storedQuota drops expired secrets.
	quotaSweepInterval = time.Minute
)

var (
	errOverQuota = errors.New("client is over its quota")

	// errQuotaFull means the server tracks as many unread secrets as it may.
	errQuotaFull = errors.New("too many secrets tracked")
)

// storedQuota counts the bytes of unread, unexpired secrets each client has stored, and refuses an
// upload that would take a client past its quota. The count lives in this process: it starts empty,
// and does not see a secret another embrr process takes from a shared Redis, which then counts until
// it expires.
//
// It never holds a client's address. A client is a hash of its limiter key with a seed made at
// startup, so a dump of the process shows no address next to a secret id: linking the two takes the
// seed and a guess at the address. A nil storedQuota limits nothing.
type storedQuota struct {
	m    sync.Mutex
	seed maphash.Seed

	// owners holds the bytes each client has stored and reserved.
	owners  map[uint64]int64
	secrets map[[secret.IDSize]byte]quotaEntry

	max        int64
	minCost    int64
	maxSecrets int

	lastSweep time.Time
	now       func() time.Time
}

// quotaEntry keeps its expiry in Unix seconds, a third of a time.Time, since there can be many.
type quotaEntry struct {
	owner     uint64
	size      int64
	expiresAt int64
}

// quotaClaim is what one upload has reserved of its client's quota.
type quotaClaim struct {
	owner    uint64
	reserved int64
}

func newStoredQuota(maxBytes, maxSecretSize int64, now func() time.Time) *storedQuota {
	if maxBytes <= 0 {
		return nil
	}

	return &storedQuota{
		seed:       maphash.MakeSeed(),
		owners:     map[uint64]int64{},
		secrets:    map[[secret.IDSize]byte]quotaEntry{},
		max:        maxBytes,
		minCost:    min(quotaMinCost, maxSecretSize),
		maxSecrets: maxQuotaSecrets,
		now:        now,
	}
}

// reserve takes size bytes of key's quota for an upload before the body is read. The caller
// releases the claim when it is done, stored or not.
func (q *storedQuota) reserve(key string, size int64) (*quotaClaim, error) {
	if q == nil {
		return nil, nil
	}

	q.m.Lock()
	defer q.m.Unlock()

	now := q.now()
	q.sweep(now, false)

	if len(q.secrets) >= q.maxSecrets {
		q.sweep(now, true)

		if len(q.secrets) >= q.maxSecrets {
			return nil, errQuotaFull
		}
	}

	owner := maphash.String(q.seed, key)
	cost := max(size, q.minCost)

	if q.owners[owner]+cost > q.max {
		return nil, errOverQuota
	}

	q.owners[owner] += cost

	return &quotaClaim{owner: owner, reserved: cost}, nil
}

// store turns the claim into a stored secret of size bytes, which counts until it is taken or
// expires.
func (q *storedQuota) store(claim *quotaClaim, id string, size int64, expiresAt time.Time) {
	if q == nil || claim == nil || len(id) != secret.IDSize {
		return
	}

	q.m.Lock()
	defer q.m.Unlock()

	cost := max(size, q.minCost)

	q.owners[claim.owner] += cost - claim.reserved
	claim.reserved = 0

	q.secrets[[secret.IDSize]byte([]byte(id))] = quotaEntry{owner: claim.owner, size: cost, expiresAt: expiresAt.Unix()}
}

// release gives back what the claim still holds: all of it when the upload stored nothing.
func (q *storedQuota) release(claim *quotaClaim) {
	if q == nil || claim == nil || claim.reserved == 0 {
		return
	}

	q.m.Lock()
	defer q.m.Unlock()

	q.subtract(claim.owner, claim.reserved)
	claim.reserved = 0
}

// taken stops counting the secret id.
func (q *storedQuota) taken(id string) {
	if q == nil || len(id) != secret.IDSize {
		return
	}

	q.m.Lock()
	defer q.m.Unlock()

	key := [secret.IDSize]byte([]byte(id))

	if e, ok := q.secrets[key]; ok {
		delete(q.secrets, key)
		q.subtract(e.owner, e.size)
	}
}

// sweep drops the expired secrets once per quotaSweepInterval. force runs it when the tracker is
// full, but still at most once a second, so a full tracker does not cost a sweep per request.
func (q *storedQuota) sweep(now time.Time, force bool) {
	since := now.Sub(q.lastSweep)
	if since < quotaSweepInterval && (!force || since < time.Second) {
		return
	}

	q.lastSweep = now
	unix := now.Unix()

	for key, e := range q.secrets {
		if e.expiresAt <= unix {
			delete(q.secrets, key)
			q.subtract(e.owner, e.size)
		}
	}
}

// subtract drops an owner at zero, so the map holds only clients with something stored. The
// caller holds q.m.
func (q *storedQuota) subtract(owner uint64, n int64) {
	q.owners[owner] -= n
	if q.owners[owner] <= 0 {
		delete(q.owners, owner)
	}
}

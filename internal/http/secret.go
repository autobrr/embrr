package http

import (
	"context"
	"crypto/rand"
	"io"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/autobrr/embrr/internal/config"
	"github.com/autobrr/embrr/internal/store"
	"github.com/autobrr/embrr/pkg/secret"

	"github.com/dustin/go-humanize"
	"github.com/go-chi/chi/v5"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

const (
	headerToken     = "X-Embrr-Token"
	headerExpiresAt = "X-Embrr-Expires-At"

	// storeAttempts bounds the retries on an id collision. With 62^12 ids a second attempt is
	// already all but unheard of.
	storeAttempts = 5
)

type secretStore interface {
	Store(ctx context.Context, id string, secret store.Secret) error
	Peek(ctx context.Context, id string, tokenHash store.TokenHash) (store.Info, error)
	Take(ctx context.Context, id string, tokenHash store.TokenHash) (*store.Secret, error)
}

type secretHandler struct {
	log     zerolog.Logger
	secrets secretStore

	budget    *byteBudget
	transfers *transferLimiter
	quota     *storedQuota
	pace      pace

	maxSecretSize int64
	defaultTTL    time.Duration
	maxTTL        time.Duration

	now   func() time.Time
	newID func() string
}

func newSecretHandler(log zerolog.Logger, cfg *config.Config, secrets secretStore) *secretHandler {
	return &secretHandler{
		log:           log.With().Str("module", "http").Logger(),
		secrets:       secrets,
		budget:        newByteBudget(int64(cfg.Limits.MaxInFlight)),
		transfers:     newTransferLimiter(cfg.Limits.Client.MaxTransfers),
		quota:         newStoredQuota(int64(cfg.Limits.Client.MaxStored), int64(cfg.Limits.MaxSecretSize), time.Now),
		pace:          defaultPace(),
		maxSecretSize: int64(cfg.Limits.MaxSecretSize),
		defaultTTL:    cfg.Limits.DefaultTTL,
		maxTTL:        cfg.Limits.MaxTTL,
		now:           time.Now,
		newID:         newSecretID,
	}
}

func (h *secretHandler) Routes(r chi.Router) {
	r.Post("/", h.store)

	r.Route("/{secretID}", func(r chi.Router) {
		r.Get("/", h.take)
		r.Head("/", h.peek)
	})
}

type storeResponse struct {
	ID        string `json:"id"`
	ExpiresAt string `json:"expiresAt"`
}

func (h *secretHandler) store(w http.ResponseWriter, r *http.Request) {
	token, ok := parseToken(w, r)
	if !ok {
		return
	}

	ttl, err := h.parseTTL(r.URL.Query().Get("ttl"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if r.ContentLength > h.maxSecretSize {
		writeError(w, http.StatusRequestEntityTooLarge, errTooLarge(h.maxSecretSize).Error())
		return
	}

	// A body without a Content-Length may be as large as the limit.
	size := h.maxSecretSize
	if r.ContentLength >= 0 {
		size = r.ContentLength
	}

	key := limiterKey(r)

	if !h.transfers.acquire(key) {
		writeTooManyTransfers(w)
		return
	}
	defer h.transfers.release(key)

	claim, err := h.quota.reserve(key, size)
	if errors.Is(err, errOverQuota) {
		writeError(w, http.StatusTooManyRequests, "your address has as much stored as the server allows, "+humanize.IBytes(uint64(h.quota.max))+" of secrets nobody has opened yet, try again when some are viewed or expire")
		return
	}

	if err != nil {
		h.log.Warn().Err(err).Msg("too many unread secrets to count, secret refused")
		writeStoreFull(w)
		return
	}
	defer h.quota.release(claim)

	// The whole upload has to fit now, so a busy server refuses before the client sends its body.
	// The bytes are reserved as they arrive: a client that declares a large body and sends none
	// would otherwise hold the budget with its headers alone.
	if !h.budget.fits(size) {
		writeBusy(w)
		return
	}

	held := h.budget.reservation()
	defer held.release()

	body := h.pace.body(w, r.Body)

	blob, status, err := h.readBlob(w, body, r.ContentLength, held)
	body.finish()

	if errors.Is(err, errNoRoom) {
		writeBusy(w)
		return
	}

	if err != nil {
		writeError(w, status, err.Error())
		return
	}

	expiresAt := h.now().Add(ttl).UTC().Truncate(time.Second)

	data := store.Secret{
		TokenHash: token.Hash(),
		Blob:      blob,
		ExpiresAt: expiresAt,
	}

	for range storeAttempts {
		id := h.newID()

		err := h.secrets.Store(r.Context(), id, data)
		h.pace.answerBy(w)

		if errors.Is(err, store.ErrExists) {
			continue
		}

		if errors.Is(err, store.ErrFull) {
			h.log.Warn().Int("size", len(blob)).Msg("store is full, secret refused")
			writeStoreFull(w)
			return
		}

		if err != nil {
			h.log.Error().Err(err).Msg("could not store secret")
			writeError(w, http.StatusInternalServerError, "could not store secret")
			return
		}

		h.quota.store(claim, id, int64(len(blob)), expiresAt)

		writeJSON(w, http.StatusCreated, storeResponse{ID: id, ExpiresAt: expiresAt.Format(time.RFC3339)})
		return
	}

	h.log.Error().Int("attempts", storeAttempts).Msg("could not find a free secret id")
	writeError(w, http.StatusInternalServerError, "could not store secret")
}

func (h *secretHandler) peek(w http.ResponseWriter, r *http.Request) {
	id, token, ok := parseSecretRequest(w, r)
	if !ok {
		return
	}

	info, err := h.secrets.Peek(r.Context(), id, token.Hash())
	if err != nil {
		h.writeStoreError(w, err)
		return
	}

	// The length of the body a GET would send, so a client can refuse a secret too large for it
	// before it consumes the secret.
	w.Header().Set("Content-Length", strconv.FormatInt(info.Size, 10))
	w.Header().Set(headerExpiresAt, info.ExpiresAt.UTC().Format(time.RFC3339))
	w.WriteHeader(http.StatusOK)
}

func (h *secretHandler) take(w http.ResponseWriter, r *http.Request) {
	id, token, ok := parseSecretRequest(w, r)
	if !ok {
		return
	}

	key := limiterKey(r)

	// Every check that can refuse runs before Take, which deletes the secret. The ones before Peek
	// answer the same whether the secret exists or not, and the budget is checked only for a request
	// that holds the right token, so neither tells an id alone anything.
	if !h.transfers.acquire(key) {
		writeTooManyTransfers(w)
		return
	}
	defer h.transfers.release(key)

	info, err := h.secrets.Peek(r.Context(), id, token.Hash())
	if err != nil {
		h.writeStoreError(w, err)
		return
	}

	if !h.budget.reserve(info.Size) {
		writeBusy(w)
		return
	}
	defer h.budget.release(info.Size)

	data, err := h.secrets.Take(r.Context(), id, token.Hash())
	h.pace.answerBy(w)

	if err != nil {
		h.writeStoreError(w, err)
		return
	}

	h.quota.taken(id)

	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Length", strconv.Itoa(len(data.Blob)))
	w.Header().Set(headerExpiresAt, data.ExpiresAt.UTC().Format(time.RFC3339))
	w.WriteHeader(http.StatusOK)

	// The secret is gone from the store at this point. A client that drops the connection now, or
	// reads too slowly for the pace, loses it, which is the price of deleting in the same step as
	// reading.
	if err := h.pace.write(w, data.Blob); err != nil {
		h.log.Debug().Err(err).Msg("could not write secret")
	}
}

func (h *secretHandler) writeStoreError(w http.ResponseWriter, err error) {
	if errors.Is(err, store.ErrNotFound) {
		writeNotFound(w)
		return
	}

	h.log.Error().Err(err).Msg("could not read secret")
	writeError(w, http.StatusInternalServerError, "could not read secret")
}

func errTooLarge(maxSecretSize int64) error {
	return errors.Errorf("secret is larger than %d bytes", maxSecretSize)
}

func writeTooManyTransfers(w http.ResponseWriter) {
	setRetryAfter(w, transfersRetryAfter)
	writeError(w, http.StatusTooManyRequests, "too many uploads and downloads from your address at once")
}

func writeStoreFull(w http.ResponseWriter) {
	writeError(w, http.StatusInsufficientStorage, "the server has no room for this secret right now")
}

func writeBusy(w http.ResponseWriter) {
	setRetryAfter(w, budgetRetryAfter)
	writeError(w, http.StatusServiceUnavailable, "the server is busy with other uploads and downloads")
}

// writeNotFound is the one answer for a secret that is missing, expired, viewed or asked for with
// the wrong token, so an id alone tells nothing.
func writeNotFound(w http.ResponseWriter) {
	writeError(w, http.StatusNotFound, "secret not found, it was viewed, expired or never existed")
}

func (h *secretHandler) parseTTL(value string) (time.Duration, error) {
	if value == "" {
		return h.defaultTTL, nil
	}

	seconds, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, errors.New("ttl must be a whole number of seconds")
	}

	minSeconds := int64(config.MinTTL / time.Second)
	maxSeconds := int64(h.maxTTL / time.Second)

	if seconds < minSeconds || seconds > maxSeconds {
		return 0, errors.Errorf("ttl must be between %d and %d seconds", minSeconds, maxSeconds)
	}

	return time.Duration(seconds) * time.Second, nil
}

// readBlob reads the body up to the size limit, which it enforces while reading, so a client that
// sends no Content-Length or a false one cannot make the server buffer more.
func (h *secretHandler) readBlob(w http.ResponseWriter, body io.ReadCloser, contentLength int64, held *reservation) ([]byte, int, error) {
	sizeHint := h.maxSecretSize
	if contentLength > 0 {
		sizeHint = contentLength
	}

	blob, err := readBody(http.MaxBytesReader(w, body, h.maxSecretSize), int(sizeHint), held.grow)
	if err != nil {
		if errors.Is(err, errNoRoom) {
			return nil, http.StatusServiceUnavailable, err
		}

		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			return nil, http.StatusRequestEntityTooLarge, errTooLarge(h.maxSecretSize)
		}

		if errors.Is(err, os.ErrDeadlineExceeded) {
			return nil, http.StatusRequestTimeout, errors.New("the upload stalled or was too slow")
		}

		return nil, http.StatusBadRequest, errors.New("could not read body")
	}

	// The buffer may have been larger than the body that came.
	held.shrinkTo(int64(len(blob)))

	if len(blob) == 0 {
		return nil, http.StatusBadRequest, errors.New("body is empty")
	}

	if !secret.ValidBlobHeader(blob) {
		return nil, http.StatusBadRequest, errors.New("body is not a version 1 blob")
	}

	return blob, 0, nil
}

// readBufferSize is the buffer readBody starts with. Every upload in flight holds it from its
// first byte, whatever length it declares.
const readBufferSize = 16 << 10

// errNoRoom is an upload whose buffer could not grow within the byte budget.
var errNoRoom = errors.New("no room for the body in the byte budget")

// readBody reads r to the end. Its buffer starts at readBufferSize and doubles as bytes arrive,
// never past sizeHint, so the memory an upload holds follows what the client has sent and not
// what it declared: at most twice what arrived. A body of exactly sizeHint bytes then ends in a
// buffer of exactly that capacity, without a final copy. The slice it returns has no spare
// capacity, because a store keeps it as it is.
//
// grow is asked for every byte of buffer before it is allocated, and readBody gives up with
// errNoRoom when it says no.
func readBody(r io.Reader, sizeHint int, grow func(n int) bool) ([]byte, error) {
	size := min(readBufferSize, max(sizeHint, 1))
	if !grow(size) {
		return nil, errNoRoom
	}

	buf := make([]byte, 0, size)

	for {
		if len(buf) == cap(buf) {
			var probe [1]byte

			more := 0

			if len(buf) >= sizeHint {
				// Most bodies end at the hint. Look for the end with one byte before growing.
				n, err := r.Read(probe[:])
				if n == 0 {
					if errors.Is(err, io.EOF) {
						break
					}

					if err != nil {
						return nil, err
					}

					continue
				}

				more = n
			}

			size := 2 * cap(buf)
			if more == 0 {
				size = min(size, sizeHint)
			}

			if !grow(size - cap(buf)) {
				return nil, errNoRoom
			}

			grown := make([]byte, len(buf), size)
			copy(grown, buf)
			buf = append(grown, probe[:more]...)
		}

		n, err := r.Read(buf[len(buf):cap(buf)])
		buf = buf[:len(buf)+n]

		if errors.Is(err, io.EOF) {
			break
		}

		if err != nil {
			return nil, err
		}
	}

	if cap(buf) > len(buf) {
		buf = append(make([]byte, 0, len(buf)), buf...)
	}

	return buf, nil
}

func parseToken(w http.ResponseWriter, r *http.Request) (secret.Token, bool) {
	token, err := secret.ParseToken(r.Header.Get(headerToken))
	if err != nil {
		writeError(w, http.StatusBadRequest, "missing or malformed "+headerToken+" header")
		return secret.Token{}, false
	}

	return token, true
}

// parseSecretRequest returns the id and the token of a request for a secret. An id that cannot
// exist is a 404 like any other missing secret.
func parseSecretRequest(w http.ResponseWriter, r *http.Request) (string, secret.Token, bool) {
	id := chi.URLParam(r, "secretID")

	token, ok := parseToken(w, r)
	if !ok {
		return "", secret.Token{}, false
	}

	if !secret.ValidID(id) {
		writeNotFound(w)
		return "", secret.Token{}, false
	}

	return id, token, true
}

// newSecretID returns IDSize characters of the base62 alphabet from crypto/rand. A byte at or above
// 248, the largest multiple of 62 a byte holds, is skipped, so every character is equally likely.
func newSecretID() string {
	const limit = 256 - 256%len(secret.IDAlphabet)

	id := make([]byte, 0, secret.IDSize)
	buf := make([]byte, secret.IDSize*2)

	for len(id) < secret.IDSize {
		rand.Read(buf)

		for _, b := range buf {
			if int(b) >= limit {
				continue
			}

			id = append(id, secret.IDAlphabet[int(b)%len(secret.IDAlphabet)])
			if len(id) == secret.IDSize {
				break
			}
		}
	}

	return string(id)
}

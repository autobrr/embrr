package http

import (
	"io"
	"net/http"
	"time"
)

// The deadlines of an upload or a download follow its progress. A transfer that moves no byte for
// a minute is cut. So is one that falls behind 4 KiB/s on average, after a first minute for a link
// that is slow to wake up: a trickle of a byte a second ends within two minutes.
//
// The rate is low on purpose. A cut download is a lost secret, since the store deleted it when the
// download began, and a 2G link moves about 15 KB/s. The rate only has to end a transfer that will
// never finish: the largest secret at 4 KiB/s takes 26 MiB / 4 KiB/s, just under two hours. A
// higher rate would not keep an attacker from holding the byte budget either, who can send fast
// and start over.
const (
	defaultTransferIdle    = time.Minute
	defaultTransferGrace   = time.Minute
	defaultMinTransferRate = 4 << 10

	// defaultPaceChunk is how much a download writes per deadline, and the room the rate deadline
	// leaves for the next read of an upload.
	defaultPaceChunk = 64 << 10
)

// pace sets the deadlines of a transfer: no longer than idle without progress, and never behind
// minRate bytes per second once grace has passed.
type pace struct {
	idle    time.Duration
	grace   time.Duration
	minRate int64
	chunk   int
}

func defaultPace() pace {
	return pace{idle: defaultTransferIdle, grace: defaultTransferGrace, minRate: defaultMinTransferRate, chunk: defaultPaceChunk}
}

// deadline is when the next chunk after done bytes must have moved, for a transfer that started at
// start.
func (p pace) deadline(start, now time.Time, done int64) time.Time {
	byRate := start.Add(p.grace + time.Duration(float64(done+int64(p.chunk))/float64(p.minRate)*float64(time.Second)))
	byIdle := now.Add(p.idle)

	if byRate.Before(byIdle) {
		return byRate
	}

	return byIdle
}

// pacedBody moves the read deadline of the connection before each read of a request body. A
// ResponseWriter that has no deadlines, like httptest's, reads without them.
type pacedBody struct {
	io.ReadCloser
	rc    *http.ResponseController
	pace  pace
	start time.Time
	done  int64
}

func (p pace) body(w http.ResponseWriter, body io.ReadCloser) *pacedBody {
	return &pacedBody{ReadCloser: body, rc: http.NewResponseController(w), pace: p, start: time.Now()}
}

func (b *pacedBody) Read(buf []byte) (int, error) {
	_ = b.rc.SetReadDeadline(b.pace.deadline(b.start, time.Now(), b.done))

	n, err := b.ReadCloser.Read(buf)
	b.done += int64(n)

	return n, err
}

// finish clears the read deadline once the body is read. net/http then reads on its own to notice a
// client that goes away, and a deadline that fires there cancels the request context, which would
// fail the store that follows. It gives the answer a write deadline of its own, since the server's
// write timeout ran from the start of the request.
func (b *pacedBody) finish() {
	_ = b.rc.SetReadDeadline(time.Time{})
	_ = b.rc.SetWriteDeadline(time.Now().Add(b.pace.idle))
}

// answerBy gives the answer that follows a slow store call a write deadline of its own.
func (p pace) answerBy(w http.ResponseWriter) {
	_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(p.idle))
}

// write writes data to w in chunks, moving the write deadline before each one.
func (p pace) write(w http.ResponseWriter, data []byte) error {
	rc := http.NewResponseController(w)
	start := time.Now()

	for done := 0; done < len(data); {
		_ = rc.SetWriteDeadline(p.deadline(start, time.Now(), int64(done)))

		n, err := w.Write(data[done:min(done+p.chunk, len(data))])
		if err != nil {
			return err
		}

		done += n
	}

	return nil
}

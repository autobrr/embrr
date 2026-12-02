package clientcmd

import (
	"strconv"
	"strings"
	"time"
)

const day = 24 * time.Hour

// parseTTL reads a Go duration like 30m or 24h, and also days: 3d, or 1d12h. A bare number is
// refused, since it could be seconds, minutes or hours.
func parseTTL(s string) (time.Duration, error) {
	orig := s
	s = strings.TrimSpace(s)

	var total time.Duration

	if days, rest, ok := strings.Cut(s, "d"); ok {
		n, err := strconv.ParseUint(days, 10, 32)
		if err != nil {
			return 0, usagef("invalid --ttl '%s': use a duration like 30m, 24h or 3d", orig)
		}

		total = time.Duration(n) * day
		s = rest
	}

	if s != "" {
		d, err := time.ParseDuration(s)
		if err != nil {
			return 0, usagef("invalid --ttl '%s': use a duration like 30m, 24h or 3d", orig)
		}

		total += d
	}

	if total <= 0 {
		return 0, usagef("invalid --ttl '%s': it must be longer than zero", orig)
	}

	if total%time.Second != 0 {
		return 0, usagef("invalid --ttl '%s': use whole seconds", orig)
	}

	return total, nil
}

// formatTTL is the inverse for messages: 90m is 1h30m, 72h is 3d.
func formatTTL(d time.Duration) string {
	if d%day == 0 {
		return strconv.FormatInt(int64(d/day), 10) + "d"
	}

	if d >= day {
		return strconv.FormatInt(int64(d/day), 10) + "d" + trimZeros((d % day).String())
	}

	return trimZeros(d.String())
}

// trimZeros turns 1h0m0s into 1h and 5m0s into 5m.
func trimZeros(s string) string {
	if strings.HasSuffix(s, "m0s") {
		s = s[:len(s)-2]
	}

	if strings.HasSuffix(s, "h0m") {
		s = s[:len(s)-2]
	}

	return s
}

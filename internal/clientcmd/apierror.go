package clientcmd

import (
	"net/http"
	"time"

	"github.com/autobrr/embrr/internal/client"

	"github.com/pkg/errors"
)

// apiError wraps err in what, and puts a refusal for load or for a limit in plain words with when
// to try again. The CLI does not try again on its own: a script that wants to decides how often.
func apiError(err error, what string) error {
	var apiErr *client.APIError
	if !errors.As(err, &apiErr) {
		return errors.Wrap(err, what)
	}

	switch apiErr.Status {
	case http.StatusTooManyRequests:
		return errors.Errorf("%s: over the server's limit for your address: %s%s", what, apiErr.Message, tryAgain(apiErr.RetryAfter))

	case http.StatusServiceUnavailable:
		return errors.Errorf("%s: the server is busy%s", what, tryAgain(apiErr.RetryAfter))

	case http.StatusInsufficientStorage:
		return errors.Errorf("%s: the server is full, try again once other secrets were viewed or expired", what)
	}

	return errors.Wrap(err, what)
}

// refusedForLoad reports whether the server turned the request away for a limit or for load, which
// it does before it touches a secret.
func refusedForLoad(err error) bool {
	var apiErr *client.APIError

	return errors.As(err, &apiErr) && (apiErr.Status == http.StatusTooManyRequests || apiErr.Status == http.StatusServiceUnavailable)
}

func tryAgain(wait time.Duration) string {
	if wait <= 0 {
		return ""
	}

	return ", try again in " + wait.String()
}

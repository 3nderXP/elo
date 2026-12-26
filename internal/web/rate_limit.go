package web

import (
	"cmp"
	"context"
	"net/http"
	"strconv"
	"time"
)

const (
	mostWaits   = 2
	longestWait = time.Minute
	usualWait   = 5 * time.Second
)

// rateLimitError reports too many requests.
type rateLimitError struct {
	reset time.Duration
}

func (rateLimitError) Error() string {
	return StatusError{Code: http.StatusTooManyRequests}.Error()
}

// resetOf reads the header of Modrinth, and then the one of the standard.
// See https://docs.modrinth.com/api/#ratelimits
func resetOf(header http.Header) time.Duration {
	seconds, err := strconv.Atoi(cmp.Or(header.Get("X-Ratelimit-Reset"), header.Get("Retry-After")))
	if err != nil || seconds < 0 {
		return usualWait
	}
	return min(time.Duration(seconds)*time.Second, longestWait)
}

func wait(ctx context.Context, duration time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(duration):
		return nil
	}
}

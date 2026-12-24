package modrinth

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/3nderXP/elo/internal/web"
)

const (
	mostWaits   = 2
	longestWait = time.Minute
	usualWait   = 5 * time.Second
)

// rateLimitError reports too many requests. See https://docs.modrinth.com/api/#ratelimits
type rateLimitError struct {
	reset time.Duration
}

func (rateLimitError) Error() string {
	return web.StatusError{Code: http.StatusTooManyRequests}.Error()
}

func resetOf(header http.Header) time.Duration {
	seconds, err := strconv.Atoi(header.Get("X-Ratelimit-Reset"))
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

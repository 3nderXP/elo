package web

import (
	"bytes"
	"fmt"
)

// TooLargeError is for an answer that is larger than what it should be.
type TooLargeError struct{ Limit int }

func (e TooLargeError) Error() string { return fmt.Sprintf("larger than %d bytes", e.Limit) }

// LimitedBuffer refuses what does not fit, because the size comes from a stranger.
type LimitedBuffer struct {
	bytes.Buffer
	Limit int
}

func (b *LimitedBuffer) Write(content []byte) (int, error) {
	if b.Len()+len(content) > b.Limit {
		return 0, TooLargeError{Limit: b.Limit}
	}
	return b.Buffer.Write(content)
}

package modpack

import (
	"encoding/hex"
	"errors"
	"hash"
	"io"
)

var errTooLong = errors.New("longer than announced")

// checkedContent stops a download that is longer than the modpack announced, instead of
// filling the disk with it.
type checkedContent struct {
	destination io.Writer
	hash        hash.Hash
	left        int64
}

func (c *checkedContent) Write(content []byte) (int, error) {
	if c.left != unknownSize && int64(len(content)) > c.left {
		return 0, errTooLong
	}
	if c.left != unknownSize {
		c.left -= int64(len(content))
	}
	c.hash.Write(content)
	return c.destination.Write(content)
}

func (c *checkedContent) matches(file File) bool {
	isComplete := c.left == 0 || file.size == unknownSize
	return isComplete && hex.EncodeToString(c.hash.Sum(nil)) == file.sha512
}

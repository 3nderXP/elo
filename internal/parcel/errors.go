package parcel

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
)

var errInvalid = errors.New("the content does not match its description")

type InvalidParcelError struct {
	Path string
}

func (e InvalidParcelError) Error() string { return "invalid or damaged parcel: " + e.Path }

// NewerFormatError means that only a newer version of Elo can read the file.
type NewerFormatError struct{}

func (NewerFormatError) Error() string { return "the parcel needs a newer version of Elo" }

// explained tells damage in the file apart from problems with the disk.
func explained(err error, path string) error {
	_, isSyntax := errors.AsType[*json.SyntaxError](err)
	_, isType := errors.AsType[*json.UnmarshalTypeError](err)
	_, isDisk := errors.AsType[*fs.PathError](err)
	isMissing := errors.Is(err, fs.ErrNotExist)
	isDamage := isSyntax || isType || isMissing || !isDisk && isOneOf(err, errInvalid, zip.ErrChecksum, zip.ErrFormat, zip.ErrAlgorithm, io.ErrUnexpectedEOF, io.EOF)
	if isDamage {
		return InvalidParcelError{Path: path}
	}
	return err
}

func isOneOf(err error, known ...error) bool {
	for _, candidate := range known {
		if errors.Is(err, candidate) {
			return true
		}
	}
	return false
}

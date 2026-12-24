package icon

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/png"
	"io"
	"io/fs"
	"os"
	"time"

	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/storage"
)

const (
	largestImageFile = 32 << 20
	// largestImageSide accepts the photo of a phone and a 4K screenshot.
	largestImageSide = 4096
	// portraitSide is sharp enough for a graphical interface.
	portraitSide = 512
)

// NotAnImageError means that a file has no image that Elo can read.
type NotAnImageError struct{ Path string }

func (e NotAnImageError) Error() string { return fmt.Sprintf("%s is not an image", e.Path) }

type FileNotFoundError struct{ Path string }

func (e FileNotFoundError) Error() string { return "file not found: " + e.Path }

// TooLargeError means that an image would take too much memory.
type TooLargeError struct {
	Path string
	// Side is the longest one accepted, in pixels.
	Side int
}

func (e TooLargeError) Error() string { return fmt.Sprintf("the image %s is too large", e.Path) }

// Locker lets one process at a time change the files of Elo.
type Locker interface {
	Lock(path string) (unlock func() error, err error)
}

// Portraits are the images that the user chose for the instances. Each one is a copy
// inside the instance, so it does not depend on the original file.
type Portraits struct {
	home    storage.Home
	library instance.Library
	locker  Locker
}

func NewPortraits(home storage.Home, library instance.Library, locker Locker) Portraits {
	return Portraits{home: home, library: library, locker: locker}
}

// Choose copies an image into an instance, in the place of the one that it had.
func (p Portraits) Choose(name instance.Name, path string) error {
	content, err := portraitFrom(path)
	if err != nil {
		return err
	}
	return p.change(name, func(destination string) error { return storage.WriteFile(destination, content) })
}

// Remove brings the default icon back. An instance without an image is not a problem.
func (p Portraits) Remove(name instance.Name) error {
	return p.change(name, func(destination string) error {
		if err := os.Remove(destination); !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return nil
	})
}

func (p Portraits) change(name instance.Name, work func(destination string) error) error {
	unlock, err := p.locker.Lock(p.home.LockFile())
	if err != nil {
		return err
	}
	defer unlock()
	if _, err := p.library.Find(name); err != nil {
		return err
	}
	return work(p.home.InstanceIcon(string(name)))
}

// ChosenAt tells when the image was chosen, without reading it. It is zero for an
// instance that has none.
func (p Portraits) ChosenAt(name instance.Name) time.Time {
	description, err := os.Stat(p.home.InstanceIcon(string(name)))
	if err != nil {
		return time.Time{}
	}
	return description.ModTime()
}

// Read returns the image of an instance, reduced like the other icons.
func (p Portraits) Read(name instance.Name) (image.Image, error) {
	content, err := os.ReadFile(p.home.InstanceIcon(string(name)))
	if err != nil {
		return nil, err
	}
	return Decode(content)
}

func portraitFrom(path string) ([]byte, error) {
	content, err := readImageFile(path)
	if err != nil {
		return nil, err
	}
	decoded, err := decode(content, largestImageSide)
	if _, isTooLarge := errors.AsType[unsupportedSizeError](err); isTooLarge {
		return nil, TooLargeError{Path: path, Side: largestImageSide}
	}
	if err != nil {
		return nil, NotAnImageError{Path: path}
	}
	var portrait bytes.Buffer
	if err := png.Encode(&portrait, shrink(decoded, portraitSide)); err != nil {
		return nil, err
	}
	return portrait.Bytes(), nil
}

// readImageFile opens only regular files, because reading a device may never end.
func readImageFile(path string) ([]byte, error) {
	description, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, FileNotFoundError{Path: path}
	}
	if err != nil {
		return nil, err
	}
	if !description.Mode().IsRegular() {
		return nil, NotAnImageError{Path: path}
	}
	source, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer source.Close()
	content, err := io.ReadAll(io.LimitReader(source, largestImageFile+1))
	if err == nil && len(content) > largestImageFile {
		return nil, TooLargeError{Path: path, Side: largestImageSide}
	}
	return content, err
}

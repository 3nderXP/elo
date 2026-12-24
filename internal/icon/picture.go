package icon

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"

	scaling "golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

const (
	// largestSide keeps a small file from expanding into gigabytes of memory.
	largestSide = 2048
	// pictureSide has more detail than a terminal shows, so that reducing it again
	// does not blur it.
	pictureSide = 128
)

type unsupportedSizeError struct{ size image.Point }

func (e unsupportedSizeError) Error() string { return fmt.Sprintf("unsupported image size %v", e.size) }

type brokenImageError struct{ cause any }

func (e brokenImageError) Error() string { return fmt.Sprintf("broken image: %v", e.cause) }

// Decode reads a PNG, JPEG, GIF, or WebP image and reduces it to a small square.
func Decode(content []byte) (picture image.Image, err error) {
	// The images come from strangers, and a decoder that panics must not end Elo.
	defer func() {
		if cause := recover(); cause != nil {
			picture, err = nil, brokenImageError{cause: cause}
		}
	}()
	description, _, err := image.DecodeConfig(bytes.NewReader(content))
	if err != nil {
		return nil, err
	}
	size := image.Pt(description.Width, description.Height)
	if min(size.X, size.Y) < 1 || max(size.X, size.Y) > largestSide {
		return nil, unsupportedSizeError{size: size}
	}
	decoded, _, err := image.Decode(bytes.NewReader(content))
	if err != nil {
		return nil, err
	}
	return reduce(decoded), nil
}

// reduce keeps the proportions, with empty margins around what is not square.
func reduce(source image.Image) image.Image {
	size := source.Bounds().Size()
	longest := max(size.X, size.Y)
	width, height := max(1, size.X*pictureSide/longest), max(1, size.Y*pictureSide/longest)
	corner := image.Pt((pictureSide-width)/2, (pictureSide-height)/2)
	reduced := image.NewRGBA(image.Rect(0, 0, pictureSide, pictureSide))
	area := image.Rectangle{Min: corner, Max: corner.Add(image.Pt(width, height))}
	scaling.CatmullRom.Scale(reduced, area, source, source.Bounds(), draw.Src, nil)
	return reduced
}

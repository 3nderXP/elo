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
func Decode(content []byte) (image.Image, error) {
	decoded, err := decode(content, largestSide)
	if err != nil {
		return nil, err
	}
	return square(shrink(decoded, pictureSide)), nil
}

// DecodeLarge reads a picture that is not an icon, with its proportions and at most this side.
func DecodeLarge(content []byte, side int) (image.Image, error) {
	const largestSide = 8192
	decoded, err := decode(content, largestSide)
	if err != nil {
		return nil, err
	}
	return shrink(decoded, side), nil
}

func decode(content []byte, largestSide int) (picture image.Image, err error) {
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
	picture, _, err = image.Decode(bytes.NewReader(content))
	return picture, err
}

// shrink makes the longest side this long, and keeps the proportions. A smaller image
// stays as it is.
func shrink(source image.Image, side int) image.Image {
	size := source.Bounds().Size()
	longest := max(size.X, size.Y)
	if longest <= side {
		return source
	}
	reduced := image.NewRGBA(image.Rect(0, 0, max(1, size.X*side/longest), max(1, size.Y*side/longest)))
	scaling.CatmullRom.Scale(reduced, reduced.Bounds(), source, source.Bounds(), draw.Src, nil)
	return reduced
}

// square puts empty margins around what is not square.
func square(source image.Image) image.Image {
	bounds := source.Bounds()
	side := max(bounds.Dx(), bounds.Dy())
	corner := image.Pt((side-bounds.Dx())/2, (side-bounds.Dy())/2)
	squared := image.NewRGBA(image.Rect(0, 0, side, side))
	draw.Draw(squared, image.Rectangle{Min: corner, Max: corner.Add(bounds.Size())}, source, bounds.Min, draw.Src)
	return squared
}

package tui

import (
	"image"
	"image/color"
	"testing"

	"golang.org/x/image/draw"
)

// gradient has a different color in every pixel, and nothing in a corner.
func gradient(side int) image.Image {
	drawn := image.NewRGBA(image.Rect(0, 0, side, side))
	for i := range side * side {
		x, y := i%side, i/side
		drawn.Set(x, y, color.RGBA{uint8(255 * x / side), uint8(255 * y / side), 90, 255})
	}
	draw.Draw(drawn, image.Rect(0, 0, side/4, side/4), image.Transparent, image.Point{}, draw.Src)
	return drawn
}

func requireSquares(t *testing.T, drawn image.Image, corner image.Point, pixel, count int) {
	t.Helper()
	for i := range pixel * pixel * count * count {
		at := image.Pt(i%(pixel*count), i/(pixel*count))
		first := at.Div(pixel).Mul(pixel)
		if got, want := drawn.At(corner.X+at.X, corner.Y+at.Y), drawn.At(corner.X+first.X, corner.Y+first.Y); got != want {
			t.Fatalf("%v is %v, and its square of %d is %v", at, got, pixel, want)
		}
	}
}

func TestIconsBecomeTextures(t *testing.T) {
	for _, one := range []struct {
		pixels, side, pixel, count int
	}{{texturePixels, 80, 5, 16}, {texturePixels, 40, 3, 13}, {photoPixels, 80, 3, 26}} {
		drawn := pixelated(func() image.Image { return gradient(256) }, one.pixels)(image.Pt(one.side+10, one.side))
		margin := (one.side - one.pixel*one.count) / 2
		requireSquares(t, drawn, image.Pt(margin+5, margin), one.pixel, one.count)
		for i := range drawn.Bounds().Dx() * drawn.Bounds().Dy() {
			if _, _, _, alpha := drawn.At(i%drawn.Bounds().Dx(), i/drawn.Bounds().Dx()).RGBA(); alpha != 0 && alpha != 0xffff {
				t.Fatalf("an icon of %d has a pixel that is only half there", one.side)
			}
		}
	}
}

func TestPicturesHaveFewerPixelsAndColors(t *testing.T) {
	for _, one := range []struct{ width, pixel int }{{600, 2}, {1200, 2}, {1900, 3}} {
		drawn := sketched(func() image.Image { return gradient(400) })(image.Pt(one.width, 90))
		requireSquares(t, drawn, image.Point{}, one.pixel, 90/one.pixel)
		if got := drawn.Bounds().Size(); got != image.Pt(one.width, 90) {
			t.Errorf("the picture has %v", got)
		}
	}
	tones := map[uint8]bool{}
	for tone := range 256 {
		tones[fewerTones(uint8(tone))] = true
	}
	if len(tones) != 32 || fewerTones(0) != 0 || fewerTones(255) != 255 {
		t.Errorf("there are %d tones, from %d to %d", len(tones), fewerTones(0), fewerTones(255))
	}
}

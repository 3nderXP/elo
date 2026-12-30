package icon_test

import (
	"errors"
	"image"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/3nderXP/elo/internal/icon"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/platform"
	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/storage"
)

func newPortraits(t *testing.T) (icon.Portraits, storage.Home) {
	t.Helper()
	home := storage.Home(filepath.Join(t.TempDir(), "elo"))
	library := instance.NewLibrary(home, time.Now)
	_, err := settings.Initialize(home, t.TempDir())
	if err == nil {
		err = library.Create("castle", "", "")
	}
	if err != nil {
		t.Fatal(err)
	}
	return icon.NewPortraits(home, library, platform.Files{}), home
}

func writeImage(t *testing.T, content []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "image")
	if err := os.WriteFile(path, content, 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestChosenImageIsAReducedCopy(t *testing.T) {
	portraits, home := newPortraits(t)
	original := writeImage(t, drawing(t, image.Pt(2000, 1000)))
	if err := portraits.Choose("castle", original); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(original); err != nil {
		t.Fatal(err)
	}
	if picture, err := portraits.Read("castle"); err != nil || picture.Bounds().Dx() != picture.Bounds().Dy() {
		t.Errorf("read %v, %v", picture, err)
	}
	stored, err := os.Open(home.InstanceIcon("castle"))
	if err != nil {
		t.Fatal(err)
	}
	defer stored.Close()
	if size, format, err := image.DecodeConfig(stored); err != nil || size.Width != 512 || size.Height != 256 || format != "png" {
		t.Errorf("stored %dx%d %s, %v", size.Width, size.Height, format, err)
	}
	if portraits.ChosenAt("castle").IsZero() {
		t.Error("nobody can tell that there is an image")
	}
}

func TestRemovedImageLeavesTheInstance(t *testing.T) {
	portraits, home := newPortraits(t)
	if err := portraits.Choose("castle", writeImage(t, drawing(t, image.Pt(8, 8)))); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := portraits.Remove("castle"); err != nil {
			t.Fatal(err)
		}
	}
	if !portraits.ChosenAt("castle").IsZero() {
		t.Error("the image is still there")
	}
	if _, err := os.Stat(home.InstanceDirectory("castle")); err != nil {
		t.Error(err)
	}
}

func TestRefusedImageKeepsThePreviousOne(t *testing.T) {
	portraits, _ := newPortraits(t)
	if err := portraits.Choose("castle", writeImage(t, drawing(t, image.Pt(8, 8)))); err != nil {
		t.Fatal(err)
	}
	before := portraits.ChosenAt("castle")
	is := func(expected any) func(error) bool {
		return func(err error) bool { return errors.As(err, expected) }
	}
	tests := map[string]struct {
		path    string
		matches func(error) bool
	}{
		"missing":   {filepath.Join(t.TempDir(), "missing.png"), is(new(storage.FileNotFoundError))},
		"text":      {writeImage(t, []byte("not an image")), is(new(icon.NotAnImageError))},
		"broken":    {writeImage(t, drawing(t, image.Pt(64, 64))[:60]), is(new(icon.NotAnImageError))},
		"directory": {t.TempDir(), is(new(icon.NotAnImageError))},
		"too large": {writeImage(t, drawing(t, image.Pt(4097, 1))), is(new(icon.TooLargeError))},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			if err := portraits.Choose("castle", test.path); !test.matches(err) {
				t.Errorf("got %v", err)
			}
		})
	}
	if !portraits.ChosenAt("castle").Equal(before) {
		t.Error("the previous image changed")
	}
	var unknown instance.NotFoundError
	if err := portraits.Remove("tower"); !errors.As(err, &unknown) {
		t.Errorf("unknown instance: %v", err)
	}
}

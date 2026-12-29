package album_test

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/png"
	"io"
	"slices"
	"sync"
	"testing"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/album"
	"github.com/3nderXP/elo/internal/icon"
)

// catalog has pictures by address. One without projects has no internet.
type catalog struct {
	projects []addon.Project
	contents map[string][]byte
}

func (c catalog) Projects(context.Context, []string) ([]addon.Project, error) {
	if c.projects == nil {
		return nil, errors.New("offline")
	}
	return c.projects, nil
}

func (c catalog) Download(_ context.Context, address string, destination io.Writer) error {
	content, found := c.contents[address]
	if !found {
		return errors.New("not found")
	}
	_, err := destination.Write(content)
	return err
}

func drawing(t *testing.T, size image.Point) []byte {
	t.Helper()
	var content bytes.Buffer
	if err := png.Encode(&content, image.NewRGBA(image.Rectangle{Max: size})); err != nil {
		t.Fatal(err)
	}
	return content.Bytes()
}

func TestFindLooksInEachProvider(t *testing.T) {
	night := []addon.Picture{{Address: "night"}}
	reader := album.NewReader(icon.Catalogs{
		"modrinth": catalog{projects: []addon.Project{{ID: "AAAA", Slug: "sodium", Pictures: night}, {ID: "BBBB", Slug: "api"}}},
		"ftb":      catalog{},
	})
	keys := []addon.Key{"modrinth:AAAA", "modrinth:sodium", "modrinth:BBBB", "ftb:7", "unknown:1"}
	found, err := reader.Find(t.Context(), keys)
	if err == nil {
		t.Error("does not tell that a provider did not answer")
	}
	if len(found) != 2 || !slices.Equal(found["modrinth:AAAA"], night) || !slices.Equal(found["modrinth:sodium"], night) {
		t.Errorf("found %+v", found)
	}
}

func TestPictureThatFailsDoesNotStopTheOthers(t *testing.T) {
	reader := album.NewReader(icon.Catalogs{"modrinth": catalog{contents: map[string][]byte{
		"small": drawing(t, image.Pt(30, 20)), "large": drawing(t, image.Pt(3200, 1600)), "text": []byte("not a picture"), "endless": make([]byte, 17<<20),
	}}})
	var mutex sync.Mutex
	arrived := map[string]image.Point{}
	reader.Fetch(t.Context(), "modrinth:AAAA", []string{"small", "large", "text", "endless", "missing"}, func(address string, picture image.Image) {
		mutex.Lock()
		defer mutex.Unlock()
		arrived[address] = image.Point{}
		if picture != nil {
			arrived[address] = picture.Bounds().Size()
		}
	})
	want := map[string]image.Point{"small": {X: 30, Y: 20}, "large": {X: 1600, Y: 800}, "text": {}, "endless": {}, "missing": {}}
	for address, size := range want {
		if got, isTold := arrived[address]; !isTold || got != size {
			t.Errorf("%s arrived with %v, want %v", address, got, size)
		}
	}
}

func TestPicturesOfAnUnknownProviderAreTold(t *testing.T) {
	told := 0
	album.NewReader(nil).Fetch(t.Context(), "modrinth:AAAA", []string{"one"}, func(_ string, picture image.Image) {
		told++
		if picture != nil {
			t.Error("there is a picture without a provider")
		}
	})
	if told != 1 {
		t.Errorf("told %d times", told)
	}
}

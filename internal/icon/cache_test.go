package icon_test

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/icon"
	"github.com/3nderXP/elo/internal/storage"
)

// catalog has icons by address, and counts what it is asked for.
type catalog struct {
	projects  []addon.Project
	contents  map[string][]byte
	mutex     sync.Mutex
	questions int
	downloads []string
}

func (c *catalog) Projects(_ context.Context, ids []string) ([]addon.Project, error) {
	c.questions++
	if c.projects == nil {
		return nil, errors.New("offline")
	}
	return c.projects, nil
}

func (c *catalog) Download(_ context.Context, address string, destination io.Writer) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.downloads = append(c.downloads, address)
	content, found := c.contents[address]
	if !found {
		return errors.New("offline")
	}
	_, err := destination.Write(content)
	return err
}

func drawing(t *testing.T, size image.Point) []byte {
	t.Helper()
	source := image.NewRGBA(image.Rectangle{Max: size})
	for i := range source.Pix {
		source.Pix[i] = 255
	}
	var content bytes.Buffer
	if err := png.Encode(&content, source); err != nil {
		t.Fatal(err)
	}
	return content.Bytes()
}

type fixture struct {
	*testing.T
	home    storage.Home
	catalog *catalog
	now     time.Time
}

func newFixture(t *testing.T) *fixture {
	return &fixture{T: t, home: storage.Home(t.TempDir()), now: time.Now(), catalog: &catalog{contents: map[string][]byte{}}}
}

// fetch returns every report in order.
func (f *fixture) fetch(wanted ...icon.Wanted) (map[addon.Key][]image.Image, error) {
	cache := icon.NewCache(f.home, icon.Catalogs{"modrinth": f.catalog}, func() time.Time { return f.now })
	reported := map[addon.Key][]image.Image{}
	var mutex sync.Mutex
	err := cache.Fetch(context.Background(), wanted, func(key addon.Key, picture image.Image) {
		mutex.Lock()
		defer mutex.Unlock()
		reported[key] = append(reported[key], picture)
	})
	return reported, err
}

func (f *fixture) requirePicture(reported []image.Image) {
	f.Helper()
	if len(reported) != 1 || reported[0] == nil {
		f.Fatalf("got %v, want one picture", reported)
	}
}

func TestIconIsDownloadedOnce(t *testing.T) {
	f := newFixture(t)
	f.catalog.contents["a.png"] = drawing(t, image.Pt(64, 64))
	wanted := icon.Wanted{Key: "modrinth:A", Address: "a.png"}
	for range 2 {
		reported, err := f.fetch(wanted)
		if err != nil {
			t.Fatal(err)
		}
		f.requirePicture(reported["modrinth:A"])
	}
	if len(f.catalog.downloads) != 1 || f.catalog.questions != 0 {
		t.Errorf("%d downloads and %d questions", len(f.catalog.downloads), f.catalog.questions)
	}
}

func TestAddressIsFoundWhenNotKnown(t *testing.T) {
	f := newFixture(t)
	f.catalog.contents["a.png"] = drawing(t, image.Pt(64, 64))
	f.catalog.projects = []addon.Project{{ID: "A", Slug: "sodium", IconAddress: "a.png"}, {ID: "B"}}
	reported, err := f.fetch(icon.Wanted{Key: "modrinth:A"}, icon.Wanted{Key: "modrinth:sodium"}, icon.Wanted{Key: "modrinth:B"})
	if err != nil || f.catalog.questions != 1 {
		t.Errorf("%d questions, %v", f.catalog.questions, err)
	}
	f.requirePicture(reported["modrinth:A"])
	f.requirePicture(reported["modrinth:sodium"])
	if got := reported["modrinth:B"]; len(got) != 1 || got[0] != nil {
		t.Errorf("a project without an icon got %v", got)
	}
	// It is also remembered that B has none.
	if _, err := f.fetch(icon.Wanted{Key: "modrinth:B"}); err != nil || f.catalog.questions != 1 {
		t.Errorf("%d questions, %v", f.catalog.questions, err)
	}
}

func TestIdsThatDifferByLetterCaseAreNotMixed(t *testing.T) {
	f := newFixture(t)
	f.catalog.contents["a.png"] = drawing(t, image.Pt(8, 8))
	f.catalog.contents["b.png"] = drawing(t, image.Pt(8, 8))
	if _, err := f.fetch(icon.Wanted{Key: "modrinth:AbC", Address: "a.png"}, icon.Wanted{Key: "modrinth:aBc", Address: "b.png"}); err != nil {
		t.Fatal(err)
	}
	entries, _ := os.ReadDir(f.home.IconsDirectory())
	names := map[string]bool{}
	for _, entry := range entries {
		names[strings.ToLower(entry.Name())] = true
	}
	if len(names) != 2 {
		t.Errorf("got %d files", len(names))
	}
}

func TestOldIconShowsWhileItIsRefreshed(t *testing.T) {
	f := newFixture(t)
	f.catalog.contents["a.png"] = drawing(t, image.Pt(64, 64))
	wanted := icon.Wanted{Key: "modrinth:A", Address: "a.png"}
	if _, err := f.fetch(wanted); err != nil {
		t.Fatal(err)
	}
	f.now = f.now.AddDate(0, 3, 0)
	delete(f.catalog.contents, "a.png")
	reported, err := f.fetch(wanted)
	if err == nil {
		t.Error("the failure was hidden")
	}
	f.requirePicture(reported["modrinth:A"])
}

func TestOneFailureDoesNotStopTheOthers(t *testing.T) {
	f := newFixture(t)
	f.catalog.contents["b.png"] = drawing(t, image.Pt(64, 64))
	reported, err := f.fetch(
		icon.Wanted{Key: "modrinth:A", Address: "missing.png"}, icon.Wanted{Key: "modrinth:C"},
		icon.Wanted{Key: "other:D"}, icon.Wanted{Key: "modrinth:B", Address: "b.png"},
	)
	if err == nil || len(reported) != 1 {
		t.Errorf("got %v, %v", reported, err)
	}
	f.requirePicture(reported["modrinth:B"])
}

func TestStrangeImagesAreRefused(t *testing.T) {
	huge := drawing(t, image.Pt(1, 1))
	// The width in the header of a PNG.
	copy(huge[16:20], []byte{0x7F, 0xFF, 0xFF, 0xFF})
	for name, content := range map[string][]byte{
		"text": []byte("<svg/>"), "cut": drawing(t, image.Pt(64, 64))[:40], "huge": huge,
		"large": append(drawing(t, image.Pt(8, 8)), make([]byte, 3<<20)...),
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			f.catalog.contents["a.png"] = content
			reported, err := f.fetch(icon.Wanted{Key: "modrinth:A", Address: "a.png"})
			if got := reported["modrinth:A"]; err != nil || len(got) != 1 || got[0] != nil {
				t.Errorf("got %v, %v", got, err)
			}
		})
	}
}

func TestOldestIconsLeaveAFullCache(t *testing.T) {
	f := newFixture(t)
	directory := f.home.IconsDirectory()
	if err := os.MkdirAll(directory, 0o755); err != nil {
		t.Fatal(err)
	}
	for i, name := range []string{"oldest", "newest"} {
		path := filepath.Join(directory, name)
		if err := os.WriteFile(path, nil, 0o644); err != nil {
			t.Fatal(err)
		}
		age := f.now.Add(time.Duration(i-5) * time.Hour)
		if err := errors.Join(os.Truncate(path, 40<<20), os.Chtimes(path, age, age)); err != nil {
			t.Fatal(err)
		}
	}
	f.catalog.contents["a.png"] = drawing(t, image.Pt(8, 8))
	if _, err := f.fetch(icon.Wanted{Key: "modrinth:A", Address: "a.png"}); err != nil {
		t.Fatal(err)
	}
	entries, _ := os.ReadDir(directory)
	if len(entries) != 2 || !slices.ContainsFunc(entries, func(entry os.DirEntry) bool { return entry.Name() == "newest" }) {
		t.Errorf("got %v", entries)
	}
}

func TestPictureKeepsItsProportions(t *testing.T) {
	picture, err := icon.Decode(drawing(t, image.Pt(200, 100)))
	if err != nil {
		t.Fatal(err)
	}
	size := picture.Bounds().Size()
	if size.X != size.Y {
		t.Errorf("got %v, want a square", size)
	}
	top, middle := picture.At(size.X/2, 0), picture.At(size.X/2, size.Y/2)
	if _, _, _, alpha := top.RGBA(); alpha != 0 || color.RGBAModel.Convert(middle) != (color.RGBA{255, 255, 255, 255}) {
		t.Errorf("got %v at the top and %v in the middle", top, middle)
	}
}

package lineup_test

import (
	"archive/zip"
	"bytes"
	"fmt"
	"slices"
	"testing"

	"github.com/3nderXP/elo/internal/lineup"
	"github.com/3nderXP/elo/internal/manifest"
)

func jar(t *testing.T, files map[string][]byte) []byte {
	t.Helper()
	var content bytes.Buffer
	archive := zip.NewWriter(&content)
	for name, text := range files {
		file, err := archive.Create(name)
		if err == nil {
			_, err = file.Write(text)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	return content.Bytes()
}

// carrier is a mod with another one inside of its file.
func carrier(t *testing.T, id, carried string) lineup.Member {
	t.Helper()
	inside := jar(t, map[string][]byte{"fabric.mod.json": fmt.Appendf(nil, `{"id": %q, "version": "1"}`, carried)})
	content := jar(t, map[string][]byte{
		"fabric.mod.json": fmt.Appendf(nil, `{"id": %q, "version": "1", "jars": [{"file": "inside.jar"}]}`, id),
		"inside.jar":      inside,
	})
	read, err := manifest.Read(bytes.NewReader(content), int64(len(content)))
	if err != nil {
		t.Fatal(err)
	}
	return lineup.Member{ID: id + ".jar", Name: id, Contents: read}
}

func TestMainNeedsLeaveOutWhoOnlyCarriesALibrary(t *testing.T) {
	mods := lineup.New(game, []lineup.Member{
		carrier(t, "menu", "library-part"),
		carrier(t, "library", "library-part"),
		fabric(t, "first", "1", `, "depends": {"library": "*"}`),
		fabric(t, "second", "1", `, "depends": {"library-part": "*"}`),
	})
	if needs := mods.Needs()["second.jar"]; !slices.Equal(needs, []string{"library.jar", "menu.jar"}) {
		t.Errorf("needs are %v", needs)
	}
	main := mods.MainNeeds()
	for _, user := range []string{"first.jar", "second.jar"} {
		if !slices.Equal(main[user], []string{"library.jar"}) {
			t.Errorf("the main needs of %s are %v", user, main[user])
		}
	}
}

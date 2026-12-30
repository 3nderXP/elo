package modpack_test

import (
	"context"
	"crypto/sha512"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/link"
	"github.com/3nderXP/elo/internal/modpack"
	"github.com/3nderXP/elo/internal/platform"
	"github.com/3nderXP/elo/internal/replica"
)

// Published knows the files that the host has.
func (h host) Published(_ context.Context, hashes []string) (map[string]string, error) {
	addresses := map[string]string{}
	for address, content := range h {
		sum := sha512.Sum512([]byte(content))
		if hash := hex.EncodeToString(sum[:]); slices.Contains(hashes, hash) {
			addresses[hash] = address
		}
	}
	return addresses, nil
}

func (w world) exporter(files host) modpack.Exporter {
	links := link.NewManager(w.home, w.library, platform.Files{})
	contents := replica.NewManager(w.home, w.library, links, platform.Files{})
	return modpack.NewExporter(w.home, w.library, contents, files, platform.Files{})
}

func (w world) fill() {
	w.t.Helper()
	contents := map[string]string{
		"mods/known.jar": "published", "mods/own.jar": "homemade", "mods/off.jar.disabled": "turned off", "config/a.toml": "settings",
		"shaderpacks/BSL.zip.txt": "settings of a shader", "addons.conf": "",
		"saves/world/level.dat": "world", "options.txt": "keys", "xaero/map": "map",
	}
	for file, content := range contents {
		if err := os.MkdirAll(filepath.Dir(w.path(file)), 0o755); err != nil {
			w.t.Fatal(err)
		}
		w.write(file, content)
	}
}

func requireNames(t *testing.T, got []string, want ...string) {
	t.Helper()
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestExportedModpackCanBeImported(t *testing.T) {
	files := host{trusted + "/project/known": "published", trusted + "/project/off": "turned off"}
	w := newWorld(t, files)
	w.create("1.21.1", "fabric")
	w.fill()
	path := filepath.Join(t.TempDir(), "adventure.mrpack")
	planned, err := w.exporter(files).PlanExport(t.Context(), modpack.Sharing{Instance: adventure, Path: path, LoaderVersion: "0.16.5"})
	if err != nil {
		t.Fatal(err)
	}
	requireNames(t, planned.Linked, "mods/known.jar", "mods/off.jar.disabled")
	requireNames(t, planned.Copied, "mods/own.jar")
	requireNames(t, planned.LeftOut, "saves", "xaero")
	if err := planned.Apply(t.Context(), ignoreProgress); err != nil {
		t.Fatal(err)
	}

	other := newWorld(t, files)
	if err := other.importPack(path); err != nil {
		t.Fatal(err)
	}
	other.requireContent("mods/known.jar", "published")
	other.requireContent("mods/own.jar", "homemade")
	other.requireContent("mods/off.jar.disabled", "turned off")
	other.requireContent("config/a.toml", "settings")
	other.requireContent("options.txt", "keys")
	for _, private := range []string{"saves/world", "xaero"} {
		if _, err := os.Lstat(other.path(private)); err == nil {
			t.Errorf("%s was shared", private)
		}
	}
	if version := other.library.LoaderVersion(adventure); version != "0.16.5" {
		t.Errorf("recorded the loader version %q", version)
	}
}

func TestExportIncludesWhatTheUserWants(t *testing.T) {
	w := newWorld(t, host{})
	w.create("1.21.1", "vanilla")
	w.fill()
	planned, err := w.exporter(host{}).PlanExport(t.Context(), modpack.Sharing{
		Instance: adventure, Path: filepath.Join(t.TempDir(), "adventure.mrpack"), Audience: instance.Everything,
	})
	if err != nil || len(planned.LeftOut) > 0 {
		t.Errorf("left out %v, %v", planned.LeftOut, err)
	}
}

func TestExportNeedsToKnowTheGame(t *testing.T) {
	tests := map[string]struct {
		target instance.Target
		want   error
	}{
		"no version":        {instance.Target{Loader: "fabric"}, modpack.VersionUnknownError{}},
		"no loader version": {instance.Target{Version: "1.21.1", Loader: "fabric"}, modpack.LoaderVersionNeededError{Loader: "fabric"}},
		"other loader":      {instance.Target{Version: "1.21.1", Loader: "rift"}, modpack.UnsupportedLoaderError{Loader: "rift"}},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t, host{})
			w.create(test.target.Version, test.target.Loader)
			_, err := w.exporter(host{}).PlanExport(t.Context(), modpack.Sharing{Instance: adventure, Path: filepath.Join(t.TempDir(), "x.mrpack")})
			if !errors.Is(err, test.want) {
				t.Errorf("got %v, want %v", err, test.want)
			}
		})
	}
}

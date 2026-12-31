package modpack_test

import (
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/3nderXP/elo/internal/modpack"
	"github.com/3nderXP/elo/internal/storage"
)

func openError(t *testing.T, path string) error {
	t.Helper()
	_, err := newWorld(t, host{}).manager.Open(path)
	return err
}

func TestUnsafePathsAreRefused(t *testing.T) {
	for _, path := range []string{
		"../escape.jar", "mods/../../escape.jar", "/etc/passwd", "mods//double.jar", "mods/./dot.jar",
		`mods\escape.jar`, "C:/mods/escape.jar", "mods/line\nbreak.jar", "",
	} {
		file := packed(path, "content", trusted+"/mod.jar")
		requireError[modpack.UnsafePathError](t, openError(t, archive(t, validIndex(file))))
	}
	for _, name := range []string{"overrides/../../escape.txt", "/overrides/escape.txt", `overrides\escape.txt`} {
		requireError[modpack.UnsafePathError](t, openError(t, archive(t, validIndex(), entry{name, "content"})))
	}
}

func TestRepeatedPathsAreRefused(t *testing.T) {
	repeated := entry{"overrides/config/a.txt", "content"}
	requireError[modpack.UnsafePathError](t, openError(t, archive(t, validIndex(), repeated, repeated)))

	requireError[modpack.UnsafePathError](t, openError(t, archive(t, validIndex(), repeated, entry{"overrides/config/A.txt", "content"})))

	file := packed("config/a.txt", "content", trusted+"/a.txt")
	requireError[modpack.CollisionError](t, openError(t, archive(t, validIndex(file, file))))
	requireError[modpack.CollisionError](t, openError(t, archive(t, validIndex(file), repeated)))
}

func TestPathsThatTheGameDoesNotUseAreRefused(t *testing.T) {
	for _, path := range []string{"mods", "launcher/start.sh", "Versions/game.jar", "a,b/data.json"} {
		file := packed(path, "content", trusted+"/file")
		requireError[modpack.UnsupportedPathError](t, openError(t, archive(t, validIndex(file))))
	}
}

func TestUntrustedAddressesAreRefused(t *testing.T) {
	file := packed("mods/mod.jar", "content", trusted+"/mod.jar", "https://evil.test/mod.jar")
	requireError[modpack.UntrustedAddressError](t, openError(t, archive(t, validIndex(file))))
}

func TestInvalidIndexesAreRefused(t *testing.T) {
	valid := func() packedFile { return packed("mods/mod.jar", "content", trusted+"/mod.jar") }
	for name, change := range map[string]map[string]any{
		"format":       {"formatVersion": 2},
		"game":         {"game": "chess"},
		"no name":      {"name": ""},
		"no version":   {"versionId": ""},
		"no minecraft": {"dependencies": map[string]string{"fabric-loader": "1"}},
		"two loaders":  {"dependencies": map[string]string{"minecraft": "1.21.1", "fabric-loader": "1", "forge": "1"}},
		"no address":   {"files": []packedFile{valid().with("downloads", []string{})}},
		"no hash":      {"files": []packedFile{valid().with("hashes", map[string]string{"sha1": "00"})}},
		"size":         {"files": []packedFile{valid().with("fileSize", -1)}},
		"environment":  {"files": []packedFile{valid().with("env", onClient("maybe"))}},
	} {
		t.Run(name, func(t *testing.T) {
			index := validIndex()
			maps.Copy(index, change)
			requireError[modpack.InvalidIndexError](t, openError(t, archive(t, index)))
		})
	}
}

func TestOtherFilesAreNotModpacks(t *testing.T) {
	directory := t.TempDir()
	for _, name := range []string{"damaged.mrpack", "pack.zip"} {
		path := filepath.Join(directory, name)
		if err := os.WriteFile(path, []byte("not a zip"), 0o644); err != nil {
			t.Fatal(err)
		}
		requireError[modpack.InvalidArchiveError](t, openError(t, path))
	}
	requireError[storage.FileNotFoundError](t, openError(t, filepath.Join(directory, "missing.mrpack")))
}

func TestDamagedOverrideIsRefused(t *testing.T) {
	path := archive(t, validIndex(), entry{"overrides/config/a.txt", strings.Repeat("content", 100)})
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	// The first entry starts after its header and its name.
	const header = 30
	content[header+len("overrides/config/a.txt")+4] ^= 0xff
	if err := os.WriteFile(path, content, 0o644); err != nil {
		t.Fatal(err)
	}
	requireError[modpack.InvalidArchiveError](t, openError(t, path))
}

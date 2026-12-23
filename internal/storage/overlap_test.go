package storage

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOverlap(t *testing.T) {
	root := t.TempDir()
	path := func(name string) string { return filepath.Join(root, filepath.FromSlash(name)) }
	for _, directory := range []string{"minecraft/config", "minecraft-other"} {
		if err := os.MkdirAll(path(directory), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(path("minecraft/config"), path("shortcut")); err != nil {
		t.Fatal(err)
	}

	tests := map[string]struct {
		other string
		want  bool
	}{
		"same directory":          {"minecraft", true},
		"inside":                  {"minecraft/config", true},
		"inside, not created yet": {"minecraft/config/new/elo", true},
		"inside, through a link":  {"shortcut/new", true},
		"contains it":             {"", true},
		"similar name":            {"minecraft-other", false},
		"beside, not created yet": {"elo", false},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			if Overlap(path("minecraft"), path(test.other)) != test.want || Overlap(path(test.other), path("minecraft")) != test.want {
				t.Errorf("want %v in both orders", test.want)
			}
		})
	}
}

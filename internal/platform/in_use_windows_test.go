package platform

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"

	"github.com/3nderXP/elo/internal/link"
)

// hold keeps a file open as Java does.
func hold(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		t.Fatal(err)
	}
	const shared = windows.FILE_SHARE_READ | windows.FILE_SHARE_WRITE
	handle, err := windows.CreateFile(name, windows.GENERIC_WRITE, shared, nil, windows.CREATE_ALWAYS, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = windows.CloseHandle(handle) })
}

func isInUseAt(err error, path string) bool {
	found, isUse := err.(link.InUseError)
	return isUse && found.Path == path
}

func TestCheckUnusedFindsWhatTheGameHasOpen(t *testing.T) {
	folder := t.TempDir()
	if resolved, err := filepath.EvalSymlinks(folder); err == nil {
		folder = resolved
	}
	mod, world := filepath.Join(folder, "mods", "sodium.jar"), filepath.Join(folder, "saves", "New World", "session.lock")
	hold(t, mod)
	hold(t, world)
	if err := (Files{}).CheckUnused(filepath.Join(folder, "mods")); !isInUseAt(err, mod) {
		t.Errorf("got %v", err)
	}
	linked := filepath.Join(t.TempDir(), "saves")
	if err := os.Symlink(filepath.Join(folder, "saves"), linked); err != nil {
		t.Fatal(err)
	}
	if err := (Files{}).CheckUnused(linked); !isInUseAt(err, world) {
		t.Errorf("through a link: got %v", err)
	}
	if err := (Files{}).CheckUnused(filepath.Join(folder, "config")); err != nil {
		t.Errorf("a missing folder: %v", err)
	}
	if err := (Files{}).CheckUnused(newTree(t)); err != nil {
		t.Errorf("a free folder: %v", err)
	}
}

func TestAFileInUseIsNamed(t *testing.T) {
	held := filepath.Join(t.TempDir(), "options.txt")
	hold(t, held)
	if err := (Files{}).Move(held, held+".bak"); !isInUseAt(err, held) {
		t.Errorf("move: got %v", err)
	}
	if err := (Files{}).Delete(held); !isInUseAt(err, held) {
		t.Errorf("delete: got %v", err)
	}
}

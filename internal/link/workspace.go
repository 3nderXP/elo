package link

import (
	"path/filepath"
	"slices"

	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/storage"
)

// workspace is where links are made: from .minecraft to Elo's home.
type workspace struct {
	home      storage.Home
	minecraft string
	active    instance.Name
	files     Files
	records   *records
	// ownerships tell which paths beside the standard folders are of each instance.
	ownerships instance.Ownerships
}

func (w workspace) source(name instance.Name, path Path) string {
	return filepath.Join(w.home.InstanceDirectory(string(name)), filepath.FromSlash(string(path)))
}

func (w workspace) place(path Path) string {
	return filepath.Join(w.minecraft, filepath.FromSlash(string(path)))
}

func (w workspace) backup(path Path) string {
	return filepath.Join(w.home.BackupsDirectory(), filepath.FromSlash(string(path))+backupSuffix)
}

// checkMinecraft refuses records made for another Minecraft directory. With them,
// the original files would be restored to the wrong place.
func (w workspace) checkMinecraft() error {
	recorded := w.records.madeFor()
	if recorded == "" || recorded == w.minecraft {
		return nil
	}
	paths, err := parsePaths(w.records.paths())
	if err != nil {
		return err
	}
	// A directory that was only renamed still has the links.
	if len(paths) == 0 || slices.ContainsFunc(paths, w.hasOwnLink) {
		return nil
	}
	return MinecraftChangedError{Recorded: recorded, Configured: w.minecraft}
}

func (w workspace) hasOwnLink(path Path) bool {
	at, err := w.inspect(path)
	return err == nil && at.occupant == ownLink
}

// checkOverlap refuses to replace something with a link to itself, or that
// contains Elo's home.
func (w workspace) checkOverlap(at location, name instance.Name) error {
	if at.occupant == ownLink {
		return nil
	}
	for _, other := range []string{string(w.home), w.source(name, at.path)} {
		if storage.Overlap(at.place, other) {
			return storage.OverlapError{Path: at.place, Other: other}
		}
	}
	return nil
}

// settleCollection comes first: while a path is recorded as linked, a file on its way out
// of .minecraft goes to the instance, and not to the backups.
func (w workspace) settleCollection(path Path) error {
	name, err := w.records.instanceAt(path)
	if err != nil {
		return err
	}
	if name == "" && w.records.wasMissing(w.active, path) {
		name = w.active
	}
	if name == "" {
		return nil
	}
	return w.files.SettleMove(w.place(path), w.source(name, path))
}

func (w workspace) settle(path Path) error {
	blocked, err := w.blockedParent(path)
	if err != nil || blocked != "" {
		return err
	}
	if err := w.settleCollection(path); err != nil {
		return err
	}
	if err := w.files.SettleMove(w.place(path), w.backup(path)); err != nil {
		return err
	}
	return w.files.SettleMove(w.backup(path), w.place(path))
}

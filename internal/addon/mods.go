package addon

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"golang.org/x/sync/errgroup"

	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/lineup"
	"github.com/3nderXP/elo/internal/manifest"
)

const modExtension = ".jar"

// modsIn reads what the mods of an instance say about themselves. Files with another
// extension are not loaded by the game.
func modsIn(directory string, registered registry) ([]lineup.Member, error) {
	entries, err := os.ReadDir(filepath.Join(directory, Mod.folder()))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	entries = slices.DeleteFunc(entries, func(entry fs.DirEntry) bool {
		return !strings.EqualFold(filepath.Ext(entry.Name()), modExtension) || entry.IsDir()
	})
	members := make([]lineup.Member, len(entries))
	var group errgroup.Group
	group.SetLimit(runtime.NumCPU())
	for i, entry := range entries {
		group.Go(func() (err error) {
			members[i], err = readMod(directory, File{Type: Mod, Name: entry.Name()}, registered)
			return err
		})
	}
	return members, group.Wait()
}

func readMod(directory string, file File, registered registry) (lineup.Member, error) {
	contents, isDamaged, err := readContents(file.in(directory))
	record, managed := registered.findByFile(file)
	if !managed {
		record = externalRecord(file, contents)
	}
	member := memberOf(record, contents)
	member.IsDamaged = isDamaged
	return member, err
}

// readContents tells a damaged file apart from one that cannot be opened.
func readContents(path string) (contents manifest.Contents, isDamaged bool, err error) {
	file, err := os.Open(path)
	// The name was listed, so it is a link to nothing.
	if errors.Is(err, fs.ErrNotExist) {
		return manifest.Contents{}, true, nil
	}
	if err != nil {
		return manifest.Contents{}, false, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return manifest.Contents{}, false, err
	}
	contents, err = manifest.Read(file, info.Size())
	return contents, err != nil, nil
}

// externalRecord describes a file that Elo does not manage. The key is not recorded.
func externalRecord(file File, contents manifest.Contents) Record {
	name := contents.Name
	if name == "" {
		name = file.Name
	}
	return Record{Name: name, ReleaseNumber: contents.Version, File: file}
}

// memberOf identifies an unmanaged file by its path.
func memberOf(record Record, contents manifest.Contents) lineup.Member {
	return lineup.Member{ID: memberID(record), Name: record.Name, Contents: contents}
}

func memberID(record Record) string {
	if record.Key != "" {
		return string(record.Key)
	}
	return record.File.String()
}

func gameOf(target instance.Instance) lineup.Game {
	needs := needsOf(target)
	return lineup.Game{Version: needs.MinecraftVersion, Loader: needs.Loader}
}

// lineupOf also returns the mods that Elo does not manage.
func (m Manager) lineupOf(target instance.Instance, registered registry) (lineup.Lineup, []Record, error) {
	members, err := modsIn(m.directory(target.Name), registered)
	if err != nil {
		return lineup.Lineup{}, nil, err
	}
	var external []Record
	for _, member := range members {
		if file, err := ParseFile(member.ID); err == nil {
			external = append(external, externalRecord(file, member.Contents))
		}
	}
	return lineup.New(gameOf(target), members), external, nil
}

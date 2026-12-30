package addon

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"golang.org/x/sync/errgroup"

	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/lineup"
	"github.com/3nderXP/elo/internal/manifest"
)

const modExtension = ".jar"

// roster has the mods of an instance, read once.
type roster struct {
	// playing has what the game opens, and everyone also has what is off.
	playing  lineup.Lineup
	everyone lineup.Lineup
	// resting has the mods that are off, by their identifiers.
	resting map[string]lineup.Member
	// external has the mods that Elo does not manage.
	external []Record
}

// modsIn reads what the mods of an instance say about themselves. Files with another
// extension are not loaded by the game.
func modsIn(directory string, registered registry) ([]File, []lineup.Member, error) {
	entries, err := os.ReadDir(filepath.Join(directory, Mod.folder()))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, nil, err
	}
	var files []File
	for _, entry := range entries {
		file := File{Type: Mod, Name: entry.Name()}
		if strings.EqualFold(filepath.Ext(file.On().Name), modExtension) && !entry.IsDir() {
			files = append(files, file)
		}
	}
	members := make([]lineup.Member, len(files))
	var group errgroup.Group
	group.SetLimit(runtime.NumCPU())
	for i, file := range files {
		group.Go(func() (err error) {
			members[i], err = readMod(directory, file, registered)
			return err
		})
	}
	return files, members, group.Wait()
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

func (m Manager) rosterOf(target instance.Instance, registered registry) (roster, error) {
	files, members, err := modsIn(m.directory(target.Name), registered)
	if err != nil {
		return roster{}, err
	}
	found := roster{resting: map[string]lineup.Member{}}
	var playing []lineup.Member
	for i, member := range members {
		if _, managed := registered.findByFile(files[i]); !managed {
			found.external = append(found.external, externalRecord(files[i], member.Contents))
		}
		if files[i].IsOff() {
			found.resting[member.ID] = member
			continue
		}
		playing = append(playing, member)
	}
	found.playing, found.everyone = lineup.New(gameOf(target), playing), lineup.New(gameOf(target), members)
	return found, nil
}

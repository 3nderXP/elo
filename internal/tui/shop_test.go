package tui

import (
	"archive/zip"
	"context"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"io"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/modpack"
)

// shop is a provider in memory.
type shop struct {
	projects []addon.Result
	releases map[string]addon.Release // the newest of each project
	// published has every release.
	published []addon.Release
	contents  map[string]string
	// asking protects the searches, because two may arrive together.
	asking   sync.Mutex
	searches []addon.Query
	// packVersion is the version of the next modpack.
	packVersion string
	// isSlow makes downloads wait until they are cancelled.
	isSlow bool
	// isOutdated means that nothing works with the version of an instance.
	isOutdated bool
	// problem is what searches answer, if any.
	problem error
}

func newShop() *shop {
	s := &shop{releases: map[string]addon.Release{}, contents: map[string]string{}, packVersion: "2.0"}
	s.publish(addon.Mod, "api", "api.jar")
	s.publish(addon.Mod, "sodium", "sodium.jar", "api")
	s.publish(addon.Shader, "bliss", "bliss.zip")
	return s
}

func (s *shop) publish(kind addon.Type, id, file string, needed ...string) {
	s.contents[file] = contentOf(file, needed...)
	s.add(kind, id, file, needed...)
}

// contentOf makes a mod with the name of its file. Other files have only their name.
func contentOf(file string, needed ...string) string {
	name, isMod := strings.CutSuffix(filepath.Base(file), ".jar")
	if !isMod {
		return file
	}
	var archive strings.Builder
	writer := zip.NewWriter(&archive)
	depends := map[string]string{}
	for _, id := range needed {
		depends[id] = "*"
	}
	content, err := writer.Create("fabric.mod.json")
	if err == nil {
		err = json.NewEncoder(content).Encode(map[string]any{
			"schemaVersion": 1, "id": strings.TrimSuffix(name, "-2"), "version": "1.0.0", "depends": depends,
		})
	}
	if err := errorsOf(err, writer.Close()); err != nil {
		panic(err)
	}
	return archive.String()
}

func (s *shop) add(kind addon.Type, id, file string, needed ...string) {
	s.projects = append(s.projects, addon.Result{
		Project:     addon.Project{ID: id, Slug: id, Name: strings.ToUpper(id), Type: kind},
		Description: "All about " + id, Downloads: 1_234_567,
	})
	s.release(id, "1.0", file, needed...)
}

// release makes a version the newest one of a project.
func (s *shop) release(id, number, file string, needed ...string) {
	content := s.contents[file]
	release := addon.Release{
		ID: id + "-" + number, ProjectID: id, Number: number, Changelog: "Everything about " + number,
		PublishedAt: time.Unix(int64(len(s.published)), 0),
		File:        addon.RemoteFile{Name: filepath.Base(file), Address: file, SHA512: hashOf(content), Size: int64(len(content))},
	}
	for _, project := range needed {
		release.Dependencies = append(release.Dependencies, addon.Dependency{ProjectID: project})
	}
	s.published = append(s.published, release)
	s.releases[id] = release
}

func hashOf(content string) string {
	hash := sha512.Sum512([]byte(content))
	return hex.EncodeToString(hash[:])
}

// publishPack adds a modpack with files that the shop also has.
func (s *shop) publishPack(t *testing.T, files ...string) {
	t.Helper()
	index := map[string]any{
		"formatVersion": 1, "game": "minecraft", "versionId": s.packVersion, "name": "Adventure",
		"dependencies": map[string]string{"minecraft": "1.20.1", "forge": "47"},
	}
	var described []any
	for _, name := range files {
		s.contents["https://shop/"+name] = contentOf(name)
		described = append(described, map[string]any{
			"path": "mods/" + name, "downloads": []string{"https://shop/" + name},
			"hashes": map[string]string{"sha512": hashOf(contentOf(name))},
		})
	}
	index["files"] = described
	var archive strings.Builder
	writer := zip.NewWriter(&archive)
	content, err := writer.Create("modrinth.index.json")
	if err == nil {
		err = json.NewEncoder(content).Encode(index)
	}
	if err := errorsOf(err, writer.Close()); err != nil {
		t.Fatal(err)
	}
	s.contents["adventure.mrpack"] = archive.String()
	s.add(addon.Modpack, "adventure", "adventure.mrpack")
}

func (s *shop) About() addon.About {
	return addon.About{Title: "Modrinth", Types: []addon.Type{addon.Mod, addon.ResourcePack, addon.Shader, addon.Modpack}}
}

func (s *shop) Search(_ context.Context, query addon.Query) (addon.Page, error) {
	s.asking.Lock()
	s.searches = append(s.searches, query)
	s.asking.Unlock()
	if s.problem != nil {
		return addon.Page{}, s.problem
	}
	var matches []addon.Result
	for _, result := range s.projects {
		isAsked := len(query.Only) == 0 || slices.Contains(query.Only, result.ID)
		if isAsked && result.Type == query.Type && strings.Contains(result.ID, query.Text) {
			matches = append(matches, result)
		}
	}
	first := min(query.Offset, len(matches))
	return addon.Page{Results: matches[first:min(first+query.Limit, len(matches))], Total: len(matches)}, nil
}

func (s *shop) Project(_ context.Context, id string) (addon.Project, error) {
	at := slices.IndexFunc(s.projects, func(result addon.Result) bool { return result.ID == id })
	if at < 0 {
		return addon.Project{}, addon.ProjectNotFoundError{Text: id}
	}
	return s.projects[at].Project, nil
}

func (s *shop) CompatibleReleases(_ context.Context, project addon.Project, needs addon.Needs) ([]addon.Release, error) {
	if s.isOutdated && needs != (addon.Needs{}) {
		return nil, nil
	}
	return []addon.Release{s.releases[project.ID]}, nil
}

func (s *shop) Releases(_ context.Context, ids []string) ([]addon.Release, error) {
	return s.releasesThat(func(release addon.Release) bool { return slices.Contains(ids, release.ID) }), nil
}

func (s *shop) releasesThat(isWanted func(addon.Release) bool) []addon.Release {
	var wanted []addon.Release
	for _, release := range s.published {
		if isWanted(release) {
			wanted = append(wanted, release)
		}
	}
	return wanted
}

func (s *shop) Projects(_ context.Context, ids []string) ([]addon.Project, error) {
	if s.problem != nil {
		return nil, s.problem
	}
	var wanted []addon.Project
	for _, result := range s.projects {
		if slices.Contains(ids, result.ID) {
			wanted = append(wanted, result.Project)
		}
	}
	return wanted, nil
}

func (s *shop) Identify(_ context.Context, hashes []string) (map[string]addon.Release, error) {
	identified := map[string]addon.Release{}
	for _, release := range s.published {
		if slices.Contains(hashes, release.File.SHA512) {
			identified[release.File.SHA512] = release
		}
	}
	return identified, nil
}

func (s *shop) Newest(ctx context.Context, hashes []string, _ addon.Needs, _ addon.Channel) (map[string]addon.Release, error) {
	newest, err := s.Identify(ctx, hashes)
	for hash, release := range newest {
		newest[hash] = s.releases[release.ProjectID]
	}
	return newest, err
}

func (s *shop) ReadPart(_ context.Context, address string, offset, length int64) ([]byte, error) {
	return []byte(s.contents[address][offset : offset+length]), nil
}

func (s *shop) Download(ctx context.Context, address string, destination io.Writer) error {
	if s.isSlow {
		<-ctx.Done()
		return ctx.Err()
	}
	_, err := io.WriteString(destination, s.contents[address])
	return err
}

// Published knows nothing, so every addon goes inside an exported modpack.
func (s *shop) Published(context.Context, []string) (map[string]string, error) { return nil, nil }

func (s *shop) Trusts(address string) bool                   { return strings.HasPrefix(address, "https://shop/") }
func (s *shop) Origin(address string) (modpack.Origin, bool) { return modpack.Origin{}, false }

package tui

import (
	"archive/zip"
	"context"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/modpack"
)

// shop is a provider in memory.
type shop struct {
	projects []addon.Result
	releases map[string]addon.Release // the newest of each project
	// published has every release.
	published []addon.Release
	contents  map[string]string
	searches  []addon.Query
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
	s.contents[file] = contentOf(file)
	s.add(kind, id, file, needed...)
}

// contentOf makes a mod with the name of its file. Other files have only their name.
func contentOf(file string) string {
	name, isMod := strings.CutSuffix(filepath.Base(file), ".jar")
	if !isMod {
		return file
	}
	var archive strings.Builder
	writer := zip.NewWriter(&archive)
	content, err := writer.Create("fabric.mod.json")
	if err == nil {
		_, err = fmt.Fprintf(content, `{"schemaVersion": 1, "id": %q, "version": "1.0.0"}`, strings.TrimSuffix(name, "-2"))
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
	s.searches = append(s.searches, query)
	if s.problem != nil {
		return addon.Page{}, s.problem
	}
	var matches []addon.Result
	for _, result := range s.projects {
		if result.Type == query.Type && strings.Contains(result.ID, query.Text) {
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

func (s *shop) CompatibleReleases(_ context.Context, project addon.Project, _ addon.Needs) ([]addon.Release, error) {
	if s.isOutdated {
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

func (u *user) path(name, file string) string {
	return filepath.Join(u.core.Home.InstanceDirectory(name), filepath.FromSlash(file))
}

func (u *user) requireFile(name, file string, exists bool) {
	u.Helper()
	_, err := os.Stat(u.path(name, file))
	if (err == nil) != exists {
		u.Errorf("%s in %s: %v, want it there: %v", file, name, err, exists)
	}
}

func (u *user) requireHides(text string) {
	u.Helper()
	if strings.Contains(u.screen(), text) {
		u.Errorf("%q should not be on the screen:\n%s", text, u.screen())
	}
}

// openInstance opens the window of the only instance.
func (u *user) openInstance() {
	u.Helper()
	u.press("enter", "o")
	u.requireSees("Actions", "Addons (")
}

// moveTo goes down the actions of the open instance until one of them.
func (u *user) moveTo(action string) {
	u.Helper()
	for range u.app.opening.actionsOfInstance() {
		if u.app.opening.labelOfAction() == action {
			return
		}
		u.press("down")
	}
	u.Fatalf("the instance does not offer %q", action)
}

// openSearch looks for addons for the only instance.
func (u *user) openSearch() {
	u.Helper()
	u.openInstance()
	u.moveTo("Add addons")
	u.press("enter")
}

func TestInstanceWindowShowsItsAreas(t *testing.T) {
	u := newUserWith(t, "pack")
	u.openInstance()
	u.requireSees("┌─ Instance", "Mod loader", "fabric", "▸ Actions", "Nothing here yet.", "Details")
	u.press("tab")
	u.requireSees("▸ Addons (0)")
	u.press("esc")
	u.requireHides("Actions")
}

func TestInstallWithDependenciesAndRemoveThem(t *testing.T) {
	u := newUserWith(t, "pack")
	u.openSearch()
	u.requireSees("Install in", "◂ pack ▸", "SODIUM", "1.2M")
	u.write("sodium")
	u.press("enter")
	u.requireSees("Results (1 of 1)", "All about sodium", "↓ Install")
	u.press("enter")
	u.requireSees("Install in pack?", "SODIUM 1.0 · download", "API 1.0 · download")
	u.press("enter")
	u.requireSees("SODIUM is installed in pack.")
	u.requireFile("pack", "mods/sodium.jar", true)
	u.requireFile("pack", "mods/api.jar", true)

	u.press("esc")
	u.requireSees("Addons (2)", "SODIUM", "└─ Used by 1")
	u.press("tab", "down")
	u.requireSees("You installed it.")
	u.press("delete")
	u.requireSees("Nothing else needs these", "API", "Only this one", "▸ Cancel ◂")
	u.clickOn("✓ Remove")
	u.requireFile("pack", "mods/sodium.jar", false)
	u.requireFile("pack", "mods/api.jar", false)
	u.requireSees("Addons (0)", "Removed together: API")
}

func TestInstalledAddonIsNotInstalledAgain(t *testing.T) {
	u := newUserWith(t, "pack")
	u.openSearch()
	u.write("sodium")
	u.press("enter", "enter", "enter")
	u.requireSees("SODIUM is installed in pack.", "✓ Already installed")
	showedProgress := false
	u.whileWorking = func() { showedProgress = true }
	u.press("enter")
	u.requireSees("The mod SODIUM is already in pack", "downloaded.")
	if u.requireHides("Done!"); showedProgress {
		t.Error("showed a download that does not exist")
	}
}

func TestInstalledShaderDoesNotAskForItsMod(t *testing.T) {
	u := newUserWith(t, "pack")
	u.openSearch()
	u.press("shift+tab", "right", "right", "down", "enter", "tab", "enter", "enter")
	u.requireFile("pack", "shaderpacks/bliss.zip", true)
	u.press("enter")
	u.requireSees("The shader BLISS is already in pack")
}

func TestModInVanillaIsExplainedButAllowed(t *testing.T) {
	u := newUserWith(t)
	if err := u.core.Library.Create("plain", "1.21.1", instance.Vanilla); err != nil {
		t.Fatal(err)
	}
	u.do(u.app.load())
	u.openSearch()
	u.write("sodium")
	u.press("enter", "enter")
	u.requireSees("Install in plain?", "▲", "vanilla")
	u.press("enter")
	u.requireFile("plain", "mods/sodium.jar", true)
}

func TestSearchFieldTakesTheShortcuts(t *testing.T) {
	u := newUserWith(t, "pack")
	u.press("down", "enter")
	u.write("quit-x?")
	if u.left {
		t.Fatal("typing left Elo")
	}
	u.requireSees("quit-x?")
	u.press("esc")
	u.requireHides("Install in")
}

func TestShaderAsksForItsMod(t *testing.T) {
	u := newUserWith(t, "pack")
	u.openSearch()
	u.press("shift+tab", "right", "right", "down")
	u.requireSees("BLISS")
	u.press("enter")
	u.requireSees("Shader mod", "◂ Iris ▸")
	u.press("tab", "enter")
	u.requireSees("Install in pack?")
	u.press("enter")
	u.requireFile("pack", "shaderpacks/bliss.zip", true)
}

func TestResultsLoadWhileScrolling(t *testing.T) {
	u := newUserWith(t)
	for i := range 45 {
		u.shop.publish(addon.ResourcePack, fmt.Sprintf("textures%02d", i), fmt.Sprintf("textures%02d.zip", i))
	}
	u.press("down", "enter", "shift+tab", "right", "down")
	u.requireSees("Results (20 of 45)", "To install it, choose an instance")
	u.press("pgdown", "pgdown")
	u.requireSees("Results (40 of 45)")
	u.press("pgdown", "pgdown")
	u.requireSees("Results (45 of 45)")
	if last := u.shop.searches[len(u.shop.searches)-1]; last.Offset != 40 {
		t.Errorf("last search is %+v", last)
	}
}

func TestImportModpackFromTheSearch(t *testing.T) {
	u := newUserWith(t)
	u.shop.publishPack(t, "a.jar", "b.jar")
	u.press("down", "enter", "shift+tab", "left", "down")
	u.requireSees("ADVENTURE", "+ Create instance")
	u.press("enter", "enter", "enter")
	u.requireSees("Adventure (2.0)", "Minecraft 1.20.1 (forge)", "Files to download: 2")
	u.press("enter")
	u.requireSees("Modpack installed into instance:", "If your launcher does not have Forge,")
	u.requireFile("adventure", "mods/a.jar", true)
	u.requireNoLeftovers()
}

func TestRefusedModpackLeavesNothing(t *testing.T) {
	u := newUserWith(t)
	u.shop.publishPack(t, "a.jar")
	u.press("down", "enter", "shift+tab", "left", "down", "enter", "enter", "enter")
	u.requireSees("Files to download: 1")
	u.press("esc")
	u.requireNoLeftovers()
	u.requireFile("adventure", "", false)
}

func (u *user) requireNoLeftovers() {
	u.Helper()
	left, err := filepath.Glob(filepath.Join(u.core.Home.InstancesDirectory(), ".elo-*"))
	if err != nil || len(left) > 0 {
		u.Errorf("left behind: %q, %v", left, err)
	}
}

func TestImportModpackFile(t *testing.T) {
	u := newUserWith(t)
	u.shop.publishPack(t, "a.jar")
	path := filepath.Join(t.TempDir(), "adventure.mrpack")
	if err := os.WriteFile(path, []byte(u.shop.contents["adventure.mrpack"]), 0o644); err != nil {
		t.Fatal(err)
	}
	u.press("enter")
	u.clickOn("↓ Import file")
	u.write("mine")
	u.press("tab")
	u.send(tea.PasteMsg{Content: "'" + path + "'"})
	u.press("enter", "enter")
	u.requireSees("Install this modpack in instance 'mine'?")
	u.press("enter")
	u.requireFile("mine", "mods/a.jar", true)
}

func TestDownloadCanBeCancelled(t *testing.T) {
	u := newUserWith(t, "pack")
	u.openSearch()
	u.press("enter", "down", "enter")
	u.requireSees("Install in pack?")
	u.shop.isSlow = true
	u.whileWorking = func() {
		u.requireSees("Downloading", "0/2", "▸ Cancel ◂")
		u.press("esc")
	}
	u.press("enter")
	u.requireSees("Cancelled", "Nothing was changed.")
	u.requireFile("pack", "mods/sodium.jar", false)
	if left, _ := filepath.Glob(u.path("pack", ".elo-*")); len(left) > 0 {
		t.Errorf("left behind: %q", left)
	}
}

func TestManageAFileAddedByHand(t *testing.T) {
	u := newUserWith(t, "pack")
	if err := os.WriteFile(u.path("pack", "mods/mine.jar"), []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}
	u.openInstance()
	u.requireSees("mine.jar", "by hand", "You put this file here.")
	u.press("tab", "enter")
	u.requireSees("Let Elo take care of this file?")
	u.press("enter")
	u.requireSees("installed", "You installed it.")
}

func TestChangeVersionFromTheInstance(t *testing.T) {
	u := newUserWith(t, "pack")
	u.openInstance()
	u.clickOn("Change game version")
	u.requireSees("New Minecraft version")
	u.write("9")
	u.press("tab", "tab", "enter")
	u.requireSees("1.21.1 → 1.21.19", "Nothing here yet.")
	u.press("enter")
	if found, err := u.core.Library.Find("pack"); err != nil || found.MinecraftVersion != "1.21.19" {
		t.Errorf("instance is %+v, %v", found, err)
	}
	u.requireSees("1.21.19")
}

func TestWindowOfARemovedInstanceCloses(t *testing.T) {
	u := newUserWith(t, "pack")
	u.openInstance()
	u.clickOn("Delete instance")
	u.press("left", "enter")
	u.requireHides("Actions")
	if instances, err := u.core.Library.List(); err != nil || len(instances) != 0 {
		t.Errorf("instances are %v, %v", instances, err)
	}
}

func TestDoubleClickOpensTheInstance(t *testing.T) {
	u := newUserWith(t, "pack")
	u.press("enter")
	u.clickOn("▸ pack")
	u.clickOn("▸ pack")
	u.requireSees("Actions")
}

func TestSmallTerminalShowsOneAreaAtATime(t *testing.T) {
	u := newUserWith(t, instance.Name("pack"))
	u.app.Update(tea.WindowSizeMsg{Width: 60, Height: 20})
	u.openInstanceInSmallTerminal()
	u.requireHides("Addons (")
	u.press("tab")
	u.requireSees("Addons (0)")
	u.requireHides("Actions")
}

func (u *user) openInstanceInSmallTerminal() {
	u.Helper()
	u.press("enter", "o")
	u.requireSees("Actions")
}

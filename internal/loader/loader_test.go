package loader_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/launcher"
	"github.com/3nderXP/elo/internal/loader"
	"github.com/3nderXP/elo/internal/platform"
	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/storage"
)

var (
	official = launcher.Launcher{Name: "Minecraft Launcher", ListsInstallations: true}
	legacy   = launcher.Launcher{Name: "Legacy Launcher"}
	prism    = launcher.Launcher{Name: "Prism Launcher", HasProfiles: true}
	target   = instance.Target{Version: "26.1.2", Loader: "fabric"}
)

const newest = "versions/fabric-loader-0.20.1-26.1.2/fabric-loader-0.20.1-26.1.2.json"

// published has the releases of a loader, and changes its answer for the tests of failures.
type published struct {
	releases []loader.Release
	answer   string
	failure  error
}

func (p *published) Releases(context.Context, instance.MinecraftVersion) ([]loader.Release, error) {
	return p.releases, p.failure
}

func (p *published) Description(_ context.Context, game instance.MinecraftVersion, release string) ([]byte, error) {
	if p.answer != "" {
		return []byte(p.answer), p.failure
	}
	return []byte(describe(string(game), release)), p.failure
}

func describe(game, release string) string {
	return `{"id":"fabric-loader-` + release + `-` + game + `","inheritsFrom":"` + game + `","mainClass":"Knot",
		"libraries":[{"name":"org.ow2.asm:asm:9.10.1"},{"name":"net.fabricmc:fabric-loader:` + release + `"}]}`
}

type place struct {
	*testing.T
	minecraft string
	publisher *published
	manager   loader.Manager
}

func newPlace(t *testing.T, files map[string]string) place {
	t.Helper()
	home, minecraft := storage.Home(filepath.Join(t.TempDir(), "elo")), t.TempDir()
	if _, err := settings.Initialize(home, minecraft); err != nil {
		t.Fatal(err)
	}
	publisher := &published{releases: []loader.Release{
		{Version: "0.9.3", IsStable: true}, {Version: "0.21.0-beta.1"}, {Version: "0.20.1", IsStable: true}, {Version: "0.1.0.50", IsStable: true},
	}}
	now := func() time.Time { return time.Date(2026, 12, 28, 7, 0, 0, 0, time.UTC) }
	p := place{T: t, minecraft: minecraft, publisher: publisher}
	p.manager = loader.NewManager(home, loader.Publishers{"fabric": publisher}, platform.Files{}, now)
	for path, content := range files {
		p.put(path, content)
	}
	return p
}

func (p place) put(path, content string) {
	p.Helper()
	path = filepath.Join(p.minecraft, path)
	if err := errors.Join(os.MkdirAll(filepath.Dir(path), 0o755), os.WriteFile(path, []byte(content), 0o640)); err != nil {
		p.Fatal(err)
	}
}

func (p place) read(path string) string {
	p.Helper()
	content, err := os.ReadFile(filepath.Join(p.minecraft, path))
	if err != nil {
		p.Fatal(err)
	}
	return string(content)
}

func (p place) modeOf(path string) os.FileMode {
	p.Helper()
	description, err := os.Stat(filepath.Join(p.minecraft, path))
	if err != nil {
		p.Fatal(err)
	}
	return description.Mode()
}

func (p place) mustInstall(release string, chosen launcher.Launcher) {
	p.Helper()
	planned := p.manager.Plan(target, release, chosen)
	if !planned.IsNeeded() {
		p.Fatal("nothing to install")
	}
	if err := p.manager.Install(p.Context(), planned); err != nil {
		p.Fatal(err)
	}
	if p.manager.Plan(target, release, chosen).IsNeeded() {
		p.Error("it is still needed after the installation")
	}
}

func TestPlanKnowsWhatEachLauncherHas(t *testing.T) {
	const id = "versions/Fabric 26.1.2/Fabric 26.1.2.json"
	joined := `{"id":"Fabric 26.1.2","jar":"26.1.2","libraries":[{"name":"net.fabricmc:fabric-loader:0.19.2"}]}`
	listed := func(version string) string { return `{"profiles":{"mine":{"lastVersionId":"` + version + `"}}}` }
	for name, test := range map[string]struct {
		files   map[string]string
		target  instance.Target
		release string
		chosen  launcher.Launcher
		want    bool
	}{
		"nothing":                       {target: target, chosen: legacy, want: true},
		"only the game":                 {files: map[string]string{"versions/26.1.2/26.1.2.json": `{"id":"26.1.2"}`}, target: target, chosen: legacy, want: true},
		"installed by another launcher": {files: map[string]string{id: joined}, target: target, chosen: legacy},
		"older than the modpack needs":  {files: map[string]string{id: joined}, target: target, release: "0.20.0", chosen: legacy, want: true},
		"newer than the modpack needs":  {files: map[string]string{id: joined}, target: target, release: "0.9.0", chosen: legacy},
		"for another version":           {files: map[string]string{id: strings.ReplaceAll(joined, "26.1.2", "26.4")}, target: target, chosen: legacy, want: true},
		"not in the list":               {files: map[string]string{id: joined, "launcher_profiles.json": listed("26.1.2")}, target: target, chosen: official, want: true},
		"in the list":                   {files: map[string]string{id: joined, "launcher_profiles.json": listed("Fabric 26.1.2")}, target: target, chosen: official},
		"no list yet":                   {files: map[string]string{id: joined}, target: target, chosen: official},
		"a list of another launcher":    {files: map[string]string{id: joined, "launcher_profiles.json": listed("26.1.2")}, target: target, chosen: legacy},
		"launcher with profiles":        {target: target, chosen: prism},
		"without mods":                  {target: instance.Target{Version: "26.1.2", Loader: instance.Vanilla}, chosen: legacy},
		"loader with an installer":      {target: instance.Target{Version: "26.1.2", Loader: "neoforge"}, chosen: legacy},
		"unknown version":               {target: instance.Target{Version: instance.UnknownVersion, Loader: "fabric"}, chosen: legacy},
	} {
		t.Run(name, func(t *testing.T) {
			p := newPlace(t, test.files)
			if got := p.manager.Plan(test.target, test.release, test.chosen).IsNeeded(); got != test.want {
				t.Errorf("needed: %t, want %t", got, test.want)
			}
		})
	}
}

func TestInstallsTheNewestStableRelease(t *testing.T) {
	p := newPlace(t, nil)
	p.mustInstall("", legacy)
	if got := p.read(newest); got != describe("26.1.2", "0.20.1") {
		t.Errorf("the file is not the published one: %s", got)
	}
	if entries, _ := os.ReadDir(p.minecraft); len(entries) != 1 {
		t.Errorf("something else was created: %v", entries)
	}
}

func TestInstallsTheReleaseOfTheModpack(t *testing.T) {
	p := newPlace(t, nil)
	p.mustInstall("0.16.5", legacy)
	p.read("versions/fabric-loader-0.16.5-26.1.2/fabric-loader-0.16.5-26.1.2.json")
}

func TestTheListOfTheLauncherKeepsEverythingElse(t *testing.T) {
	const list = "launcher_profiles.json"
	before := `{"version": 3, "clientToken": "secret", "big": 12345678901234567890,
		"profiles": {"mine": {"name": "Mine <3 & more", "gameDir": "/games", "lastVersionId": "latest-release", "new": [1]}},
		"settings": {"keepLauncherOpen": true}}`
	p := newPlace(t, map[string]string{list: before})
	mode := p.modeOf(list)
	p.mustInstall("", official)

	after := p.read(list)
	for _, want := range []string{"12345678901234567890", "Mine <3 & more"} {
		if !strings.Contains(after, want) {
			t.Errorf("%q is not in %s", want, after)
		}
	}
	var got, original map[string]any
	if err := errors.Join(json.Unmarshal([]byte(after), &got), json.Unmarshal([]byte(before), &original)); err != nil {
		t.Fatal(err)
	}
	installations := got["profiles"].(map[string]any)
	added := installations["fabric-loader-26.1.2"].(map[string]any)
	if added["lastVersionId"] != "fabric-loader-0.20.1-26.1.2" || added["type"] != "custom" || added["lastUsed"] != "2026-12-28T07:00:00.000Z" {
		t.Errorf("added %v", added)
	}
	delete(installations, "fabric-loader-26.1.2")
	wanted, _ := json.Marshal(original)
	if left, _ := json.Marshal(got); string(left) != string(wanted) {
		t.Errorf("got %s, want %s", left, wanted)
	}
	if got := p.modeOf(list); got != mode {
		t.Errorf("the permissions changed from %v to %v", mode, got)
	}
}

func TestAnInstallationWithTheSameNameOnlyChangesItsVersion(t *testing.T) {
	const list = "launcher_profiles.json"
	p := newPlace(t, map[string]string{list: `{"profiles":{"fabric-loader-26.1.2":{"name":"Renamed","icon":"Grass","lastVersionId":"gone"}}}`})
	p.mustInstall("", official)
	got := strings.Join(strings.Fields(p.read(list)), "")
	if want := `{"icon":"Grass","lastVersionId":"fabric-loader-0.20.1-26.1.2","name":"Renamed"}`; !strings.Contains(got, want) {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestAddsToTheListWhatIsAlreadyInstalled(t *testing.T) {
	p := newPlace(t, map[string]string{newest: describe("26.1.2", "0.20.1"), "launcher_profiles.json": `{"profiles":null}`})
	p.publisher.failure = errors.New("no internet")
	p.mustInstall("", official)
}

func TestAFailureLeavesTheFilesAsTheyWere(t *testing.T) {
	const list = "launcher_profiles.json"
	for name, test := range map[string]struct {
		files   map[string]string
		publish published
		want    any
	}{
		"no internet":          {publish: published{failure: errors.New("offline")}},
		"no release":           {publish: published{}, want: new(loader.NoReleaseError)},
		"not a description":    {publish: published{answer: "<html>"}, want: new(loader.InvalidDescriptionError)},
		"another folder":       {publish: published{answer: strings.Replace(describe("26.1.2", "0.20.1"), "fabric-loader-0", "../../fabric-0", 1)}, want: new(loader.InvalidDescriptionError)},
		"another version":      {publish: published{answer: describe("26.4", "0.20.1")}, want: new(loader.InvalidDescriptionError)},
		"a file is in the way": {files: map[string]string{newest: "damaged"}, publish: published{}, want: new(loader.OccupiedError)},
	} {
		t.Run(name, func(t *testing.T) {
			p := newPlace(t, map[string]string{list: "{}"})
			for path, content := range test.files {
				p.put(path, content)
			}
			if name != "no release" {
				test.publish.releases = p.publisher.releases
			}
			*p.publisher = test.publish
			err := p.manager.Install(t.Context(), p.manager.Plan(target, "", official))
			if _, isExplained := errors.AsType[loader.NotInstalledError](err); !isExplained {
				t.Fatalf("got %v, want NotInstalledError", err)
			}
			if test.want != nil && !errors.As(err, test.want) {
				t.Errorf("got %v, want %T", err, test.want)
			}
			if got := p.read(list); got != "{}" {
				t.Errorf("the list changed: %s", got)
			}
			if test.files != nil && p.read(newest) != "damaged" {
				t.Error("a file of somebody else was replaced")
			}
		})
	}
}

func TestADamagedListIsNotReplaced(t *testing.T) {
	const list = "launcher_profiles.json"
	p := newPlace(t, map[string]string{list: `{"accessToken": "secret", `})
	err := p.manager.Install(t.Context(), p.manager.Plan(target, "", official))
	if err == nil || strings.Contains(err.Error(), "secret") {
		t.Errorf("got %v", err)
	}
	if got := p.read(list); got != `{"accessToken": "secret", ` {
		t.Errorf("the list changed: %s", got)
	}
}

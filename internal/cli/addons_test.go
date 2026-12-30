package cli

import (
	"archive/zip"
	"context"
	"crypto/sha512"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/i18n"
)

// fakeProvider has two mods: "sodium" needs "api".
type fakeProvider struct{}

func (fakeProvider) About() addon.About {
	return addon.About{Title: "Modrinth", Types: []addon.Type{addon.Mod, addon.ResourcePack, addon.Shader, addon.Modpack}}
}

// packProvider only has modpacks.
type packProvider struct{ fakeProvider }

func (packProvider) About() addon.About {
	return addon.About{Title: "Packs", Types: []addon.Type{addon.Modpack}}
}

func (fakeProvider) Search(_ context.Context, query addon.Query) (addon.Page, error) {
	if query.Text == "nothing" {
		return addon.Page{}, nil
	}
	sodium, _ := fakeProvider{}.Project(context.Background(), "sodium")
	return addon.Page{Results: []addon.Result{{Project: sodium, Downloads: query.Limit}}}, nil
}

func (fakeProvider) Project(_ context.Context, id string) (addon.Project, error) {
	return addon.Project{ID: id, Slug: id, Name: strings.ToUpper(id), Type: addon.Mod}, nil
}

// emptyVersion is a version of the game that has no addons yet.
const emptyVersion = "26.4"

func (fakeProvider) CompatibleReleases(_ context.Context, project addon.Project, needs addon.Needs) ([]addon.Release, error) {
	if needs.MinecraftVersion == emptyVersion {
		return nil, nil
	}
	file, content := project.ID+".jar", modCalled(project.ID)
	hash := sha512.Sum512([]byte(content))
	release := addon.Release{
		ID: project.ID, ProjectID: project.ID, Number: "1.0",
		File: addon.RemoteFile{Name: file, Address: content, SHA512: hex.EncodeToString(hash[:]), Size: int64(len(content))},
	}
	if project.ID == "sodium" {
		release.Dependencies = []addon.Dependency{{ProjectID: "api"}}
	}
	return []addon.Release{release}, nil
}

// modCalled is the content of a mod, which also tells what it needs.
func modCalled(id string) string {
	var archive strings.Builder
	writer := zip.NewWriter(&archive)
	needs := "{}"
	if id == "sodium" {
		needs = `{"api": "*"}`
	}
	content, err := writer.Create("fabric.mod.json")
	if err == nil {
		_, err = fmt.Fprintf(content, `{"schemaVersion": 1, "id": %q, "version": "1.0.0", "depends": %s}`, id, needs)
	}
	if err := errors.Join(err, writer.Close()); err != nil {
		panic(err)
	}
	return archive.String()
}

func (fakeProvider) Releases(context.Context, []string) ([]addon.Release, error) { return nil, nil }

func (fakeProvider) Projects(context.Context, []string) ([]addon.Project, error) { return nil, nil }

func (fakeProvider) Newest(context.Context, []string, addon.Needs, addon.Channel) (map[string]addon.Release, error) {
	return nil, nil
}

func (fakeProvider) Identify(context.Context, []string) (map[string]addon.Release, error) {
	return nil, nil
}

func (fakeProvider) ReadPart(_ context.Context, address string, offset, length int64) ([]byte, error) {
	return []byte(address[offset : offset+length]), nil
}

func (fakeProvider) Download(_ context.Context, address string, destination io.Writer) error {
	_, err := io.WriteString(destination, address)
	return err
}

func newAddonSession(t *testing.T) session {
	t.Helper()
	s := newSession(t)
	s.mustRun(t, "instances", "create", "pack")
	return s
}

func (s session) has(file string) bool {
	_, err := os.Stat(filepath.Join(s.home.InstanceDirectory("pack"), "mods", file))
	return err == nil
}

func TestInstallAsksAfterShowingThePlan(t *testing.T) {
	s := newAddonSession(t)
	s.answer = "n\n"
	refused := s.run("addons", "install", "pack", "sodium")
	if refused.code != exitFailure || !strings.Contains(refused.stderr, "Installation cancelled.") || s.has("sodium.jar") {
		t.Errorf("refusing gave %+v", refused)
	}
	for _, name := range []string{"SODIUM", "API"} {
		if !strings.Contains(refused.stdout, name) {
			t.Errorf("%s is not in the plan:\n%s", name, refused.stdout)
		}
	}
	s.answer = "y\n"
	s.mustRun(t, "addons", "install", "pack", "sodium")
	if !s.has("sodium.jar") || !s.has("api.jar") {
		t.Error("the files were not installed")
	}
}

func TestRemovingARequiredAddonAsksTwice(t *testing.T) {
	for name, test := range map[string]struct {
		answer  string
		flags   []string
		removes bool
	}{
		"accepts both":         {answer: "y\ny\n", removes: true},
		"refuses the first":    {answer: "n\ny\n"},
		"refuses the second":   {answer: "y\nn\n"},
		"yes is not enough":    {answer: "y\ny\n", flags: []string{"--yes"}},
		"force asks only once": {answer: "y\n", flags: []string{"--force"}, removes: true},
		"force is not yes":     {flags: []string{"--force"}},
		"force and yes":        {flags: []string{"--force", "--yes"}, removes: true},
	} {
		t.Run(name, func(t *testing.T) {
			s := newAddonSession(t)
			s.mustRun(t, "addons", "install", "pack", "sodium", "--yes")
			s.answer = test.answer
			got := s.run(append([]string{"addons", "remove", "pack", "api"}, test.flags...)...)
			if removed := !s.has("api.jar"); removed != test.removes || (got.code == exitOK) != test.removes {
				t.Errorf("removed is %t, want %t: %+v", removed, test.removes, got)
			}
			if !strings.Contains(got.stderr, "SODIUM (modrinth:sodium)") {
				t.Errorf("the dependents are not listed: %s", got.stderr)
			}
		})
	}
}

func TestRemovalTakesTheDependenciesByDefault(t *testing.T) {
	for flag, keeps := range map[string]bool{"--keep-dependencies": true, "--remove-orphans": false} {
		s := newAddonSession(t)
		s.mustRun(t, "addons", "install", "pack", "sodium", "--yes")
		s.answer = "y\n"
		s.mustRun(t, "addons", "remove", "pack", "sodium", flag)
		if s.has("sodium.jar") || s.has("api.jar") != keeps {
			t.Errorf("%s: keeps the dependency is %t, want %t", flag, s.has("api.jar"), keeps)
		}
		s.mustRun(t, "addons", "undo", "pack", "--yes")
		if !s.has("sodium.jar") || !s.has("api.jar") {
			t.Errorf("%s: the undoing did not bring everything back", flag)
		}
	}
}

func TestChangesOfAddons(t *testing.T) {
	s := newAddonSession(t)
	s.mustRun(t, "addons", "install", "pack", "sodium", "--yes")
	for _, test := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"update", "pack"}, exitOK, "Every addon is up to date."},
		{[]string{"update", "pack", "--all"}, exitOK, "Every addon is up to date."},
		{[]string{"update", "pack", "sodium"}, exitFailure, "There is no newer version of 'sodium'"},
		{[]string{"update", "pack", "sodium", "--all"}, exitFailure, "Choose the addons or use --all"},
		{[]string{"update", "pack", "--channel", "nightly"}, exitFailure, "release, beta, or alpha"},
		{[]string{"channel"}, exitOK, "release"},
		{[]string{"channel", "beta"}, exitOK, "beta"},
		{[]string{"channel", "nightly"}, exitFailure, "release, beta, or alpha"},
		{[]string{"pin", "pack", "sodium"}, exitOK, "SODIUM stays at 1.0."},
		{[]string{"list", "pack"}, exitOK, "locked"},
		{[]string{"unpin", "pack", "sodium"}, exitOK, "SODIUM can be updated again."},
		{[]string{"unpin", "pack", "missing"}, exitFailure, "Addon is not installed: modrinth:missing"},
		{[]string{"adopt", "pack"}, exitOK, "There are no files to identify"},
		{[]string{"history", "pack"}, exitOK, "installed SODIUM"},
		{[]string{"undo", "pack", "--dry-run"}, exitOK, "installed SODIUM"},
		{[]string{"undo", "pack", "--yes"}, exitOK, "Undone: installed SODIUM"},
		{[]string{"undo", "pack", "--yes"}, exitFailure, "There is nothing to undo in 'pack'."},
		{[]string{"history", "pack"}, exitOK, "There is nothing to undo."},
	} {
		got := s.run(append([]string{"addons"}, test.args...)...)
		if got.code != test.code || !strings.Contains(got.stdout+got.stderr, test.want) {
			t.Errorf("%q gave %+v, want %q", test.args, got, test.want)
		}
	}
}

func TestCheckFailsOnlyWithProblems(t *testing.T) {
	s := newAddonSession(t)
	s.mustRun(t, "addons", "install", "pack", "api", "--yes")
	path := filepath.Join(s.home.InstanceDirectory("pack"), "mods", "api.jar")
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	got := s.run("addons", "check", "pack")
	if got.code != exitFailure || !strings.Contains(got.stderr, "The file of API is gone.\n  Install API again.\n  Or remove API.") {
		t.Errorf("got %+v", got)
	}
	if err := os.WriteFile(path, []byte("damaged"), 0o644); err != nil {
		t.Fatal(err)
	}
	got = s.run("addons", "check", "pack")
	for _, want := range []string{"Turn off or remove mods/api.jar.", "'elo addons disable pack --file <file>'", "'elo addons remove pack --file <file>'"} {
		if !strings.Contains(got.stdout+got.stderr, want) {
			t.Errorf("the ways out do not have %q: %+v", want, got)
		}
	}
}

func TestAddonArguments(t *testing.T) {
	s := newAddonSession(t)
	for _, test := range []struct {
		args []string
		want string
	}{
		{[]string{"remove"}, "Missing argument: <instance>"},
		{[]string{"remove", "--file", "mods/a.jar"}, "Missing argument: <instance>"},
		{[]string{"remove", "pack"}, "Provide either <id-or-slug> or --file"},
		{[]string{"remove", "pack", "api", "--file", "mods/a.jar"}, "Provide either <id-or-slug> or --file"},
		{[]string{"remove", "pack", "api", "other"}, "Unexpected argument: other"},
		{[]string{"remove", "pack", "api"}, "Addon is not installed: modrinth:api"},
		{[]string{"install", "pack"}, "Missing argument: <id-or-slug|file.mrpack>"},
		{[]string{"install", "pack", "sodium", "--platform", "forge"}, "--platform must be iris or optifine."},
		{[]string{"install", "missing", "sodium"}, "Instance not found: missing"},
		{[]string{"search", "x", "--type", "plugin"}, "Invalid type"},
		{[]string{"search", "x", "--limit", "0"}, "--limit must be between 1 and 100."},
		{[]string{"search", "x", "--provider", "other"}, "Provider is not available: other"},
		{[]string{"provider", "set", "packs", "--yes"}, "'packs' only has modpacks"},
		{[]string{"adopt", "pack", "saves/world"}, "Use a file directly inside an addon folder"},
		{[]string{"adopt", "pack", "mods/none.jar"}, "There is no regular file in mods/none.jar."},
	} {
		got := s.run(append([]string{"addons"}, test.args...)...)
		if got.code != exitFailure || !strings.Contains(got.stderr, test.want) {
			t.Errorf("%q gave %+v, want %q", test.args, got, test.want)
		}
	}
}

func TestSearchLimit(t *testing.T) {
	s := newAddonSession(t)
	if got := s.mustRun(t, "addons", "search", "sodium", "--limit", "37"); !strings.Contains(got, "37") {
		t.Errorf("the limit did not reach the provider:\n%s", got)
	}
	s.language = i18n.BrazilianPortuguese
	if got := s.mustRun(t, "addons", "search", "nothing"); !strings.Contains(got, "Nenhum addon encontrado.") {
		t.Errorf("got %s", got)
	}
}

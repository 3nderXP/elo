package addon_test

import (
	"archive/zip"
	"bytes"
	"crypto/sha512"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/history"
	"github.com/3nderXP/elo/internal/lineup"
)

// jar is a mod for Fabric. more has other fields, such as "depends".
func jar(t *testing.T, id, version, more string) string {
	t.Helper()
	var content bytes.Buffer
	archive := zip.NewWriter(&content)
	file, err := archive.Create("fabric.mod.json")
	if err != nil {
		t.Fatal(err)
	}
	fmt.Fprintf(file, `{"id": %q, "name": %q, "version": %q%s}`, id, strings.ToUpper(id), version, more)
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	return content.String()
}

// release publishes a mod as the newest of its project. The release is "<id>@<version>".
func (w *world) release(id, version, more string, needed ...addon.Dependency) *addon.Release {
	w.t.Helper()
	address := id + "-" + version + ".jar"
	content := jar(w.t, id, version, more)
	hash := sha512.Sum512([]byte(content))
	w.catalog.contents[address] = content
	w.catalog.projects[id] = addon.Project{ID: id, Slug: id, Name: strings.ToUpper(id), Type: addon.Mod}
	w.catalog.releases = slices.Insert(w.catalog.releases, 0, addon.Release{
		ID: id + "@" + version, ProjectID: id, Number: version, Dependencies: needed,
		PublishedAt: time.Date(2026, 1, 1, len(w.catalog.releases), 0, 0, 0, time.UTC),
		File:        addon.RemoteFile{Name: address, Address: address, SHA512: hex.EncodeToString(hash[:]), Size: int64(len(content))},
	})
	return &w.catalog.releases[0]
}

func depends(id, versions string) string {
	return fmt.Sprintf(`, "depends": {%q: %q}`, id, versions)
}

func (w *world) updates() addon.Updates {
	w.t.Helper()
	updates, err := w.manager.FindUpdates(w.t.Context(), pack, "", ignoreProgress)
	if err != nil {
		w.t.Fatal(err)
	}
	return updates
}

// requireUpdates compares "id version verdict" of what is available.
func (w *world) requireUpdates(want ...string) {
	w.t.Helper()
	var got []string
	for _, update := range w.updates().Available {
		got = append(got, fmt.Sprintf("%s %s %s", update.Current.Slug, update.Release.Number, update.Verdict))
	}
	if !slices.Equal(got, want) {
		w.t.Errorf("updates are %q, want %q", got, want)
	}
}

// requireSteps compares "action id version" of a plan.
func requireSteps(t *testing.T, plan addon.Plan, want ...string) {
	t.Helper()
	var got []string
	for _, step := range plan.Steps {
		got = append(got, fmt.Sprintf("%s %s %s", step.Action, step.Slug, step.ReleaseNumber))
	}
	if !slices.Equal(got, want) {
		t.Errorf("steps are %q, want %q", got, want)
	}
}

func requireKinds(t *testing.T, problems []lineup.Problem, want ...lineup.Kind) {
	t.Helper()
	var got []lineup.Kind
	for _, problem := range problems {
		got = append(got, problem.Kind)
	}
	if !slices.Equal(got, want) {
		t.Errorf("problems are %q, want %q", got, want)
	}
}

func (w *world) planUpdate(ids ...string) addon.Plan {
	w.t.Helper()
	updates := w.updates()
	var chosen []addon.Upgrade
	for _, id := range ids {
		update, found := updates.Find(id)
		if !found {
			w.t.Fatalf("%s has no update", id)
		}
		chosen = append(chosen, update)
	}
	plan, err := updates.Plan(w.t.Context(), chosen)
	if err != nil {
		w.t.Fatal(err)
	}
	return plan
}

func (w *world) apply(plan addon.Plan) {
	w.t.Helper()
	if err := plan.Apply(w.t.Context(), ignoreProgress); err != nil {
		w.t.Fatal(err)
	}
}

// interruptLastChange makes it look like one that the computer did not finish.
func (w *world) interruptLastChange() {
	w.t.Helper()
	records, err := filepath.Glob(w.path(history.Directory + "/*/change.json"))
	if err != nil || len(records) == 0 {
		w.t.Fatal("nothing to interrupt", err)
	}
	content, err := os.ReadFile(records[len(records)-1])
	if err != nil {
		w.t.Fatal(err)
	}
	unfinished := strings.Replace(string(content), `"finished": true`, `"finished": false`, 1)
	if err := os.WriteFile(records[len(records)-1], []byte(unfinished), 0o644); err != nil {
		w.t.Fatal(err)
	}
}

func splitLines(text string) []string { return strings.SplitAfter(text, "\n") }

func containsAny(text string, parts ...string) bool {
	return slices.ContainsFunc(parts, func(part string) bool { return strings.Contains(text, part) })
}

func (w *world) requireFiles(want ...string) {
	w.t.Helper()
	list, err := w.manager.List(pack)
	if err != nil {
		w.t.Fatal(err)
	}
	var got []string
	for _, installed := range list {
		got = append(got, installed.File.Name)
	}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		w.t.Errorf("files are %q, want %q", got, want)
	}
}

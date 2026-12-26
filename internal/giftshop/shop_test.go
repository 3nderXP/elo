package giftshop

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/3nderXP/elo/internal/gift"
)

// newShop has a private repository and a public one, both in temporary folders.
func newShop(t *testing.T) Shop {
	t.Helper()
	root := t.TempDir()
	settings := filepath.Join(root, "gitconfig")
	if err := os.WriteFile(settings, []byte("[user]\nname = Someone Real\nemail = someone@example.com\n[init]\ndefaultBranch = main\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_CONFIG_GLOBAL", settings)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	private, public, folder := filepath.Join(root, "private.git"), filepath.Join(root, "public.git"), filepath.Join(root, "gifts")
	err := steps(t.Context(), root,
		[]string{"init", "--quiet", "--bare", private},
		[]string{"init", "--quiet", "--bare", public},
		[]string{"clone", "--quiet", private, folder},
		[]string{"-C", folder, "commit", "--quiet", "--allow-empty", "--message", "Start"},
		[]string{"-C", folder, "push", "--quiet", "--set-upstream", "origin", "HEAD"},
	)
	if err != nil {
		t.Fatal(err)
	}
	desert, err := os.ReadFile("../tui/theme/testdata/desert.toml")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(folder, themesFolder), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, themesFolder, "desert.toml"), desert, 0o600); err != nil {
		t.Fatal(err)
	}
	return New(folder, Branch{Repository: public, Name: "gifts"}, func() time.Time { return time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC) })
}

// Take makes the public branch a shelf.
func (b Branch) Take(ctx context.Context, name string) ([]byte, error) {
	content, err := git(ctx, b.Repository, "show", b.Name+":"+name)
	if err != nil {
		return nil, gift.UnknownCodeError{}
	}
	return []byte(content), nil
}

func TestGivenCodeOpensTheTheme(t *testing.T) {
	shop := newShop(t)
	code, err := shop.Give(t.Context(), "desert", "Ana")
	if err != nil {
		t.Fatal(err)
	}
	_, content, err := gift.Take(t.Context(), shop.public, code)
	if err != nil || !strings.Contains(string(content), `name = "Desert"`) {
		t.Errorf("got %q, %v", content, err)
	}
	given, err := shop.List()
	if want := (Given{Theme: "desert", Owner: "Ana", Code: code, Day: "2026-12-26"}); err != nil || len(given) != 1 || given[0] != want {
		t.Errorf("the list has %+v, %v", given, err)
	}
	if again, err := shop.Give(t.Context(), "desert", "ana"); err != nil || again != code {
		t.Errorf("the same person got %q and %q, %v", code, again, err)
	}
	if other, err := shop.Give(t.Context(), "desert", "Bia"); err != nil || other == code {
		t.Errorf("another person got %q, %v", other, err)
	}
}

func TestOnlyThePrivateRepositoryTellsWhoHasWhat(t *testing.T) {
	shop := newShop(t)
	code, err := shop.Give(t.Context(), "desert", "Ana")
	if err != nil {
		t.Fatal(err)
	}
	if saved, err := git(t.Context(), shop.folder, "show", "origin/main:"+listFile); err != nil || !strings.Contains(saved, string(code)) {
		t.Errorf("the private repository has %q, %v", saved, err)
	}
	published, err := git(t.Context(), shop.public.Repository, "log", "--patch", "--binary", "--format=fuller", shop.public.Name)
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{string(code), code.String(), "Ana", "esert", "Someone", "someone@"} {
		if strings.Contains(published, secret) {
			t.Errorf("the public branch shows %q", secret)
		}
	}
}

func TestCancelledCodeLeavesNoHistory(t *testing.T) {
	shop := newShop(t)
	kept, keptErr := shop.Give(t.Context(), "desert", "Ana")
	code, err := shop.Give(t.Context(), "desert", "Bia")
	if err := errors.Join(keptErr, err); err != nil {
		t.Fatal(err)
	}
	cancelled, err := shop.Cancel(t.Context(), strings.ToLower(code.String()))
	if err != nil || cancelled.Owner != "Bia" {
		t.Errorf("cancelled %+v, %v", cancelled, err)
	}
	if _, _, err := gift.Take(t.Context(), shop.public, code); !errors.Is(err, gift.UnknownCodeError{}) {
		t.Errorf("the cancelled code: got %v", err)
	}
	if _, _, err := gift.Take(t.Context(), shop.public, kept); err != nil {
		t.Errorf("the other code: got %v", err)
	}
	if commits, err := git(t.Context(), shop.public.Repository, "rev-list", "--count", shop.public.Name); err != nil || strings.TrimSpace(commits) != "1" {
		t.Errorf("the public branch has %s commits, %v", commits, err)
	}
	if _, err := shop.Cancel(t.Context(), code.String()); !errors.Is(err, NotGivenError{Code: code}) {
		t.Errorf("twice: got %v", err)
	}
}

func TestChangedThemeReachesWhoHasACode(t *testing.T) {
	shop := newShop(t)
	code, err := shop.Give(t.Context(), "desert", "Ana")
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(shop.folder, themesFolder, "desert.toml")
	content, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(strings.Replace(string(content), `"Desert"`, `"Oasis"`, 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := shop.Publish(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, content, err := gift.Take(t.Context(), shop.public, code); err != nil || !strings.Contains(string(content), "Oasis") {
		t.Errorf("got %q, %v", content, err)
	}
}

func TestBadThemeIsNeverGiven(t *testing.T) {
	shop := newShop(t)
	file := filepath.Join(shop.folder, themesFolder, "desert.toml")
	content, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	for description, change := range map[string][2]string{
		"hard to read": {`text = "#F7F0E1"`, `text = "#33260F"`},
		"broken art":   {".gg.g", ".gg"},
		"other kind":   {`kind = "theme"`, `kind = "hat"`},
	} {
		if err := os.WriteFile(file, []byte(strings.Replace(string(content), change[0], change[1], 1)), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := shop.Give(t.Context(), "desert", "Ana"); err == nil {
			t.Errorf("%s: was given", description)
		}
	}
	for _, name := range []string{"missing", "../gifts"} {
		if _, err := shop.Give(t.Context(), name, "Ana"); err == nil {
			t.Errorf("%s: was given", name)
		}
	}
	if given, err := shop.List(); err != nil || len(given) > 0 {
		t.Errorf("the list has %+v, %v", given, err)
	}
}

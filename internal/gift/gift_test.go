package gift_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/3nderXP/elo/internal/gift"
	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/storage"
)

const present = "format = 1\nkind = \"theme\"\nname = \"Desert\"\n"

// shelf has the wrapped gifts by name.
type shelf map[string][]byte

func (s shelf) Take(_ context.Context, name string) ([]byte, error) {
	wrapped, found := s[name]
	if !found {
		return nil, gift.UnknownCodeError{}
	}
	return wrapped, nil
}

func (s shelf) put(t *testing.T, content string) gift.Code {
	t.Helper()
	code := gift.DrawCode()
	name, wrapped, err := gift.Wrap(code, []byte(content))
	if err != nil {
		t.Fatal(err)
	}
	s[name] = wrapped
	return code
}

func nameIn(content []byte) (string, error) {
	if !strings.Contains(string(content), "Desert") {
		return "", errors.New("no name")
	}
	return "Desert", nil
}

func newManager(t *testing.T, gifts gift.Shelf) (gift.Manager, storage.Home) {
	t.Helper()
	home := storage.Home(filepath.Join(t.TempDir(), "elo"))
	if _, err := settings.Initialize(home, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	return gift.NewManager(home, gifts, nameIn), home
}

func TestCodeIsReadAsPeopleTypeIt(t *testing.T) {
	want, err := gift.ParseCode("K1QX-9M2D-TR40")
	if err != nil || want.String() != "K1QX-9M2D-TR40" {
		t.Fatalf("got %q, %v", want, err)
	}
	for _, typed := range []string{"k1qx9m2dtr40", " K1QX 9M2D TR40 ", "kiqx-9m2d-tr4o", "KLQX-9M2D-TR4O"} {
		if code, err := gift.ParseCode(typed); err != nil || code != want {
			t.Errorf("%q: got %q, %v", typed, code, err)
		}
	}
	for _, typed := range []string{"", "K1QX", "K1QX-9M2D-TR40-A", "K1QX-9M2D-TR4U", "K1QX-9M2D-TR4é"} {
		if _, err := gift.ParseCode(typed); !errors.Is(err, gift.InvalidCodeError{}) {
			t.Errorf("%q: got %v", typed, err)
		}
	}
}

func TestDrawnCodesAreValidAndDifferent(t *testing.T) {
	drawn := map[gift.Code]bool{}
	for range 200 {
		code := gift.DrawCode()
		if read, err := gift.ParseCode(code.String()); err != nil || read != code || drawn[code] {
			t.Fatalf("drew %q, read %q, %v", code, read, err)
		}
		drawn[code] = true
	}
}

func TestGiftStaysWithoutInternet(t *testing.T) {
	gifts := shelf{}
	manager, home := newManager(t, gifts)
	opened, err := manager.Unlock(t.Context(), gifts.put(t, present).String())
	if err != nil || opened.Name != "Desert" {
		t.Fatalf("got %+v, %v", opened, err)
	}
	kept := gift.NewManager(home, shelf{}, nameIn).Unlocked()
	if len(kept) != 1 || string(kept[0].Content) != present {
		t.Errorf("kept %+v", kept)
	}
}

func TestWhatCannotBeUnlockedIsNotKept(t *testing.T) {
	gifts := shelf{}
	valid := gifts.put(t, present).String()
	other := gifts.put(t, present)
	name, _, err := gift.Wrap(other, nil)
	if err != nil {
		t.Fatal(err)
	}
	gifts[name][20] ^= 1
	for description, attempt := range map[string]struct {
		code string
		want error
	}{
		"not a code":     {"hello", gift.InvalidCodeError{}},
		"unknown code":   {"0000-0000-0000", gift.UnknownCodeError{}},
		"changed gift":   {other.String(), gift.DamagedError{}},
		"newer kind":     {gifts.put(t, "format = 1\nkind = \"hat\"").String(), gift.NewerError{}},
		"newer format":   {gifts.put(t, "format = 2\nkind = \"theme\"").String(), gift.NewerError{}},
		"useless theme":  {gifts.put(t, "format = 1\nkind = \"theme\"").String(), gift.DamagedError{}},
		"not even TOML":  {gifts.put(t, "= =").String(), gift.DamagedError{}},
		"not set up yet": {valid, settings.NotInitializedError{}},
	} {
		t.Run(description, func(t *testing.T) {
			manager, home := newManager(t, gifts)
			if description == "not set up yet" {
				manager = gift.NewManager(storage.Home(t.TempDir()), gifts, nameIn)
			}
			_, err := manager.Unlock(t.Context(), attempt.code)
			if !isSameKind(err, attempt.want) {
				t.Errorf("got %v, want %T", err, attempt.want)
			}
			if _, err := os.Stat(home.GiftsDirectory()); err == nil || len(manager.Unlocked()) > 0 {
				t.Error("something was kept")
			}
		})
	}
}

func isSameKind(err, want error) bool {
	if _, isDamaged := want.(gift.DamagedError); isDamaged {
		_, matches := errors.AsType[gift.DamagedError](err)
		return matches
	}
	return errors.Is(err, want)
}

func TestDamagedFileDoesNotHideTheOthers(t *testing.T) {
	gifts := shelf{}
	manager, home := newManager(t, gifts)
	if _, err := manager.Unlock(t.Context(), gifts.put(t, present).String()); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home.GiftsDirectory(), "0.toml"), []byte("= ="), 0o644); err != nil {
		t.Fatal(err)
	}
	if kept := manager.Unlocked(); len(kept) != 1 {
		t.Errorf("kept %+v", kept)
	}
}

func TestOnlyTheCodeOpensAGift(t *testing.T) {
	code := gift.DrawCode()
	name, wrapped, err := gift.Wrap(code, []byte(present))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(wrapped), "Desert") || strings.Contains(name, string(code)) {
		t.Error("the wrapped gift shows what it is")
	}
	stolen := gift.DrawCode()
	stolenName, _, err := gift.Wrap(stolen, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := gift.Take(t.Context(), shelf{stolenName: wrapped}, stolen); !isSameKind(err, gift.DamagedError{}) {
		t.Errorf("another code: got %v", err)
	}
}

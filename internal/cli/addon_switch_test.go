package cli

import (
	"strings"
	"testing"

	"github.com/3nderXP/elo/internal/i18n"
)

func TestAddonsAreTurnedOffAndOn(t *testing.T) {
	s := newAddonSession(t)
	s.mustRun(t, "addons", "install", "pack", "sodium", "--yes")
	s.answer = "n\n"
	refused := s.run("addons", "disable", "pack", "api")
	if refused.code != exitFailure || !s.has("api.jar") {
		t.Errorf("refusing gave %+v", refused)
	}
	for _, want := range []string{"turned off too:\n  SODIUM", "may lose the blocks and items", "Turn off API?", "Nothing changed."} {
		if !strings.Contains(refused.stdout+refused.stderr, want) {
			t.Errorf("%q is not in:\n%+v", want, refused)
		}
	}
	for _, test := range []struct {
		args []string
		want string
		isOn bool
	}{
		{[]string{"disable", "pack", "api", "--yes"}, "Turned off: API", false},
		{[]string{"list", "pack"}, "off", false},
		{[]string{"disable", "pack", "api"}, "Already off: API", false},
		{[]string{"enable", "pack", "sodium", "--yes"}, "Turned on: API", true},
		{[]string{"enable", "pack", "sodium", "api"}, "Already on: SODIUM, API", true},
		{[]string{"disable", "pack", "--file", "mods/api.jar", "--yes"}, "Turned off: SODIUM", false},
		{[]string{"enable", "pack", "--file", "mods/api.jar", "--yes"}, "Turned on: API", true},
		{[]string{"history", "pack"}, "turned on API", true},
		{[]string{"undo", "pack", "--yes"}, "Undone: turned on API", false},
	} {
		got := s.run(append([]string{"addons"}, test.args...)...)
		if got.code != exitOK || !strings.Contains(got.stdout+got.stderr, test.want) || s.has("api.jar") != test.isOn {
			t.Errorf("%q gave %+v, want %q and the file there: %t", test.args, got, test.want, test.isOn)
		}
	}
}

func TestSwitchNeedsAddonsOrAFile(t *testing.T) {
	s := newAddonSession(t)
	for _, test := range []struct {
		args []string
		want string
	}{
		{[]string{"disable"}, "Missing argument: <instance>"},
		{[]string{"disable", "pack"}, "Provide either <id-or-slug> or --file"},
		{[]string{"enable", "pack", "api", "--file", "mods/a.jar"}, "Provide either <id-or-slug> or --file"},
		{[]string{"enable", "pack", "api"}, "Addon is not installed: modrinth:api"},
		{[]string{"disable", "pack", "--file", "saves/world"}, "Use a file directly inside an addon folder"},
		{[]string{"disable", "pack", "--file", "mods/none.jar"}, "There is no regular file in mods/none.jar."},
	} {
		got := s.run(append([]string{"addons"}, test.args...)...)
		if got.code != exitFailure || !strings.Contains(got.stderr, test.want) {
			t.Errorf("%q gave %+v, want %q", test.args, got, test.want)
		}
	}
}

func TestVersionChangeTurnsOffAndBringsBack(t *testing.T) {
	s := newAddonSession(t)
	s.mustRun(t, "addons", "install", "pack", "api", "--yes")
	s.answer = "y\n"
	got := s.run("instances", "version", "pack", emptyVersion, "--migrate")
	if got.code != exitOK || s.has("api.jar") || !s.has("api.jar.disabled") {
		t.Fatalf("changing the version gave %+v", got)
	}
	for _, want := range []string{"do not work in 26.4, so they are turned off", "\n  API", "may lose the blocks and items", "and turn off the ones that do not?"} {
		if !strings.Contains(got.stdout+got.stderr, want) {
			t.Errorf("%q is not in:\n%+v", want, got)
		}
	}
	if listed := s.mustRun(t, "addons", "list", "pack"); !strings.Contains(listed, "off in 26.4") {
		t.Errorf("the list does not say why it is off:\n%s", listed)
	}
	insisted := s.run("addons", "enable", "pack", "api", "--yes")
	if insisted.code != exitFailure || !strings.Contains(insisted.stderr, "have no version for your Minecraft") || s.has("api.jar") {
		t.Errorf("turning on what does not work gave %+v", insisted)
	}
	back := s.mustRun(t, "instances", "version", "pack", "1.21.1", "--migrate", "--yes")
	if !strings.Contains(back, "turn on") || !s.has("api.jar") {
		t.Errorf("it did not come back:\n%s", back)
	}
}

func TestIncompatibleAddonsAreRemovedOnlyWhenAsked(t *testing.T) {
	s := newAddonSession(t)
	s.mustRun(t, "addons", "install", "pack", "api", "--yes")
	s.language = i18n.BrazilianPortuguese
	s.answer = "s\n"
	got := s.run("instances", "version", "pack", emptyVersion, "--migrate", "--remove-incompatible")
	if got.code != exitOK || s.has("api.jar") || s.has("api.jar.disabled") || !strings.Contains(got.stderr, "remover os que não têm?") {
		t.Errorf("got %+v", got)
	}
}

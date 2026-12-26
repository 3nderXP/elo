package theme

import (
	"os"
	"strings"
	"testing"

	"github.com/3nderXP/elo/internal/tui/terrain"
)

func readDesert(t *testing.T) string {
	t.Helper()
	content, err := os.ReadFile("testdata/desert.toml")
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(content), "\r\n", "\n")
}

func TestThemeComesFromAFile(t *testing.T) {
	desert, err := Read([]byte(readDesert(t)))
	if err != nil {
		t.Fatal(err)
	}
	if desert.Name != "Desert" || hexadecimal(desert.Palette.StoneLit) != "#B09A6B" || desert.Palette.Controls != trafficLights {
		t.Errorf("got %q with %+v", desert.Name, desert.Palette)
	}
	if problems := desert.Palette.Unreadable(); len(problems) > 0 {
		t.Error(problems)
	}
	scene := desert.Scene
	if len(scene.Sky) != 1 || len(scene.Hills) != 1 || len(scene.Things) != 2 || scene.Ceiling.Shape != nil || scene.Motes.Drift.X != 2 {
		t.Fatalf("got %+v", scene)
	}
	cactus := scene.Things[0]
	requireComplete(t, cactus)
	if cactus.Stem != (Stem{Rows: 1, Above: 1, Most: 3}) || cactus.Room != 4 || cactus.Position != Standing {
		t.Errorf("got %+v", cactus)
	}
	if lizard := scene.Things[1]; lizard.At != 0.2 || strings.Count(lizard.Finer, "\n") != 3 {
		t.Errorf("got %+v", lizard)
	}
	dunes, pits := terrain.Dunes(2, 14), terrain.Plateaus(terrain.Piece{Width: 20}, terrain.Piece{Width: 6, Height: -1})
	for distance := range 40 {
		if got, want := scene.Ground.Shape(float64(distance)), dunes(float64(distance))+pits(float64(distance)); got != want {
			t.Errorf("the ground at %d is %.2f, want %.2f", distance, got, want)
		}
	}
}

func TestFileFromWindowsIsTheSame(t *testing.T) {
	read, err := Read([]byte(strings.ReplaceAll(readDesert(t), "\n", "\r\n")))
	if err != nil {
		t.Fatal(err)
	}
	requireComplete(t, read.Scene.Things[0])
}

const hillsOfTheDesert = `{ kind = "hills", middle = 3, waves = [[1.5, 18, 0.2], [0.5, 6, 0]] }`

func TestEveryShapeCanBeWritten(t *testing.T) {
	for _, shape := range []string{
		`{ kind = "hills", middle = 1, waves = [[1, 8, 0.5]] }`,
		`{ kind = "plateaus", pieces = [[3, 1], [2, 0]] }`,
		`{ kind = "dunes", height = 2, length = 9 }`,
		`{ kind = "domes", every = 10, width = 6, height = -2 }`,
		`{ kind = "spikes", every = 5, height = 4 }`,
		`{ kind = "islands", every = 12, width = 9, lowest = 0, highest = 3, depth = 2 }`,
	} {
		read, err := Read([]byte(strings.Replace(readDesert(t), hillsOfTheDesert, shape, 1)))
		if err != nil {
			t.Errorf("%s: %v", shape, err)
			continue
		}
		hills := read.Scene.Hills[0]
		if floats := strings.Contains(shape, "islands"); hills.Shape == nil || (hills.Below != nil) != floats {
			t.Errorf("%s: got %+v", shape, hills)
		}
	}
}

func TestFileThatCannotBeDrawnIsRefused(t *testing.T) {
	for name, change := range map[string][2]string{
		"text that is not TOML":    {"[palette]", "[palette"},
		"unknown part":             {"[ground]", "[ground]\nsmell = 3"},
		"unknown purpose":          {"[palette]", "[palette]\nsmell = \"#FFFFFF\""},
		"missing color":            {`text = "#F7F0E1"`, ""},
		"strange color":            {"#F7F0E1", "red"},
		"no name":                  {`"Desert"`, `""`},
		"name that moves the text": {`"Desert"`, `"De\tsert"`},
		"long name":                {`"Desert"`, `"` + strings.Repeat("D", 40) + `"`},
		"unknown position":         {`"standing"`, `"sleeping"`},
		"things too near":          {"spacing = 24", "spacing = 2"},
		"uneven rows":              {".gg.g", ".gg"},
		"letter without a color":   {".gg.g", ".gg.z"},
		"stem out of the art":      {"above = 1", "above = 9"},
		"stem that never repeats":  {"most = 3", "most = 0"},
		"place out of the screen":  {"at = 0.2", "at = 1.2"},
		"place and copies":         {"at = 0.2", "at = 0.2\nspacing = 24"},
		"no place":                 {"at = 0.2", ""},
		"uneven finer rows":        {"..sses", "..sse"},
		"finer art with a stem":    {"at = 0.2", "at = 0.2\nstem = { rows = 1, above = 0, most = 2 }"},
		"unknown shape":            {`"dunes"`, `"holes"`},
		"no shape":                 {hillsOfTheDesert, ""},
		"length of nothing":        {"length = 14", "length = 0"},
		"height without an end":    {"height = 2", "height = inf"},
		"height that is no number": {"height = 2", "height = nan"},
		"piece without a width":    {"[6, -1]", "[0, -1]"},
	} {
		changed := strings.Replace(readDesert(t), change[0], change[1], 1)
		if changed == readDesert(t) {
			t.Errorf("%s: nothing changed", name)
		}
		if _, err := Read([]byte(changed)); err == nil {
			t.Errorf("%s: was accepted", name)
		}
	}
}

func TestCatalogReceivesThemes(t *testing.T) {
	themes := All()
	desert := Theme{Name: "Desert"}
	added := themes.With(desert)
	if len(added) != len(themes)+1 || added.Named("desert").Name != "Desert" || added.After("desert").Name != themes[0].Name {
		t.Errorf("got %v", added.Names())
	}
	if again := added.With(desert); len(again) != len(added) {
		t.Errorf("the same theme is there twice: %v", again.Names())
	}
	if themes.Named("desert").Name != themes[0].Name {
		t.Error("an unknown name is not the default")
	}
}

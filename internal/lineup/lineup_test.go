package lineup_test

import (
	"archive/zip"
	"bytes"
	"fmt"
	"slices"
	"testing"

	"github.com/3nderXP/elo/internal/lineup"
	"github.com/3nderXP/elo/internal/manifest"
)

// contents of a file with one description, such as "fabric.mod.json".
func contents(t *testing.T, name, text string) manifest.Contents {
	t.Helper()
	var content bytes.Buffer
	archive := zip.NewWriter(&content)
	file, err := archive.Create(name)
	if err == nil {
		_, err = file.Write([]byte(text))
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	read, readErr := manifest.Read(bytes.NewReader(content.Bytes()), int64(content.Len()))
	if err != nil || readErr != nil {
		t.Fatal(err, readErr)
	}
	return read
}

func fabric(t *testing.T, id, version, more string) lineup.Member {
	t.Helper()
	text := fmt.Sprintf(`{"id": %q, "version": %q, "provides": [%q] %s}`, id, version, id+"-alias", more)
	return lineup.Member{ID: id + ".jar", Name: id, Contents: contents(t, "fabric.mod.json", text)}
}

func forge(t *testing.T, id string) lineup.Member {
	t.Helper()
	text := fmt.Sprintf("[[mods]]\nmodId = %q\nversion = \"1\"\n", id)
	return lineup.Member{ID: id + ".jar", Name: id, Contents: contents(t, "META-INF/mods.toml", text)}
}

var game = lineup.Game{Version: "1.21.1", Loader: manifest.Fabric}

func requireProblems(t *testing.T, problems []lineup.Problem, want ...string) {
	t.Helper()
	var got []string
	for _, problem := range problems {
		got = append(got, fmt.Sprintf("%s: %s %s %s", problem.Kind, problem.Member.Name, problem.Mod, problem.Other.Name))
	}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("problems are %q, want %q", got, want)
	}
}

func TestModsThatWorkTogether(t *testing.T) {
	mods := lineup.New(game, []lineup.Member{
		fabric(t, "api", "1.5", ""),
		fabric(t, "sodium", "0.6", `, "depends": {"api": ">=1", "minecraft": "~1.21", "java": ">=99", "fabricloader": ">=99"}`),
		fabric(t, "iris", "1.8", `, "depends": {"api-alias": "*"}, "breaks": {"sodium": "<0.6", "absent": "*"}`),
	})
	requireProblems(t, mods.Problems())
	if needs := mods.Needs(); !slices.Equal(needs["sodium.jar"], []string{"api.jar"}) || !slices.Equal(needs["iris.jar"], []string{"api.jar"}) {
		t.Errorf("needs are %v", needs)
	}
}

func TestEveryProblemIsFound(t *testing.T) {
	mods := lineup.New(game, []lineup.Member{
		fabric(t, "api", "1.5", ""),
		{ID: "api-old.jar", Name: "old api", Contents: fabric(t, "api", "1.0", "").Contents},
		fabric(t, "newer", "1", `, "depends": {"api": ">=2"}`),
		fabric(t, "alone", "1", `, "depends": {"absent": "*"}`),
		fabric(t, "enemy", "1", `, "breaks": {"newer": "*"}`),
		fabric(t, "early", "1", `, "depends": {"minecraft": ">=1.22"}`),
		forge(t, "foreign"),
		{ID: "broken.jar", Name: "broken", IsDamaged: true},
		{ID: "unknown.jar", Name: "unknown"},
	})
	requireProblems(t, mods.Problems(),
		"damaged: broken  ", "incompatible: enemy newer newer", "missing: alone absent ", "repeated: old api api api",
		"wrong game: early minecraft ", "wrong loader: foreign  ", "wrong version: newer api api")
	if mods.Knows("unknown.jar") || !mods.Knows("api.jar") {
		t.Error("only one of them tells its requirements")
	}
}

func TestOneGoodVersionIsEnough(t *testing.T) {
	mods := lineup.New(game, []lineup.Member{
		fabric(t, "api", "1.5", ""),
		{ID: "api-new.jar", Name: "new api", Contents: fabric(t, "api", "2.1", "").Contents},
		fabric(t, "newer", "1", `, "depends": {"api": ">=2"}`),
	})
	requireProblems(t, mods.Problems(), "repeated: new api api api")
}

func TestOnlyNewProblemsAreBlamedOnAChange(t *testing.T) {
	before := lineup.New(game, []lineup.Member{
		fabric(t, "api", "1.5", ""),
		fabric(t, "sodium", "0.6", `, "depends": {"api": "<2"}`),
		fabric(t, "alone", "1", `, "depends": {"absent": "*"}`),
	})
	requireProblems(t, before.NewIn(before.With(fabric(t, "api", "1.9", ""))))
	requireProblems(t, before.NewIn(before.With(fabric(t, "api", "2.0", ""))), "wrong version: sodium api api")
	requireProblems(t, before.NewIn(before.Without("api.jar")), "missing: sodium api ")
}

func TestConnectorOpensFabricMods(t *testing.T) {
	neoforge := lineup.Game{Version: "1.21.1", Loader: manifest.NeoForge}
	members := []lineup.Member{fabric(t, "sodium", "0.6", ""), forge(t, "create")}
	requireProblems(t, lineup.New(neoforge, members).Problems(), "wrong loader: sodium  ")
	requireProblems(t, lineup.New(neoforge, append(members, forge(t, "connector"))).Problems())
}

func TestLoadersAcceptSomeOlderGames(t *testing.T) {
	made := lineup.Member{ID: "jei", Name: "jei", Contents: contents(t, "META-INF/neoforge.mods.toml", `
[[mods]]
modId = "jei"
version = "1.0"
[[dependencies.jei]]
modId = "minecraft"
type = "required"
versionRange = "[1.21,1.21.1)"`)}
	requireProblems(t, lineup.New(lineup.Game{Version: "1.21.1", Loader: "neoforge"}, []lineup.Member{made}).Problems())
	requireProblems(t, lineup.New(lineup.Game{Version: "1.21.4", Loader: "neoforge"}, []lineup.Member{made}).Problems(), "wrong game: jei minecraft ")
}

func TestVersionThatCannotBeReadIsNotBlamed(t *testing.T) {
	menu := fabric(t, "menu", "1", `, "depends": {"api": ">=1"}, "breaks": {"api": ">=2"}`)
	mods := lineup.New(game, []lineup.Member{menu, fabric(t, "api", "1", "")})
	unread := lineup.Member{ID: "api.jar", Name: "api"}
	requireProblems(t, mods.WithUnread(unread).Problems())
	requireProblems(t, mods.With(unread).Problems(), "missing: menu api ")
}

func TestUnknownGameHasNoProblems(t *testing.T) {
	members := []lineup.Member{fabric(t, "early", "1", `, "depends": {"minecraft": ">=1.22", "absent": "*"}`), forge(t, "create")}
	requireProblems(t, lineup.New(lineup.Game{}, members).Problems())
	snapshot := lineup.Game{Version: "26w05a", Loader: manifest.Fabric}
	requireProblems(t, lineup.New(snapshot, members[:1]).Problems(), "missing: early absent ")
}

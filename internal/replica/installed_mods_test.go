package replica

import (
	"archive/zip"
	"bytes"
	"testing"

	"github.com/3nderXP/elo/internal/instance"
)

func jar(t *testing.T, name, description string) string {
	t.Helper()
	var content bytes.Buffer
	archive := zip.NewWriter(&content)
	file, err := archive.Create(name)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.Write([]byte(description)); err != nil {
		t.Fatal(err)
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	return content.String()
}

func TestModsTellTheVersionBeforeTheLastGame(t *testing.T) {
	fabric := func(required string) string {
		return jar(t, "fabric.mod.json", `{"depends": {"minecraft": `+required+`}}`)
	}
	const forgeMod = "[[mods]]\nmodId=\"a\"\n[[dependencies.a]]\n    modId=\"forge\"\n    versionRange=\"[47,)\"\n[[dependencies.a]]\n    modId=\"minecraft\"\n    versionRange=\"[1.20.1,1.21)\"\n"
	installed := map[string]string{
		"logs/latest.log": "Loading Minecraft 1.21.1 with Fabric Loader 0.16.5",
		"versions/Fabric 1.21.1/Fabric 1.21.1.json":             `{"jar": "1.21.1"}`,
		"versions/Fabric 26.1.2/Fabric 26.1.2.json":             `{"jar": "26.1.2"}`,
		"versions/Fabric 26.4/Fabric 26.4.json":                 `{"jar": "26.4"}`,
		"versions/1.20.1-forge-47.2.0/1.20.1-forge-47.2.0.json": `{"inheritsFrom": "1.20.1"}`,
	}
	tests := map[string]struct {
		mods []string
		want instance.Target
	}{
		"other version":       {[]string{fabric(`">=26.1"`), fabric(`"~26.1-"`), fabric(`["1.21.x", "26.1.x"]`)}, targetOf("26.1.2", "fabric")},
		"version of the game": {[]string{fabric(`">=1.21"`), fabric(`"1.21.1"`)}, targetOf("1.21.1", "fabric")},
		"tie":                 {[]string{fabric(`"*"`)}, targetOf("1.21.1", "fabric")},
		"forge":               {[]string{jar(t, "META-INF/mods.toml", forgeMod)}, targetOf("1.20.1", "forge")},
		"nothing fits":        {[]string{fabric(`"1.16.5"`)}, instance.Target{}},
		"mods do not tell":    {[]string{"not a jar", fabric("null")}, targetOf("1.21.1", "fabric")},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			p := newPlace(t)
			for path, content := range installed {
				p.put(p.minecraft, path, content)
			}
			for i, content := range test.mods {
				p.put(p.minecraft, "mods/"+string(rune('a'+i))+".jar", content)
			}
			if got := detectTarget(p.minecraft); got != test.want {
				t.Errorf("detected %v, want %v", got, test.want)
			}
		})
	}
}

func TestRequirements(t *testing.T) {
	tests := []struct {
		accepts requirement
		version string
		want    bool
	}{
		{fabricRequirement(">=1.20 <1.21"), "1.20.6", true},
		{fabricRequirement(">=1.20 <1.21"), "1.21", false},
		{fabricRequirement("~1.21.1"), "1.21.4", true},
		{fabricRequirement("~1.21.1"), "1.22", false},
		{fabricRequirement("^1.20"), "1.21.1", true},
		{fabricRequirement("<=1.21"), "1.21.0", true},
		{fabricRequirement(">1.21"), "1.21", false},
		{fabricRequirement("1.21"), "1.21.1", false},
		{fabricRequirement("1.21.x"), "1.21.1", true},
		{fabricRequirement("1.21.x"), "1.20.1", false},
		{forgeRequirement("[1.20.1]"), "1.20.1", true},
		{forgeRequirement("[1.20.1]"), "1.20.2", false},
		{forgeRequirement("[1.20,1.21)"), "1.21", false},
		{forgeRequirement("(1.20, 1.21]"), "1.21", true},
		{forgeRequirement("(1.20,)"), "1.20", false},
		{forgeRequirement("1.20"), "1.21.1", true},
	}
	for i, test := range tests {
		if got := test.accepts(test.version); got != test.want {
			t.Errorf("%d: %s got %v", i, test.version, got)
		}
	}
}

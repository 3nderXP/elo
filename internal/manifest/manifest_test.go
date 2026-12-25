package manifest_test

import (
	"archive/zip"
	"bytes"
	"slices"
	"testing"

	"github.com/3nderXP/elo/internal/manifest"
)

// pack makes a file with other files inside.
func pack(t *testing.T, files map[string]string) string {
	t.Helper()
	var content bytes.Buffer
	archive := zip.NewWriter(&content)
	for name, text := range files {
		file, err := archive.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := file.Write([]byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	return content.String()
}

func read(t *testing.T, files map[string]string) manifest.Contents {
	t.Helper()
	content := pack(t, files)
	contents, err := manifest.Read(bytes.NewReader([]byte(content)), int64(len(content)))
	if err != nil {
		t.Fatal(err)
	}
	return contents
}

// relations are sorted texts, such as "required fabric-api >=0.90".
func relations(mod manifest.Mod) []string {
	var texts []string
	for _, relation := range mod.Relations {
		texts = append(texts, string(relation.Kind)+" "+relation.ID+" "+relation.Accepts.String())
	}
	slices.Sort(texts)
	return texts
}

func requireMod(t *testing.T, contents manifest.Contents, loader, id, version string, want ...string) {
	t.Helper()
	found, isKnown := contents.For(loader)
	if !isKnown || len(found.Mods) != 1 || found.Mods[0].ID != id || found.Mods[0].Version != version {
		t.Fatalf("for %s: %+v, %v", loader, found, isKnown)
	}
	if got := relations(found.Mods[0]); !slices.Equal(got, want) {
		t.Errorf("relations are %q, want %q", got, want)
	}
}

func TestFabric(t *testing.T) {
	inner := pack(t, map[string]string{"fabric.mod.json": `{"id": "inner", "version": "3"}`})
	contents := read(t, map[string]string{
		"fabric.mod.json": "\xef\xbb\xbf" + `{"id": "sodium", "name": "Sodium", "version": "0.6.0+mc1.21.1", "provides": ["old-sodium"],
			"description": "a line
			and another", "depends": {"fabric-api": ">=0.90", "minecraft": ["1.21", "1.21.1"]},
			"breaks": {"optifabric": "*"}, "jars": [{"file": "META-INF/jars/inner.jar"}, {"file": "gone.jar"}]}`,
		"META-INF/jars/inner.jar": inner,
	})
	requireMod(t, contents, manifest.Fabric, "sodium", "0.6.0+mc1.21.1",
		"incompatible optifabric *", "required fabric-api >=0.90", "required minecraft 1.21, 1.21.1")
	requireMod(t, contents, manifest.Quilt, "sodium", "0.6.0+mc1.21.1",
		"incompatible optifabric *", "required fabric-api >=0.90", "required minecraft 1.21, 1.21.1")
	found, _ := contents.For(manifest.Fabric)
	if len(found.Carried) != 1 || found.Carried[0].ID != "inner" || !slices.Equal(found.Mods[0].Aliases, []string{"old-sodium"}) {
		t.Errorf("found %+v", found)
	}
	if contents.Name != "Sodium" || !contents.IsNamed("sodium-options.json") || contents.IsNamed("sodiumextra.json") {
		t.Errorf("contents are %+v", contents)
	}
	if _, isKnown := contents.For(manifest.Forge); isKnown {
		t.Error("Forge does not read it")
	}
}

func TestServerModsAreNotLoaded(t *testing.T) {
	contents := read(t, map[string]string{"fabric.mod.json": `{"id": "a", "environment": "server", "depends": {"b": "*"}}`})
	if found, isKnown := contents.For(manifest.Fabric); !isKnown || len(found.Mods) != 0 {
		t.Errorf("found %+v, %v", found, isKnown)
	}
}

func TestQuilt(t *testing.T) {
	contents := read(t, map[string]string{"quilt.mod.json": `{"quilt_loader": {
		"id": "zoom", "version": "2.0", "metadata": {"name": "Zoom"}, "provides": ["org.example:zoomify", {"id": "ok-zoom"}],
		"depends": ["quilt_base", {"id": "org.example:lib", "versions": "1.2.0"},
			{"id": "both", "versions": {"all": [">=1", "<3"]}}, {"id": "maybe", "optional": true},
			{"id": "conditional", "unless": "other"}, [{"id": "one"}, {"id": "two"}]],
		"breaks": [{"id": "bad", "versions": [">1", "0.5.x"]}]}}`})
	requireMod(t, contents, manifest.Quilt, "zoom", "2.0",
		"incompatible bad >1, >=0.5 <0.6", "optional maybe *", "required both >=1 <3", "required lib >=1.2.0 <2", "required quilt_base *")
}

const forgeText = `
modLoader = "javafml"
[[mods]]
modId = "create"
version = "${file.jarVersion}"
displayName = "Create"
description = '''
Several
lines'''
[[dependencies.create]]
modId = "flywheel"
%s
versionRange = "[0.6,0.7)"
side = "CLIENT"
[[dependencies.create]]
modId = "onlyserver"
mandatory = true
side = "SERVER"
`

func TestForge(t *testing.T) {
	text := bytes.Replace([]byte(forgeText), []byte("%s"), []byte("mandatory = false"), 1)
	contents := read(t, map[string]string{
		"META-INF/mods.toml":   string(text),
		"META-INF/MANIFEST.MF": "Manifest-Version: 1.0\r\nImplementation-Version: 0.5.1\r\n",
	})
	requireMod(t, contents, manifest.Forge, "create", "0.5.1", "optional flywheel >=0.6 <0.7")
	requireMod(t, contents, manifest.NeoForge, "create", "0.5.1", "optional flywheel >=0.6 <0.7")
}

func TestNeoForge(t *testing.T) {
	text := bytes.Replace([]byte(forgeText), []byte("%s"), []byte(`type = "incompatible"`), 1)
	contents := read(t, map[string]string{"META-INF/neoforge.mods.toml": string(text)})
	requireMod(t, contents, manifest.NeoForge, "create", "", "incompatible flywheel >=0.6 <0.7")
	if _, isKnown := contents.For(manifest.Forge); isKnown {
		t.Error("Forge does not read it")
	}
}

func TestModsInsideAForgeLibrary(t *testing.T) {
	inner := pack(t, map[string]string{"META-INF/mods.toml": "[[mods]]\nmodId = \"kotlinforforge\"\nversion = \"5\"\n"})
	contents := read(t, map[string]string{
		"META-INF/jarjar/metadata.json": `{"jars": [{"path": "META-INF/jarjar/kff.jar"}]}`,
		"META-INF/jarjar/kff.jar":       inner,
	})
	found, isKnown := contents.For(manifest.Forge)
	if !isKnown || len(found.Carried) != 1 || found.Carried[0].ID != "kotlinforforge" {
		t.Errorf("found %+v, %v", found, isKnown)
	}
}

func TestOldForgeTellsOnlyItsName(t *testing.T) {
	for _, text := range []string{
		`[{"modid": "examplemod", "name": "Old", "version": "1.2"}]`,
		`{"modListVersion": 2, "modList": [{"modid": "examplemod", "name": "Old", "version": "1.2"}]}`,
	} {
		contents := read(t, map[string]string{"mcmod.info": text})
		if contents.Name != "Old" || contents.Version != "1.2" || contents.IsNamed("examplemod.cfg") {
			t.Errorf("contents are %+v", contents)
		}
	}
}

func TestUnclearDescriptionIsNotGuessed(t *testing.T) {
	contents := read(t, map[string]string{"fabric.mod.json": "not json"})
	if _, isKnown := contents.For(manifest.Fabric); isKnown || !slices.Equal(contents.Loaders(), []string{manifest.Fabric}) {
		t.Errorf("contents are %+v", contents)
	}
}

func TestDamagedFile(t *testing.T) {
	if _, err := manifest.Read(bytes.NewReader([]byte("not a zip")), 9); err == nil {
		t.Error("it was accepted")
	}
}

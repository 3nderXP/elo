package manifest_test

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/3nderXP/elo/internal/manifest"
)

// These files would stop the program, or fill the memory, if they were read without limits.
func TestHostileFilesAreNotUnderstood(t *testing.T) {
	const megabyte = 1 << 20
	list := "[" + strings.TrimSuffix(strings.Repeat(`"1.0",`, 10), ",") + "]"
	quilt := `{"quilt_loader": {"id": "a", "version": "1", "depends": [{"id": "b", "versions": %s}]}}`
	for name, files := range map[string]map[string]string{
		"lists in TOML": {"META-INF/mods.toml": "a = " + strings.Repeat("[", megabyte-10)},
		"names in TOML": {"META-INF/mods.toml": strings.Repeat("a.", megabyte/2-10) + "a = 1"},
		"lines in TOML": {"META-INF/mods.toml": strings.Repeat(strings.Repeat("a.", 400)+"a = 1\n", megabyte/1000)},
		"combinations":  {"quilt.mod.json": fmt.Sprintf(quilt, `{"all": [`+strings.TrimSuffix(strings.Repeat(list+",", 9), ",")+"]}")},
		"levels":        {"quilt.mod.json": fmt.Sprintf(quilt, strings.Repeat(`{"any": [`, 9000)+list+strings.Repeat("]}", 9000))},
	} {
		t.Run(name, func(t *testing.T) {
			content := pack(t, files)
			contents, err := manifest.Read(bytes.NewReader([]byte(content)), int64(len(content)))
			if err != nil {
				t.Fatal(err)
			}
			for _, loader := range []string{manifest.Forge, manifest.Quilt} {
				found, _ := contents.For(loader)
				for _, mod := range found.Mods {
					if len(mod.Relations) != 1 || mod.Relations[0].Accepts.Accepts("1.0") != manifest.Unknown {
						t.Errorf("understood %+v", mod)
					}
				}
			}
		})
	}
}

func TestTextsCannotControlTheTerminal(t *testing.T) {
	const escape = "\\u00" + "1b"
	contents := read(t, map[string]string{"fabric.mod.json": strings.ReplaceAll(
		`{"id": "a", "name": "Nice#[2J", "version": "1#[31m", "depends": {"b#[31m": "1.0#[2J"}}`, "#", escape)})
	if contents.Name != "Nice[2J" || contents.Version != "1[31m" {
		t.Errorf("name is %q, version is %q", contents.Name, contents.Version)
	}
	requireMod(t, contents, manifest.Fabric, "a", "1[31m", "required b[31m *")
}

func TestConnectorNamesItsModInTheManifest(t *testing.T) {
	inside := pack(t, map[string]string{"META-INF/mods.toml": "[[mods]]\nmodId = \"connectormod\"\nversion = \"1.0\""})
	contents := read(t, map[string]string{
		"META-INF/MANIFEST.MF":                    "Manifest-Version: 1.0\r\nEmbedded-Dependencies-Mod: META-INF/jarjar/Connector-1.0.0\r\n -mod.jar\r\nOther: 1\r\n",
		"META-INF/jarjar/Connector-1.0.0-mod.jar": inside,
	})
	found, isKnown := contents.For(manifest.Forge)
	if !isKnown || len(found.Carried) != 1 || found.Carried[0].ID != "connectormod" {
		t.Errorf("found %+v, %v", found, isKnown)
	}
}

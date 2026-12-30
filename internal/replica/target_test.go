package replica

import (
	"strings"
	"testing"

	"github.com/3nderXP/elo/internal/instance"
)

func TestDetectTarget(t *testing.T) {
	const profiles = `{"profiles": {
		"old": {"lastVersionId": "1.8.9", "lastUsed": "2020-01-01T00:00:00.000Z"},
		"new": {"lastVersionId": "VERSION", "lastUsed": "2026-01-01T00:00:00.000Z"}}}`
	withProfile := func(id, extends string) map[string]string {
		files := map[string]string{"launcher_profiles.json": strings.Replace(profiles, "VERSION", id, 1)}
		if extends != "" {
			files["versions/"+id+"/"+id+".json"] = `{"inheritsFrom": "` + extends + `"}`
		}
		return files
	}
	withNewest := func(alias, listed, installed string) map[string]string {
		files := withProfile(alias, "")
		files["versions/version_manifest_v2.json"] = `{"latest": {"release": "` + listed + `", "snapshot": "26.5-snapshot-1"}}`
		files["versions/"+installed+"/"+installed+".json"] = `{"id": "` + installed + `"}`
		return files
	}
	log := func(line string) map[string]string { return map[string]string{"logs/latest.log": line} }
	tests := map[string]struct {
		files map[string]string
		want  instance.Target
	}{
		"nothing":   {nil, instance.Target{}},
		"fabric":    {log("Loading Minecraft 1.21.1 with Fabric Loader 0.16.5"), targetOf("1.21.1", "fabric")},
		"quilt":     {log("Loading Minecraft 1.20.4 with Quilt Loader 0.24.0"), targetOf("1.20.4", "quilt")},
		"forge":     {log("ModLauncher running: args [--fml.forgeVersion, 47.2.0, --fml.mcVersion, 1.20.1, --fml.forgeGroup, net.minecraftforge]"), targetOf("1.20.1", "forge")},
		"neoforge":  {log("ModLauncher running: args [--fml.neoForgeVersion, 21.1.77, --fml.fmlVersion, 4.0.31, --fml.mcVersion, 1.21.1]"), targetOf("1.21.1", "neoforge")},
		"old forge": {log("Forge Mod Loader version 14.23.5.2860 for Minecraft 1.12.2 loading"), targetOf("1.12.2", "forge")},

		"profile without mods":  {withProfile("1.20.6", ""), targetOf("1.20.6", "vanilla")},
		"profile with fabric":   {withProfile("fabric-loader-0.16.5-1.21.1", "1.21.1"), targetOf("1.21.1", "fabric")},
		"profile with neoforge": {withProfile("neoforge-21.1.77", "1.21.1"), targetOf("1.21.1", "neoforge")},
		"profile with OptiFine": {withProfile("1.20.1-OptiFine_HD_U_I6", "1.20.1"), targetOf("1.20.1", "vanilla")},
		"latest release":        {withNewest("latest-release", "26.4.1", "26.4.1"), targetOf("26.4.1", "vanilla")},
		"latest, not installed": {withNewest("latest-release", "26.4.1", "26.4"), instance.Target{}},
		"latest, without list":  {withProfile("latest-release", ""), instance.Target{}},
		"latest snapshot":       {withNewest("latest-snapshot", "26.4.1", "26.5-snapshot-1"), instance.Target{}},
		"dangerous latest":      {withNewest("latest-release", "../../secret", "26.4.1"), instance.Target{}},
		"dangerous version":     {withProfile("../../secret", ""), instance.Target{}},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			p := newPlace(t)
			for path, content := range test.files {
				p.put(p.minecraft, path, content)
			}
			if got := detectTarget(p.minecraft); got != test.want {
				t.Errorf("detected %v, want %v", got, test.want)
			}
		})
	}
}

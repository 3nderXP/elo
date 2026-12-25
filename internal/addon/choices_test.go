package addon_test

import (
	"testing"

	"github.com/3nderXP/elo/internal/addon"
)

func (w *world) releaseAs(kind addon.Type, id, version, file string) {
	w.t.Helper()
	w.release(id, version, "").File.Name = file
	project := w.catalog.projects[id]
	project.Type = kind
	w.catalog.projects[id] = project
}

func (w *world) installFor(platform addon.Platform, id string) {
	w.t.Helper()
	planned, err := w.manager.PlanInstallation(w.t.Context(), addon.Order{Instance: pack, Addon: id, Platform: platform})
	if err == nil {
		err = planned.Apply(w.t.Context(), ignoreProgress)
	}
	if err != nil {
		w.t.Fatal(err)
	}
}

func TestResourcePackStaysOn(t *testing.T) {
	w := newWorld(t)
	w.releaseAs(addon.ResourcePack, "fresh", "1", "Fresh's v1.zip")
	w.installFor("", "fresh")
	w.write("options.txt", "fov:0.5\r\n"+
		`resourcePacks:["vanilla","file/Fresh\u0027s v1.zip","file/Fresh's v1.zip.old"]`+"\r\n"+
		`incompatibleResourcePacks:["file/Fresh\u0027s v1.zip"]`+"\r\n")

	w.releaseAs(addon.ResourcePack, "fresh", "2", "Fresh's = v2.zip")
	w.apply(w.planUpdate("fresh"))
	requireFile(t, w.path("options.txt"), "fov:0.5\r\n"+
		`resourcePacks:["vanilla","file/Fresh\u0027s \u003d v2.zip","file/Fresh's v1.zip.old"]`+"\r\n"+
		`incompatibleResourcePacks:["file/Fresh\u0027s \u003d v2.zip"]`+"\r\n")

	w.write("options.txt", `resourcePacks:["file/Fresh\u0027s \u003d v2.zip","file/other.zip"]`+"\nfov:0.9\n")
	w.undo()
	requireFile(t, w.path("options.txt"), `resourcePacks:["file/Fresh\u0027s v1.zip","file/other.zip"]`+"\nfov:0.9\n")
}

func TestShaderStaysOnWithItsSettings(t *testing.T) {
	w := newWorld(t)
	w.releaseAs(addon.Shader, "bsl", "1", "§lBSL v1.zip")
	w.installFor(addon.Iris, "bsl")
	w.write("config/iris.properties", "enableShaders=true\n"+`shaderPack=\u00A7lBSL v1.zip`+"\n")
	w.write("shaderpacks/§lBSL v1.zip.txt", "SHADOWS=high")

	w.releaseAs(addon.Shader, "bsl", "2", "BSL #2.zip")
	w.apply(w.planUpdate("bsl"))
	requireFile(t, w.path("config/iris.properties"), "enableShaders=true\n"+`shaderPack=BSL \#2.zip`+"\n")
	requireFile(t, w.path("shaderpacks/BSL #2.zip.txt"), "SHADOWS=high")
	w.requireAbsent("shaderpacks/§lBSL v1.zip.txt")

	w.write("shaderpacks/BSL #2.zip.txt", "SHADOWS=low")
	w.undo()
	requireFile(t, w.path("config/iris.properties"), `shaderPack=\u00A7lBSL v1.zip`)
	requireFile(t, w.path("shaderpacks/§lBSL v1.zip.txt"), "SHADOWS=low")
	w.requireAbsent("shaderpacks/BSL #2.zip.txt")
}

func TestChoiceOfAnotherShaderStays(t *testing.T) {
	w := newWorld(t)
	w.releaseAs(addon.Shader, "bsl", "1", "BSL v1.zip")
	w.installFor(addon.Iris, "bsl")
	w.write("optionsshaders.txt", "shaderPack=Other.zip\n")
	w.write("shaderpacks/BSL v1.zip.txt", "SHADOWS=high")
	w.write("shaderpacks/BSL v2.zip.txt", "already here")

	w.releaseAs(addon.Shader, "bsl", "2", "BSL v2.zip")
	w.apply(w.planUpdate("bsl"))
	requireFile(t, w.path("optionsshaders.txt"), "shaderPack=Other.zip\n")
	requireFile(t, w.path("shaderpacks/BSL v1.zip.txt"), "SHADOWS=high")
	requireFile(t, w.path("shaderpacks/BSL v2.zip.txt"), "already here")
}

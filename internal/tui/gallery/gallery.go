// Package gallery opens the real interface over instances that are only for looking at it. Developers
// use it to review a change or a theme. It is not part of the installed program.
package gallery

import (
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/album"
	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/icon"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/launcher"
	"github.com/3nderXP/elo/internal/link"
	"github.com/3nderXP/elo/internal/loader"
	"github.com/3nderXP/elo/internal/modpack"
	"github.com/3nderXP/elo/internal/modrinth"
	"github.com/3nderXP/elo/internal/parcel"
	"github.com/3nderXP/elo/internal/platform"
	"github.com/3nderXP/elo/internal/recommended"
	"github.com/3nderXP/elo/internal/replica"
	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/storage"
	"github.com/3nderXP/elo/internal/tui"
	"github.com/3nderXP/elo/internal/tui/theme"
)

const version = "gallery"

// Run opens the interface with the first theme, and leaves nothing behind.
func Run(themes theme.Catalog) error {
	folder, err := os.MkdirTemp("", "elo-gallery-")
	if err != nil {
		return err
	}
	app, err := New(folder, themes)
	if err == nil {
		err = app.Run()
	}
	return errors.Join(err, os.RemoveAll(folder))
}

// New keeps everything in the folder. Only the search leaves the computer, to have real addons.
func New(folder string, themes theme.Catalog) (*tui.App, error) {
	home := storage.Home(filepath.Join(folder, "elo"))
	library := instance.NewLibrary(home, time.Now)
	if err := furnish(home, library, filepath.Join(folder, "minecraft")); err != nil {
		return nil, err
	}
	client := modrinth.NewClient(version, modrinth.Address)
	catalogs := icon.Catalogs{modrinth.Name: client}
	addons := addon.NewManager(home, library, addon.Providers{modrinth.Name: client}, platform.Files{}, time.Now)
	links := link.NewManager(home, library, platform.Files{})
	replicas := replica.NewManager(home, library, links, platform.Files{})
	return tui.New(tui.Options{
		Version: version, Messages: messagesIn(""), MessagesIn: messagesIn, Themes: themes,
		WithoutMotion: os.Getenv("ELO_MOTION") == "off",
		Preferences:   settings.Preferences{Theme: themes[0].Name, Animated: true, Icons: true, HotbarNames: true},
		Core: tui.Core{
			Home: home, Library: library, Links: links, Addons: addons, Replicas: replicas,
			Modpacks:  modpack.NewManager(home, library, addons, modpack.Hosts{Archives: client}, platform.Files{}),
			Parcels:   parcel.NewManager(home, library, replicas, platform.Files{}),
			Exporter:  modpack.NewExporter(home, library, replicas, client, platform.Files{}),
			Icons:     icon.NewCache(home, catalogs, time.Now),
			Albums:    album.NewReader(catalogs),
			Browser:   platform.Browser{},
			Portraits: icon.NewPortraits(home, library, platform.Files{}),
			Files:     platform.NewFilePicker(),
			Launchers: launcher.NewManager(home, nobody{}, platform.Files{}),
			Loaders:   loader.NewManager(home, loader.Publishers{}, platform.Files{}, time.Now),

			Recommended: recommended.Addons,
		},
	}), nil
}

func messagesIn(language string) i18n.Messages {
	if language == "" {
		return i18n.MessagesIn(i18n.Detect(os.Getenv, platform.SystemLanguage()))
	}
	return i18n.MessagesIn(i18n.Language(language))
}

// nobody is a computer without launchers, so nothing here starts a game.
type nobody struct{}

func (nobody) Installed() []launcher.Launcher { return nil }
func (nobody) Folders() []launcher.Folder     { return nil }
func (nobody) Find(text string) (launcher.Launcher, error) {
	return launcher.Launcher{}, launcher.NotFoundError{Text: text}
}
func (nobody) Open(launcher.Launcher) error                        { return nil }
func (nobody) Shows(launcher.Launcher, launcher.Game, string) bool { return false }
func (nobody) Start(launcher.Launcher, launcher.Game) error        { return nil }
func (nobody) MissingPermission(launcher.Launcher, string) launcher.Permission {
	return launcher.Permission{}
}
func (nobody) Grant(launcher.Permission) error { return nil }

// sample is an instance with files that no provider knows.
type sample struct {
	name             instance.Name
	version, modding string
	files            []string
}

var samples = []sample{
	{"Cozy-Valley", "1.21.1", "fabric", []string{"mods/lanterns.jar", "mods/little-farms.jar", "resourcepacks/warm-light.zip", "saves/Our village/level.dat"}},
	{"Deep-Caves", "1.20.1", "forge", []string{"mods/glowing-moss.jar", "shaderpacks/soft-shadows.zip"}},
	{"Plain", "1.21.4", "", nil},
}

func furnish(home storage.Home, library instance.Library, minecraft string) error {
	if err := os.MkdirAll(minecraft, 0o755); err != nil {
		return err
	}
	if _, err := settings.Initialize(home, minecraft); err != nil {
		return err
	}
	for _, one := range samples {
		if err := library.Create(one.name, instance.MinecraftVersion(one.version), instance.Loader(one.modding)); err != nil {
			return err
		}
		for _, file := range one.files {
			path := filepath.Join(home.InstanceDirectory(string(one.name)), filepath.FromSlash(file))
			if err := errors.Join(os.MkdirAll(filepath.Dir(path), 0o755), os.WriteFile(path, []byte(file), 0o644)); err != nil {
				return err
			}
		}
	}
	return nil
}

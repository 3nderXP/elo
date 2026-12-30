package main

import (
	"cmp"
	"fmt"
	"os"
	"runtime"
	"time"

	"golang.org/x/term"

	"github.com/3nderXP/elo/assets/branding"
	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/album"
	"github.com/3nderXP/elo/internal/cli"
	"github.com/3nderXP/elo/internal/fabric"
	"github.com/3nderXP/elo/internal/forge"
	"github.com/3nderXP/elo/internal/ftb"
	"github.com/3nderXP/elo/internal/gift"
	"github.com/3nderXP/elo/internal/github"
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
	"github.com/3nderXP/elo/internal/update"
)

// Set at build time with -ldflags "-X main.version=v1.2.3".
var version = "development"

func main() {
	// Before anything looks for a folder.
	if err := platform.FollowPerson(); err != nil {
		stop(err)
	}
	home, err := storage.LocateHome(os.Getenv("ELO_HOME"))
	if err != nil {
		stop(err)
	}
	preferences := settings.PreferencesIn(home)
	messages := i18n.MessagesIn(i18n.Choose(os.Getenv, preferences.Language, platform.SystemLanguage()))
	client := modrinth.NewClient(version, cmp.Or(os.Getenv("ELO_MODRINTH_API"), modrinth.Address))
	feedTheBeast := ftb.NewClient(version, cmp.Or(os.Getenv("ELO_FTB_API"), ftb.Address), time.Now)
	library := instance.NewLibrary(home, time.Now)
	providers := addon.Providers{modrinth.Name: client, ftb.Name: feedTheBeast}
	hosts := modpack.Hosts{Archives: client, Lists: map[string]modpack.Lister{ftb.Name: feedTheBeast}}
	addons := addon.NewManager(home, library, providers, platform.Files{}, time.Now)
	links := link.NewManager(home, library, platform.Files{})
	replicas := replica.NewManager(home, library, links, platform.Files{})
	launchers := launcher.NewManager(home, platform.NewLaunchers(), platform.Files{})
	loaders := loader.NewManager(home, loader.Publishers{
		"fabric": fabric.NewClient(version, cmp.Or(os.Getenv("ELO_FABRIC_API"), fabric.Address)),
		"quilt":  fabric.NewQuiltClient(version, cmp.Or(os.Getenv("ELO_QUILT_API"), fabric.QuiltAddress)),
		"forge": forge.NewClient(version, cmp.Or(os.Getenv("ELO_FORGE_API"), forge.Address),
			cmp.Or(os.Getenv("ELO_FORGE_API"), forge.RecommendationsAddress), platform.NewJava()),
		"neoforge": forge.NewNeoForgeClient(version, cmp.Or(os.Getenv("ELO_NEOFORGE_API"), forge.NeoForgeAddress), platform.NewJava()),
	}, platform.Files{}, time.Now)
	gifts := gift.NewManager(home, github.NewGifts(version, githubAddress()), nameOfTheme)
	catalogs := icon.Catalogs{modrinth.Name: client, ftb.Name: feedTheBeast, github.AccountsName: github.NewAccounts(version, githubAddress())}
	core := tui.Core{
		Home:      home,
		Library:   library,
		Links:     links,
		Addons:    addons,
		Modpacks:  modpack.NewManager(home, library, addons, hosts, platform.Files{}),
		Replicas:  replicas,
		Parcels:   parcel.NewManager(home, library, replicas, platform.Files{}),
		Exporter:  modpack.NewExporter(home, library, replicas, client, platform.Files{}),
		Icons:     icon.NewCache(home, catalogs, time.Now),
		Albums:    album.NewReader(catalogs),
		Browser:   platform.Browser{},
		Portraits: icon.NewPortraits(home, library, platform.Files{}),
		Program:   newInstalledProgram(newProgram()),
		Files:     platform.NewFilePicker(),
		Launchers: launchers,
		Loaders:   loaders,
		Gifts:     gifts,

		Recommended: recommended.Addons,
	}
	interactive := newInterface(core, messages, preferences)
	app := cli.App{
		Version:      version,
		Messages:     messages,
		Home:         home,
		Now:          time.Now,
		Files:        platform.Files{},
		Providers:    providers,
		ModpackHosts: hosts,
		Publisher:    client,
		Launchers:    launchers,
		Loaders:      loaders,
		Gifts:        gifts,
		Console: cli.Console{
			Input:        cli.FileInput{File: os.Stdin},
			Stdout:       os.Stdout,
			Stderr:       os.Stderr,
			ShowsScreens: term.IsTerminal(int(os.Stdout.Fd())),
			ShowsNotices: term.IsTerminal(int(os.Stdout.Fd())) && term.IsTerminal(int(os.Stderr.Fd())),
		},
		Program:       newProgram(),
		OpenInterface: interactive.Run,
		OpenGuide:     interactive.RunGuide,
	}
	os.Exit(app.Run(os.Args[1:]))
}

func stop(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

func githubAddress() string { return cmp.Or(os.Getenv("ELO_GITHUB"), github.Address) }

func nameOfTheme(content []byte) (string, error) {
	read, err := theme.Read(content)
	return read.Name, err
}

func newProgram() cli.Program {
	return cli.Program{
		Executable: os.Executable,
		Icon:       branding.ShortcutIcon,
		System:     runtime.GOOS + "_" + runtime.GOARCH,
		Folder:     platform.InstallationFolder(),
		SearchPath: os.Getenv("PATH"),
		Releases:   github.NewReleases(version, githubAddress()),
		Runner:     platform.Programs{},
		Desktop:    platform.NewDesktop(),
		Leave:      platform.QuietPrograms{}.Leave,
		OpenIn:     platform.OpenIn,
	}
}

func newInstalledProgram(program cli.Program) tui.Program {
	executable, err := program.Executable()
	if err != nil {
		return tui.Program{}
	}
	installed, err := update.Locate(executable)
	if err != nil {
		return tui.Program{}
	}
	return tui.Program{
		IsInstalled:  true,
		Installation: installed,
		Updater: update.Updater{
			Installation: installed,
			Releases:     program.Releases,
			Runner:       platform.QuietPrograms{},
			System:       program.System,
		},
		Desktop: program.Desktop,
		Restart: func() error { return platform.Become(installed.Program()) },
	}
}

func newInterface(core tui.Core, messages i18n.Messages, preferences settings.Preferences) *tui.App {
	return tui.New(tui.Options{
		Version:         version,
		Messages:        messages,
		MessagesIn:      messagesIn,
		Core:            core,
		Preferences:     preferences,
		WithoutMotion:   os.Getenv("ELO_MOTION") == "off",
		WithoutIcons:    os.Getenv("ELO_ICONS") == "off",
		AsksPreferences: !settings.HasPreferences(core.Home),
		OpenKeyboard:    platform.OpenKeyboard,
	})
}

// messagesIn follows a choice of the user even where ELO_LANG is set, or the choice would
// seem to do nothing.
func messagesIn(language string) i18n.Messages {
	if language == "" {
		return i18n.MessagesIn(i18n.Detect(os.Getenv, platform.SystemLanguage()))
	}
	return i18n.MessagesIn(i18n.Language(language))
}

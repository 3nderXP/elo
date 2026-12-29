package explain

import (
	"cmp"
	"context"
	"errors"
	"strings"

	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/loader"
)

// LoaderOfModpack tells who installs it: Elo or the launcher.
func LoaderOfModpack(target instance.Target, release string, text i18n.ModpackMessages) string {
	name := strings.TrimSpace(LoaderName(target.Loader) + " " + release)
	if loader.CanInstall(target.Loader) {
		return text.LoaderWithPlay(name)
	}
	return text.LoaderNotInstalled(name, string(target.Version))
}

// LoaderToInstall tells what Play does before it opens the launcher, and what to do there.
func LoaderToInstall(missing loader.Installation, text i18n.LauncherMessages) string {
	name, minecraft := LoaderName(missing.Target.Loader), string(missing.Target.Version)
	explanation := text.InstallsLoader(name, minecraft)
	if missing.RunsInstaller() {
		explanation += " " + text.RunsInstaller(name)
	}
	return explanation + "\n\n" + WhatToStart(missing, text)
}

// StageOfLoader tells what an installation is doing.
func StageOfLoader(stage loader.Stage, text i18n.LauncherMessages) string {
	return map[loader.Stage]string{
		loader.Downloading:      text.DownloadingLoader,
		loader.RunningInstaller: text.RunningInstaller,
		loader.Saving:           text.SavingLoader,
	}[stage]
}

func releaseOf(wanted loader.Wanted) string {
	return strings.TrimSpace(LoaderName(wanted.Target.Loader) + " " + wanted.Release)
}

// canInstallByHand is false when the user stopped it, and when no launcher could install it either.
func canInstallByHand(missing loader.NotInstalledError) bool {
	_, doesNotExist := errors.AsType[loader.NoReleaseError](missing)
	return !doesNotExist && !errors.Is(missing, context.Canceled)
}

func WhatToStart(installed loader.Installation, text i18n.LauncherMessages) string {
	return text.WhatToStart(cmp.Or(installed.Name(), neededVersion(installed.Target, "", text)))
}

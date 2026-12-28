package explain

import (
	"cmp"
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
	return text.InstallsLoader(name, minecraft) + "\n\n" + WhatToStart(missing, text)
}

func WhatToStart(installed loader.Installation, text i18n.LauncherMessages) string {
	return text.WhatToStart(cmp.Or(installed.Name(), neededVersion(installed.Target, "", text)))
}

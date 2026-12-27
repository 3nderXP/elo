package explain

import (
	"cmp"

	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/instance"
)

// WhatToChoose tells what to do in the launcher. The profile is empty in the launchers that have
// none, and so is the version of a loader that is not known.
func WhatToChoose(target instance.Target, loaderVersion, profile string, text i18n.LauncherMessages) string {
	version := neededVersion(target, loaderVersion, text)
	if profile != "" {
		return text.InProfile(profile, version)
	}
	return text.WhatToChoose(version)
}

func neededVersion(target instance.Target, loaderVersion string, text i18n.LauncherMessages) string {
	if target.Version == "" || target.Version == instance.UnknownVersion {
		return text.AnyVersion
	}
	version := "Minecraft " + string(target.Version)
	if target.Loader == "" || target.Loader == instance.Vanilla || target.Loader == instance.UnknownLoader {
		return version
	}
	loader := loaderName(target.Loader)
	if loaderVersion != "" {
		loader += " " + loaderVersion
	}
	return text.WithLoader(version, loader)
}

func loaderName(loader instance.Loader) string {
	return cmp.Or(map[instance.Loader]string{
		"fabric": "Fabric", "forge": "Forge", "neoforge": "NeoForge", "quilt": "Quilt",
	}[loader], string(loader))
}

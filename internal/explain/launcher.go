package explain

import (
	"cmp"

	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/launcher"
)

// GameStarts is about a launcher that starts the game by itself.
func GameStarts(chosen launcher.Launcher, target instance.Target, text i18n.LauncherMessages) string {
	return text.Starts(chosen.Name, neededVersion(target, "", text))
}

// UserStarts is about a launcher where the user starts the game, and has what to do there.
func UserStarts(chosen launcher.Launcher, target instance.Target, whatToDo string, text i18n.LauncherMessages) string {
	explanation := text.Opens(chosen.Name) + " " + whatToDo
	if !chosen.StartsGame || !isKnown(target.Version) {
		return explanation
	}
	return explanation + "\n\n" + text.StartsLater
}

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
	if !isKnown(target.Version) {
		return text.AnyVersion
	}
	version := "Minecraft " + string(target.Version)
	if target.Loader == "" || target.Loader == instance.Vanilla || target.Loader == instance.UnknownLoader {
		return version
	}
	loader := LoaderName(target.Loader)
	if loaderVersion != "" {
		loader += " " + loaderVersion
	}
	return text.WithLoader(version, loader)
}

func isKnown(version instance.MinecraftVersion) bool {
	return version != "" && version != instance.UnknownVersion
}

func LoaderName(loader instance.Loader) string {
	return cmp.Or(map[instance.Loader]string{
		"fabric": "Fabric", "forge": "Forge", "neoforge": "NeoForge", "quilt": "Quilt",
	}[loader], string(loader))
}

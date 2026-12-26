package explain

import (
	"cmp"

	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/instance"
)

// WhatToChoose tells which version of the game the instance needs. The version of the loader
// is empty when it is not known.
func WhatToChoose(target instance.Target, loaderVersion string, text i18n.LauncherMessages) string {
	if target.Version == "" || target.Version == instance.UnknownVersion {
		return text.WhatToChoose(text.AnyVersion)
	}
	version := "Minecraft " + string(target.Version)
	if target.Loader == "" || target.Loader == instance.Vanilla || target.Loader == instance.UnknownLoader {
		return text.WhatToChoose(version)
	}
	loader := loaderName(target.Loader)
	if loaderVersion != "" {
		loader += " " + loaderVersion
	}
	return text.WhatToChoose(text.WithLoader(version, loader))
}

func loaderName(loader instance.Loader) string {
	return cmp.Or(map[instance.Loader]string{
		"fabric": "Fabric", "forge": "Forge", "neoforge": "NeoForge", "quilt": "Quilt",
	}[loader], string(loader))
}

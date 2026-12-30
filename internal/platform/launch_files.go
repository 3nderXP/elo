package platform

import (
	"path/filepath"
	"strings"

	"github.com/3nderXP/elo/internal/update"
)

const (
	launchFileMark = "# " + bundleMark
	warpAddress    = "warp://launch/Elo%20CLI"
)

// launchFile is what a terminal reads, when it does not accept a program in its command.
type launchFile struct {
	place func(Desktop) string
	// content has the mark of Elo in a line of its own.
	content func(home, command string) string
}

// launchFiles has one for each mode that needs it.
var launchFiles = map[update.LaunchMode]launchFile{
	update.WarpFile: {place: Desktop.warpFile, content: warpConfiguration},
}

func isOwnLaunchFile(path string) bool { return hasLine(path, launchFileMark) }

// warpFile follows https://docs.warp.dev/terminal/settings/file-locations
func (d Desktop) warpFile() string {
	folder := filepath.Join(d.data(), "warp-terminal")
	switch d.system {
	case "darwin":
		folder = filepath.Join(d.home(), ".warp")
	case "windows":
		folder = filepath.Join(d.programData(), "warp", "Warp", "data")
	}
	return filepath.Join(folder, "launch_configurations", "elo-cli.yaml")
}

// warpConfiguration follows https://docs.warp.dev/terminal/sessions/launch-configurations
func warpConfiguration(home, command string) string {
	return launchFileMark + `
---
name: Elo CLI
windows:
  - tabs:
      - title: Elo
        layout:
          cwd: ` + quoteForYAML(home) + `
          commands:
            - exec: ` + quoteForYAML(command) + "\n"
}

// commandForWarp is only the name on Windows, where the shells of Warp do not agree on how to write a
// path with spaces, and all of them find the command.
func (d Desktop) commandForWarp(command string) string {
	if d.system == "windows" {
		return commandName(command)
	}
	return command
}

func quoteForYAML(text string) string {
	return "'" + strings.ReplaceAll(text, "'", "''") + "'"
}

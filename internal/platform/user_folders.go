package platform

import (
	"bufio"
	"cmp"
	"os"
	"path/filepath"
	"strings"
)

// home is empty only where no variable of the system has it.
func (d Desktop) home() string { return cmp.Or(d.getenv("HOME"), d.getenv("USERPROFILE")) }

func (d Desktop) data() string {
	return cmp.Or(d.getenv("XDG_DATA_HOME"), filepath.Join(d.home(), ".local", "share"))
}

// programData is where the programs of each system keep their files.
func (d Desktop) programData() string {
	switch d.system {
	case "darwin":
		return filepath.Join(d.home(), "Library", "Application Support")
	case "windows":
		return d.getenv("APPDATA")
	}
	return d.data()
}

// userFolder returns a folder such as Desktop, which has a translated name in Linux. See
// https://www.freedesktop.org/wiki/Software/xdg-user-dirs/
func (d Desktop) userFolder(name string) string {
	usual := filepath.Join(d.home(), name)
	configuration := cmp.Or(d.getenv("XDG_CONFIG_HOME"), filepath.Join(d.home(), ".config"))
	line, exists := valueIn(filepath.Join(configuration, "user-dirs.dirs"), "XDG_"+strings.ToUpper(name)+"_DIR")
	if !exists {
		return usual
	}
	return strings.Replace(strings.Trim(line, `"`), "$HOME", d.home(), 1)
}

// valueIn reads only one key, because these files may also have accounts.
func valueIn(path, key string) (value string, exists bool) {
	file, err := os.Open(path)
	if err != nil {
		return "", false
	}
	defer file.Close()
	lines := bufio.NewScanner(file)
	for lines.Scan() {
		if name, text, isPair := strings.Cut(lines.Text(), "="); isPair && strings.TrimSpace(name) == key {
			return strings.TrimSpace(text), true
		}
	}
	return "", false
}

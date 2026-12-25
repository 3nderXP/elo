package platform

import (
	"os"
	"path/filepath"
	"runtime"
)

// DefaultMinecraftDirectory returns where the official launcher keeps the game. It
// is a suggestion: the directory may not exist.
func DefaultMinecraftDirectory() string {
	home, _ := os.UserHomeDir()
	switch runtime.GOOS {
	case "darwin":
		return filepath.Join(home, "Library", "Application Support", "minecraft")
	case "windows":
		return filepath.Join(os.Getenv("APPDATA"), ".minecraft")
	}
	return filepath.Join(home, ".minecraft")
}

package platform

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/3nderXP/elo/internal/update"
)

const bundleDescription = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleDisplayName</key>
  <string>Elo</string>
  <key>CFBundleExecutable</key>
  <string>Elo</string>
  <key>CFBundleIdentifier</key>
  <string>io.github.3nderxp.elo</string>
  <key>CFBundleName</key>
  <string>Elo</string>
  <key>CFBundlePackageType</key>
  <string>APPL</string>
  <key>CFBundleVersion</key>
  <string>1</string>
  <key>CFBundleShortVersionString</key>
  <string>1.0</string>
  <key>CFBundleIconFile</key>
  <string>EloIcon.png</string>
  <key>LSUIElement</key>
  <true/>
</dict>
</plist>
`

// createBundle makes the application of macOS, which is a directory. It replaces the
// previous one only when the new one is complete.
func createBundle(path string, installed update.Installation) error {
	temporary := filepath.Join(filepath.Dir(path), ".Elo.app.new")
	if err := os.RemoveAll(temporary); err != nil {
		return err
	}
	if err := fillBundle(temporary, installed); err != nil {
		return errors.Join(err, os.RemoveAll(temporary))
	}
	if err := os.RemoveAll(path); err != nil {
		return err
	}
	return os.Rename(temporary, path)
}

func fillBundle(bundle string, installed update.Installation) error {
	icon, err := os.ReadFile(installed.Icon())
	if err != nil {
		return err
	}
	starter := "#!/bin/sh\nexec " + quoteForShell(installed.Program()) + " launch\n"
	for _, file := range []struct {
		path    string
		content []byte
		mode    os.FileMode
	}{
		{"Contents/MacOS/Elo", []byte(starter), 0o755},
		{"Contents/Info.plist", []byte(bundleDescription), 0o644},
		{"Contents/Resources/EloIcon.png", icon, 0o644},
		{bundleMarkFile, []byte(bundleMark + "\n"), 0o644},
	} {
		path := filepath.Join(bundle, file.path)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, file.content, file.mode); err != nil {
			return err
		}
	}
	return nil
}

func quoteForShell(text string) string {
	return "'" + strings.ReplaceAll(text, "'", `'\''`) + "'"
}

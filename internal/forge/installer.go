package forge

import (
	"archive/zip"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/3nderXP/elo/internal/loader"
)

// largestLibrary is far above the 5 MB of the old versions.
const largestLibrary = 256 << 20

type installer struct {
	path   string
	wanted loader.Wanted
	java   Java
}

// instructions are what an installer has inside. Only the ones for old versions of the game have the
// version there, and they cannot run without a window.
type instructions struct {
	Install struct {
		// Library is the name of the file in Maven.
		Library string `json:"path"`
		File    string `json:"filePath"`
	} `json:"install"`
	Version json.RawMessage `json:"versionInfo"`
}

func (i installer) installIn(ctx context.Context, folder string, report func(loader.Stage)) error {
	archive, err := zip.OpenReader(i.path)
	if err != nil {
		return i.invalid()
	}
	defer archive.Close()
	var inside instructions
	content, err := readFrom(archive, "install_profile.json", largestAnswer)
	if err != nil || json.Unmarshal(content, &inside) != nil {
		return i.invalid()
	}
	if len(inside.Version) > 0 {
		return i.extract(archive, inside, folder)
	}
	report(loader.RunningInstaller)
	return i.run(ctx, folder)
}

func (i installer) invalid() error {
	return loader.InvalidDescriptionError{Loader: i.wanted.Target.Loader}
}

// extract does what the old installers do. The ones before Minecraft 1.7.10 also change the file of
// the game, so they are left to the launcher.
func (i installer) extract(archive *zip.ReadCloser, inside instructions, folder string) error {
	var version struct {
		Extends string `json:"inheritsFrom"`
	}
	if json.Unmarshal(inside.Version, &version) != nil {
		return i.invalid()
	}
	if version.Extends == "" {
		return loader.TooOldError{Wanted: i.wanted}
	}
	path, isValid := pathOfLibrary(inside.Install.Library)
	library, err := readFrom(archive, inside.Install.File, largestLibrary)
	if err != nil || !isValid {
		return i.invalid()
	}
	path = filepath.Join(folder, "libraries", path)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(path, library, 0o644); err != nil {
		return err
	}
	return loader.WriteVersion(folder, i.wanted.Target.Loader, inside.Version)
}

// pathOfLibrary turns "net.minecraftforge:forge:1.0" into "net/minecraftforge/forge/1.0/forge-1.0.jar".
func pathOfLibrary(name string) (path string, isValid bool) {
	parts := strings.Split(name, ":")
	if len(parts) != 3 {
		return "", false
	}
	group, project, version := strings.ReplaceAll(parts[0], ".", "/"), parts[1], parts[2]
	path = filepath.FromSlash(group + "/" + project + "/" + version + "/" + project + "-" + version + ".jar")
	return path, filepath.IsLocal(path)
}

func readFrom(archive *zip.ReadCloser, name string, largest int64) ([]byte, error) {
	file, err := archive.Open(name)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	content, err := io.ReadAll(io.LimitReader(file, largest+1))
	if err == nil && int64(len(content)) > largest {
		err = io.ErrShortBuffer
	}
	return content, err
}

// run gives the installer a folder that looks like the one of the game, because it refuses any other.
func (i installer) run(ctx context.Context, folder string) error {
	list := filepath.Join(folder, "launcher_profiles.json")
	if err := os.WriteFile(list, []byte(`{"profiles":{}}`), 0o600); err != nil {
		return err
	}
	err := i.java.Run(ctx, filepath.Dir(i.path), "-Djava.awt.headless=true", "-jar", i.path, "--installClient", folder)
	if err == nil || ctx.Err() != nil {
		return err
	}
	if errors.Is(err, loader.ErrNoJava) {
		return loader.NoJavaError{Wanted: i.wanted}
	}
	return loader.InstallerError{Cause: err}
}

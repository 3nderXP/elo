package forge_test

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha512"
	"encoding/hex"
	"errors"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/forge"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/loader"
)

const (
	forgePath    = "/net/minecraftforge/forge"
	neoForgePath = "/net/neoforged/neoforge"
	oldNeoForge  = "/net/neoforged/forge"
)

// java stands in for the program that runs the installers.
type java struct {
	arguments []string
	failure   error
}

func (j *java) Run(_ context.Context, _ string, arguments ...string) error {
	j.arguments = arguments
	return j.failure
}

func versions(names ...string) string {
	return "<metadata><versioning><versions><version>" + strings.Join(names, "</version><version>") + "</version></versions></versioning></metadata>"
}

func installerWith(t *testing.T, files map[string]string) string {
	t.Helper()
	var content bytes.Buffer
	archive := zip.NewWriter(&content)
	for name, text := range files {
		file, err := archive.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := file.Write([]byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	return content.String()
}

// newService also answers the checksum of each file.
func newService(t *testing.T, answers map[string]string) string {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if answer, found := answers[request.URL.Path]; found {
			writer.Write([]byte(answer))
			return
		}
		answer, found := answers[strings.TrimSuffix(request.URL.Path, ".sha512")]
		if !found {
			writer.WriteHeader(http.StatusNotFound)
			return
		}
		sum := sha512.Sum512([]byte(answer))
		writer.Write([]byte(hex.EncodeToString(sum[:])))
	}))
	t.Cleanup(server.Close)
	return server.URL
}

func TestFindsTheReleasesForEachVersionOfTheGame(t *testing.T) {
	address := newService(t, map[string]string{
		forgePath + "/maven-metadata.xml":    versions("1.20.1-47.4.32", "1.20.1-47.4.10", "1.20-46.0.14", "1.7.10-10.13.4.1614-1.7.10", "1.7.10_pre4-10.12.2.1149-prerelease"),
		forgePath + "/promotions_slim.json":  `{"promos":{"1.20.1-recommended":"47.4.10","1.20.1-latest":"47.4.32","1.7.10-latest":"10.13.4.1614"}}`,
		neoForgePath + "/maven-metadata.xml": versions("21.0.167", "21.1.269", "21.1.9-beta", "21.10.5", "26.1.0.19-beta", "26.1.0.0-alpha.1+snapshot-1", "26.1.2.130"),
		oldNeoForge + "/maven-metadata.xml":  versions("1.20.1-47.1.106", "47.1.82"),
	})
	forgeClient, neoForgeClient := forge.NewClient("v1", address, address, nil), forge.NewNeoForgeClient("v1", address, nil)
	for name, test := range map[string]struct {
		client loader.Publisher
		game   instance.MinecraftVersion
		want   []loader.Release
	}{
		"recommended by Forge":      {forgeClient, "1.20.1", []loader.Release{{Version: "47.4.32"}, {Version: "47.4.10", IsStable: true}}},
		"the game twice":            {forgeClient, "1.7.10", []loader.Release{{Version: "10.13.4.1614"}}},
		"no Forge":                  {forgeClient, "9.9.9", []loader.Release{}},
		"NeoForge":                  {neoForgeClient, "1.21.1", []loader.Release{{Version: "21.1.269", IsStable: true}, {Version: "21.1.9-beta"}}},
		"NeoForge without a patch":  {neoForgeClient, "1.21", []loader.Release{{Version: "21.0.167", IsStable: true}}},
		"NeoForge of a year":        {neoForgeClient, "26.1.2", []loader.Release{{Version: "26.1.2.130", IsStable: true}}},
		"NeoForge of a new year":    {neoForgeClient, "26.1", []loader.Release{{Version: "26.1.0.19-beta"}}},
		"the first NeoForge":        {neoForgeClient, "1.20.1", []loader.Release{{Version: "47.1.106", IsStable: true}}},
		"before NeoForge":           {neoForgeClient, "1.19.2", []loader.Release{}},
		"not a version of the game": {neoForgeClient, "1", []loader.Release{}},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := test.client.Releases(t.Context(), test.game)
			if err != nil || !reflect.DeepEqual(got, test.want) {
				t.Errorf("got %v, %v, want %v", got, err, test.want)
			}
		})
	}
}

func prepare(t *testing.T, client loader.Publisher, target instance.Target, release string) (folder string, stages []loader.Stage, err error) {
	t.Helper()
	folder = t.TempDir()
	err = client.Prepare(t.Context(), loader.Wanted{Target: target, Release: release}, folder, func(stage loader.Stage) { stages = append(stages, stage) })
	return folder, stages, err
}

func TestRunsTheInstallerInTheFolder(t *testing.T) {
	address := newService(t, map[string]string{
		neoForgePath + "/maven-metadata.xml":                       versions("21.1.269"),
		neoForgePath + "/21.1.269/neoforge-21.1.269-installer.jar": installerWith(t, map[string]string{"install_profile.json": `{"spec":1}`}),
	})
	runner := &java{}
	folder, stages, err := prepare(t, forge.NewNeoForgeClient("v1", address, runner), instance.Target{Version: "1.21.1", Loader: "neoforge"}, "21.1.269")
	if err != nil || !reflect.DeepEqual(stages, []loader.Stage{loader.RunningInstaller}) {
		t.Fatalf("got %v, stages %v", err, stages)
	}
	last := runner.arguments[len(runner.arguments)-2:]
	if !reflect.DeepEqual(last, []string{"--installClient", folder}) {
		t.Errorf("arguments: %v", runner.arguments)
	}
	if _, err := os.Stat(filepath.Join(folder, "launcher_profiles.json")); err != nil {
		t.Error("the installer refuses a folder without the list of a launcher")
	}
}

func TestOldInstallersAreExtracted(t *testing.T) {
	const version = "1.7.10-10.13.4.1614-1.7.10"
	installer := func(profile string) string {
		return installerWith(t, map[string]string{"install_profile.json": profile, "universal.jar": "the library"})
	}
	const install = `"install":{"path":"net.minecraftforge:forge:1.7.10-10.13.4.1614-1.7.10","filePath":"universal.jar"}`
	for name, test := range map[string]struct {
		installer string
		want      any
	}{
		"complete":          {installer: installer(`{` + install + `,"versionInfo":{"id":"1.7.10-Forge","inheritsFrom":"1.7.10","mainClass":"Launch"}}`)},
		"changes the game":  {installer(`{` + install + `,"versionInfo":{"id":"1.7.2-Forge","mainClass":"Launch"}}`), new(loader.TooOldError)},
		"another folder":    {installer(`{"install":{"path":"..:..:x","filePath":"universal.jar"},"versionInfo":{"id":"1","inheritsFrom":"1","mainClass":"L"}}`), new(loader.InvalidDescriptionError)},
		"without its files": {installer(`{"install":{"path":"a:b:1","filePath":"gone.jar"},"versionInfo":{"id":"1","inheritsFrom":"1","mainClass":"L"}}`), new(loader.InvalidDescriptionError)},
		"not an archive":    {"<html>", new(loader.InvalidDescriptionError)},
		"without a profile": {installerWith(t, nil), new(loader.InvalidDescriptionError)},
	} {
		t.Run(name, func(t *testing.T) {
			address := newService(t, map[string]string{
				forgePath + "/maven-metadata.xml":                                  versions(version),
				forgePath + "/" + version + "/forge-" + version + "-installer.jar": test.installer,
			})
			runner := &java{failure: errors.New("it has no option to run without a window")}
			folder, _, err := prepare(t, forge.NewClient("v1", address, address, runner), instance.Target{Version: "1.7.10", Loader: "forge"}, "10.13.4.1614")
			if runner.arguments != nil {
				t.Error("it ran the installer")
			}
			if test.want != nil {
				if !errors.As(err, test.want) {
					t.Errorf("got %v, want %T", err, test.want)
				}
				return
			}
			library, _ := os.ReadFile(filepath.Join(folder, "libraries/net/minecraftforge/forge", version, "forge-"+version+".jar"))
			if err != nil || string(library) != "the library" {
				t.Errorf("got %q, %v", library, err)
			}
			if _, err := os.Stat(filepath.Join(folder, "versions/1.7.10-Forge/1.7.10-Forge.json")); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestSaysWhyItCannotInstall(t *testing.T) {
	const installer = forgePath + "/1.20.1-47.4.32/forge-1.20.1-47.4.32-installer.jar"
	profile := installerWith(t, map[string]string{"install_profile.json": `{"spec":1}`})
	target := instance.Target{Version: "1.20.1", Loader: "forge"}
	for name, test := range map[string]struct {
		release string
		files   map[string]string
		failure error
		want    any
	}{
		"no such release":   {"99.0", nil, nil, new(loader.NoReleaseError)},
		"without installer": {"47.4.32", nil, nil, new(loader.TooOldError)},
		"another content":   {"47.4.32", map[string]string{installer: profile, installer + ".sha512": strings.Repeat("0", 128)}, nil, new(addon.CorruptDownloadError)},
		"no Java":           {"47.4.32", map[string]string{installer: profile}, loader.ErrNoJava, new(loader.NoJavaError)},
		"stopped":           {"47.4.32", map[string]string{installer: profile}, errors.New("There was an error"), new(loader.InstallerError)},
	} {
		t.Run(name, func(t *testing.T) {
			files := map[string]string{forgePath + "/maven-metadata.xml": versions("1.20.1-47.4.32")}
			maps.Copy(files, test.files)
			address := newService(t, files)
			_, _, err := prepare(t, forge.NewClient("v1", address, address, &java{failure: test.failure}), target, test.release)
			if !errors.As(err, test.want) {
				t.Errorf("got %v, want %T", err, test.want)
			}
		})
	}
}

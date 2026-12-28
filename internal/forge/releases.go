package forge

import (
	"context"
	"encoding/xml"
	"io"
	"slices"
	"strings"

	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/loader"
	"github.com/3nderXP/elo/internal/web"
)

// published is a release and where its installer is.
type published struct {
	loader.Release
	// project is a folder of the repository, such as "net/minecraftforge/forge".
	project string
	// version is the one of the project, which may also have the one of the game.
	version string
}

func (p published) installer() string {
	name := p.project[strings.LastIndex(p.project, "/")+1:]
	return p.project + "/" + p.version + "/" + name + "-" + p.version + "-installer.jar"
}

// Releases marks as stable only the one that Forge recommends. NeoForge says it in the version.
func (c Client) Releases(ctx context.Context, game instance.MinecraftVersion) ([]loader.Release, error) {
	found, err := c.published(ctx, game)
	if err != nil {
		return nil, err
	}
	releases := make([]loader.Release, len(found))
	for i, one := range found {
		releases[i] = one.Release
	}
	if c.recommendations == "" {
		return releases, nil
	}
	recommended, err := c.recommended(ctx, game)
	for i := range releases {
		releases[i].IsStable = releases[i].Version == recommended
	}
	return releases, err
}

func (c Client) published(ctx context.Context, game instance.MinecraftVersion) ([]published, error) {
	project := c.projectFor(game)
	if project.name == "" {
		return nil, nil
	}
	versions, err := c.versions(ctx, project.name)
	if err != nil {
		return nil, err
	}
	var found []published
	for _, version := range versions {
		release, isForGame := project.releaseIn(version)
		if isForGame {
			one := loader.Release{Version: release, IsStable: !strings.Contains(release, "-")}
			found = append(found, published{Release: one, project: project.name, version: version})
		}
	}
	return found, nil
}

func (c Client) versions(ctx context.Context, project string) ([]string, error) {
	body, err := c.web.Open(ctx, c.address+"/"+project+"/maven-metadata.xml")
	if err != nil {
		return nil, c.failure(err)
	}
	defer body.Close()
	var answer struct {
		Versions []string `xml:"versioning>versions>version"`
	}
	if err := xml.NewDecoder(io.LimitReader(body, largestAnswer)).Decode(&answer); err != nil {
		return nil, c.failure(err)
	}
	return answer.Versions, nil
}

func (c Client) recommended(ctx context.Context, game instance.MinecraftVersion) (string, error) {
	body, err := c.web.Open(ctx, c.recommendations+"/"+forgeProject+"/promotions_slim.json")
	if err != nil {
		return "", c.failure(err)
	}
	var answer struct {
		Promotions map[string]string `json:"promos"`
	}
	if err := web.Decode(body, largestAnswer, &answer); err != nil {
		return "", c.failure(err)
	}
	return answer.Promotions[string(game)+"-recommended"], nil
}

const (
	forgeProject    = "net/minecraftforge/forge"
	neoForgeProject = "net/neoforged/neoforge"
	// firstNeoForge has only the versions for Minecraft 1.20.1, numbered as Forge does.
	firstNeoForge = "net/neoforged/forge"
)

// project has the versions for one version of the game, which start in the same way.
type project struct {
	name  string
	start string
	// repeatsStart is true when the start is a part of the release.
	repeatsStart bool
}

func forgeFor(game instance.MinecraftVersion) project {
	return project{name: forgeProject, start: string(game) + "-"}
}

// neoForgeFor follows the numbers of NeoForge: 21.1.x is for Minecraft 1.21.1, 21.0.x is for 1.21,
// and 26.1.2.x is for 26.1.2. See https://docs.neoforged.net/docs/gettingstarted/versioning
func neoForgeFor(game instance.MinecraftVersion) project {
	if game == "1.20.1" {
		return project{name: firstNeoForge, start: "1.20.1-"}
	}
	numbers := strings.Split(string(game), ".")
	expected := 3
	if numbers[0] == "1" {
		numbers, expected = numbers[1:], 2
	}
	if len(numbers) == 0 || len(numbers) > expected || slices.Contains(numbers, "") {
		return project{}
	}
	for len(numbers) < expected {
		numbers = append(numbers, "0")
	}
	return project{name: neoForgeProject, start: strings.Join(numbers, ".") + ".", repeatsStart: true}
}

// releaseIn leaves out what NeoForge made for snapshots of the game, which have a "+".
func (p project) releaseIn(version string) (release string, isForGame bool) {
	release, isForGame = strings.CutPrefix(version, p.start)
	if !isForGame || strings.Contains(version, "+") {
		return "", false
	}
	if p.repeatsStart {
		return version, true
	}
	// Some old versions of Forge repeat the game at the end, as in "1.7.10-10.13.4.1614-1.7.10".
	release, _, _ = strings.Cut(release, "-")
	return release, true
}

package addon

import (
	"context"
	"slices"
	"strings"
)

// planner finds an addon and everything it needs.
type planner struct {
	source     string
	provider   Provider
	needs      Needs
	platform   Platform
	directory  string
	registered registry
	visited    map[Key]bool
	steps      []Step
}

func (p *planner) request(ctx context.Context, idOrSlug string) error {
	project, err := p.provider.Project(ctx, idOrSlug)
	if err != nil {
		return err
	}
	if project.Type == Shader && p.platform == "" {
		return ShaderPlatformNeededError{}
	}
	if project.Type != Shader && p.platform != "" {
		return PlatformNotAllowedError{}
	}
	_, err = p.add(ctx, project, Dependency{}, false)
	return err
}

// add plans a project before what it needs, so the list starts with the most
// important. A project that needs itself, even indirectly, is planned once.
func (p *planner) add(ctx context.Context, project Project, chosen Dependency, isDependency bool) (Key, error) {
	key := NewKey(p.source, project.ID)
	if p.visited[key] {
		return key, nil
	}
	p.visited[key] = true
	if project.Type.folder() == "" {
		return "", UnsupportedTypeError{Name: project.Name, Type: project.Type}
	}

	if existing, managed := p.registered.find(key); managed && p.isPresent(existing) {
		return key, p.keep(ctx, existing, isDependency)
	}

	release, err := p.release(ctx, project, chosen.ReleaseID)
	if err != nil {
		return "", err
	}
	at := len(p.steps)
	p.steps = append(p.steps, Step{})
	dependencies, err := p.addDependencies(ctx, release)
	if err != nil {
		return "", err
	}
	record := newRecord(key, project, release)
	record.IsDependency = isDependency
	record.Dependencies = dependencies
	p.steps[at], err = p.step(record, release.File)
	return key, err
}

func (p *planner) isPresent(record Record) bool {
	return record.File.isValid() && exists(record.File.in(p.directory))
}

// keep also looks for what the addon needs, because the user may have deleted it.
func (p *planner) keep(ctx context.Context, record Record, isDependency bool) error {
	record.IsDependency = record.IsDependency && isDependency
	p.steps = append(p.steps, Step{Record: record, Action: Keep})
	for _, needed := range record.Dependencies {
		if err := p.addNeeded(ctx, needed); err != nil {
			return err
		}
	}
	return nil
}

func (p *planner) addNeeded(ctx context.Context, key Key) error {
	if p.visited[key] || key.provider() != p.source {
		return nil
	}
	if existing, managed := p.registered.find(key); managed && p.isPresent(existing) {
		p.visited[key] = true
		return p.keep(ctx, existing, true)
	}
	project, err := p.provider.Project(ctx, key.project())
	if err != nil {
		return err
	}
	_, err = p.add(ctx, project, Dependency{}, true)
	return err
}

func (p *planner) addDependencies(ctx context.Context, release Release) ([]Key, error) {
	var keys []Key
	for _, dependency := range release.Dependencies {
		project, err := p.dependencyProject(ctx, dependency)
		if err != nil {
			return nil, err
		}
		key, err := p.add(ctx, project, dependency, true)
		if err != nil {
			return nil, err
		}
		keys = append(keys, key)
	}
	return keys, nil
}

func (p *planner) dependencyProject(ctx context.Context, dependency Dependency) (Project, error) {
	if dependency.ProjectID != "" {
		return p.provider.Project(ctx, dependency.ProjectID)
	}
	release, err := findRelease(ctx, p.provider, dependency.ReleaseID)
	if err != nil {
		return Project{}, err
	}
	return p.provider.Project(ctx, release.ProjectID)
}

func (p *planner) release(ctx context.Context, project Project, chosenID string) (Release, error) {
	if chosenID != "" {
		return findRelease(ctx, p.provider, chosenID)
	}
	releases, err := p.provider.CompatibleReleases(ctx, project, needsFor(project.Type, p.needs, p.platform))
	if err != nil {
		return Release{}, err
	}
	if len(releases) == 0 {
		return Release{}, NoCompatibleReleaseError{Name: project.Name}
	}
	return releases[0], nil
}

func findRelease(ctx context.Context, provider Provider, id string) (Release, error) {
	releases, err := provider.Releases(ctx, []string{id})
	if err != nil {
		return Release{}, err
	}
	if len(releases) == 0 {
		return Release{}, ProjectNotFoundError{Text: id}
	}
	return releases[0], nil
}

// needsFor adapts the needs of an instance to a type of addon. The loader of mods
// means nothing to a resource pack or a shader.
func needsFor(kind Type, needs Needs, platform Platform) Needs {
	if kind == Modpack {
		needs.Loader = ""
	}
	if kind == ResourcePack {
		needs.Loader = "minecraft"
	}
	if kind == Shader {
		needs.Loader = string(platform)
	}
	return needs
}

func newRecord(key Key, project Project, release Release) Record {
	return Record{
		Key:               key,
		Slug:              project.Slug,
		Name:              project.Name,
		ReleaseID:         release.ID,
		ReleaseNumber:     release.Number,
		File:              File{Type: project.Type, Name: release.File.Name},
		SHA512:            strings.ToLower(release.File.SHA512),
		knowsDependencies: true,
	}
}

func (p *planner) step(record Record, remote RemoteFile) (Step, error) {
	if !record.File.isValid() || record.SHA512 == "" {
		return Step{}, CorruptDownloadError{Name: record.Name}
	}
	action, err := actionFor(record, p.registered, p.directory)
	if p.isPlanned(record.File) {
		action = Collide
	}
	return Step{Record: record, Action: action, remote: remote}, err
}

func (p *planner) isPlanned(file File) bool {
	return slices.ContainsFunc(p.steps, func(step Step) bool { return step.File == file })
}

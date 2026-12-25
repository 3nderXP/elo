package addon

import (
	"context"
	"io"
	"sync"

	"github.com/3nderXP/elo/internal/manifest"
)

// source is a provider that is asked only once for each thing while a change is planned.
type source struct {
	Provider
	name     string
	mutex    sync.Mutex
	contents map[string]manifest.Contents
	releases map[string][]Release
}

// sources has the providers that a plan uses.
type sources struct {
	providers Providers
	mutex     sync.Mutex
	open      map[string]*source
}

func newSources(providers Providers) *sources {
	return &sources{providers: providers, open: map[string]*source{}}
}

func (s *sources) find(name string) (*source, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if found, isOpen := s.open[name]; isOpen {
		return found, nil
	}
	provider, err := s.providers.find(name)
	if err != nil {
		return nil, err
	}
	s.open[name] = &source{
		Provider: provider, name: name,
		contents: map[string]manifest.Contents{}, releases: map[string][]Release{},
	}
	return s.open[name], nil
}

// CompatibleReleases expects the same needs for a project during a plan.
func (s *source) CompatibleReleases(ctx context.Context, project Project, needs Needs) ([]Release, error) {
	s.mutex.Lock()
	known, isKnown := s.releases[project.ID]
	s.mutex.Unlock()
	if isKnown {
		return known, nil
	}
	releases, err := s.Provider.CompatibleReleases(ctx, project, needs)
	if err != nil {
		return nil, err
	}
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.releases[project.ID] = releases
	return releases, nil
}

// peek reads what a mod says about itself without downloading all of it. Without an
// answer the requirements are not known, which the plan tells.
func (s *source) peek(ctx context.Context, release Release) (manifest.Contents, error) {
	s.mutex.Lock()
	known, isKnown := s.contents[release.ID]
	s.mutex.Unlock()
	if isKnown || release.File.Size == 0 {
		return known, nil
	}
	contents := s.readRemote(ctx, release.File)
	if ctx.Err() != nil {
		return manifest.Contents{}, ctx.Err()
	}
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.contents[release.ID] = contents
	return contents, nil
}

func (s *source) readRemote(ctx context.Context, file RemoteFile) manifest.Contents {
	reader := &remoteReader{size: file.Size, read: func(offset, length int64) ([]byte, error) {
		return s.ReadPart(ctx, file.Address, offset, length)
	}}
	// The list of a zip is at its end.
	if _, err := reader.fetch(max(0, file.Size-smallestPart), smallestPart); err != nil {
		return manifest.Contents{}
	}
	contents, err := manifest.Read(reader, file.Size)
	if err != nil {
		return manifest.Contents{}
	}
	return contents
}

const (
	smallestPart = 64 << 10
	largestPart  = 2 << 20
)

// remoteReader reads a file in pieces, which get larger when it is read in sequence.
type remoteReader struct {
	size  int64
	read  func(offset, length int64) ([]byte, error)
	parts []part
}

type part struct {
	offset  int64
	content []byte
}

func (p part) end() int64 { return p.offset + int64(len(p.content)) }

func (r *remoteReader) ReadAt(content []byte, offset int64) (count int, err error) {
	for count < len(content) {
		at := offset + int64(count)
		if at >= r.size {
			return count, io.EOF
		}
		found, err := r.partWith(at)
		if err != nil {
			return count, err
		}
		count += copy(content[count:], found.content[at-found.offset:])
	}
	return count, nil
}

func (r *remoteReader) partWith(offset int64) (part, error) {
	for _, known := range r.parts {
		if known.offset <= offset && offset < known.end() {
			return known, nil
		}
	}
	length := int64(smallestPart)
	if last := len(r.parts) - 1; last >= 0 && r.parts[last].end() == offset {
		length = min(2*int64(len(r.parts[last].content)), largestPart)
	}
	return r.fetch(offset, length)
}

func (r *remoteReader) fetch(offset, length int64) (part, error) {
	content, err := r.read(offset, min(length, r.size-offset))
	if err != nil {
		return part{}, err
	}
	if len(content) == 0 {
		return part{}, io.ErrUnexpectedEOF
	}
	found := part{offset: offset, content: content}
	r.parts = append(r.parts, found)
	return found, nil
}

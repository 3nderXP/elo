package storage

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// LinkedKeyPrefix starts the keys of the state file that tell which instance a
// path is linked to.
const LinkedKeyPrefix = "LINKED_"

type NewlineInValueError struct{}

func (NewlineInValueError) Error() string { return "a stored value cannot contain a newline" }

// Document is the content of a .conf file: one KEY=VALUE pair per line. Lines it
// does not understand are kept, because another Elo version may need them.
type Document struct {
	lines []string
}

func ReadDocument(path string) (Document, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return Document{}, err
	}
	text := strings.TrimSuffix(string(content), "\n")
	if text == "" {
		return Document{}, nil
	}
	return Document{lines: strings.Split(text, "\n")}, nil
}

func (d Document) Value(key string) string {
	for _, line := range d.lines {
		if value, found := strings.CutPrefix(line, key+"="); found {
			return unquote(value)
		}
	}
	return ""
}

// Values returns every pair. It suits files with many keys, where looking for each one
// would read the lines again and again.
func (d Document) Values() map[string]string {
	values := make(map[string]string, len(d.lines))
	for _, line := range d.lines {
		key, value, found := strings.Cut(line, "=")
		if _, repeated := values[key]; found && !repeated {
			values[key] = unquote(value)
		}
	}
	return values
}

func (d *Document) Set(key, value string) error {
	if strings.Contains(value, "\n") {
		return NewlineInValueError{}
	}
	prefix := key + "="
	found := false
	for i, line := range d.lines {
		if strings.HasPrefix(line, prefix) {
			d.lines[i] = prefix + value
			found = true
		}
	}
	if !found {
		d.lines = append(d.lines, prefix+value)
	}
	return nil
}

func (d *Document) Unset(key string) {
	d.lines = slices.DeleteFunc(d.lines, func(line string) bool {
		return strings.HasPrefix(line, key+"=")
	})
}

func (d Document) Keys() []string {
	var keys []string
	for _, line := range d.lines {
		if key, _, found := strings.Cut(line, "="); found {
			keys = append(keys, key)
		}
	}
	return keys
}

// Revert takes back what changed between two versions of the document, and keeps what was
// written after them. lists has the keys whose values are separated by commas.
func (d *Document) Revert(before, after Document, lists []string) error {
	old, changed, current := before.Values(), after.Values(), d.Values()
	for _, key := range slices.Concat(before.Keys(), after.Keys()) {
		previous, existed := old[key]
		next, exists := changed[key]
		now, remains := current[key]
		if existed == exists && previous == next {
			continue
		}
		if slices.Contains(lists, key) {
			if err := d.Set(key, revertList(now, previous, next)); err != nil {
				return err
			}
			continue
		}
		if now != next || remains != exists {
			continue
		}
		if !existed {
			d.Unset(key)
			continue
		}
		if err := d.Set(key, previous); err != nil {
			return err
		}
	}
	return nil
}

func revertList(current, before, after string) string {
	split := func(text string) []string {
		return slices.DeleteFunc(strings.Split(text, ","), func(item string) bool { return item == "" })
	}
	now, old, next := split(current), split(before), split(after)
	now = slices.DeleteFunc(now, func(item string) bool { return slices.Contains(next, item) && !slices.Contains(old, item) })
	for _, item := range old {
		if !slices.Contains(now, item) {
			now = append(now, item)
		}
	}
	return strings.Join(now, ",")
}

func (d Document) Write(path string) error { return WriteFile(path, []byte(d.text())) }

// WriteFile replaces the file in one step, so a reader never sees half of it.
func WriteFile(path string, content []byte) error {
	temporary, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".tmp.*")
	if err != nil {
		return err
	}
	defer os.Remove(temporary.Name())

	_, writeErr := temporary.Write(content)
	if err := errors.Join(writeErr, temporary.Sync(), temporary.Close()); err != nil {
		return err
	}
	return os.Rename(temporary.Name(), path)
}

func (d Document) text() string {
	if len(d.lines) == 0 {
		return ""
	}
	return strings.Join(d.lines, "\n") + "\n"
}

func unquote(value string) string {
	if len(value) >= 2 && strings.HasPrefix(value, `"`) && strings.HasSuffix(value, `"`) {
		return value[1 : len(value)-1]
	}
	return value
}

package addon

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/3nderXP/elo/internal/history"
)

// The game remembers which resource packs and shaders are on by the names of their files. An
// update changes the name, so without this they would be turned off, and a shader would lose
// its settings.

const (
	gameOptions   = "options.txt"
	chosenShader  = "shaderPack="
	settingsOfOne = ".txt"
)

// shaderChoices are the files of Iris and of OptiFine.
var shaderChoices = []string{"config/iris.properties", "optionsshaders.txt"}

type rename struct {
	before, after File
	// left is the old file on the disk, which may be off.
	left File
}

func (r registry) renamesTo(after registry) []rename {
	var renames []rename
	for _, record := range after.records {
		old, found := r.find(record.Key)
		// The game keeps the choice by the name of when the addon is on.
		before, after := old.File.On(), record.File.On()
		if found && before.Type == after.Type && before.Name != after.Name && after.Type != Mod {
			renames = append(renames, rename{before: before, after: after, left: old.File})
		}
	}
	return renames
}

// followNames leaves alone what the change already replaces.
func followNames(directory string, change *history.Change, renames []rename) error {
	for _, renamed := range renames {
		if !slices.Contains(change.Removed, renamed.left.String()) {
			continue
		}
		edits, err := renamed.edits(directory)
		if err != nil {
			return err
		}
		change.Edited = append(change.Edited, slices.DeleteFunc(edits, func(edit history.Edit) bool { return replaces(*change, edit.Path) })...)
		if settings := renamed.settings(); renamed.after.Type == Shader && canRename(directory, settings) &&
			!replaces(*change, settings.From) && !replaces(*change, settings.To) {
			change.Renamed = append(change.Renamed, settings)
		}
	}
	return nil
}

func replaces(change history.Change, path string) bool {
	return slices.Contains(change.Removed, path) ||
		slices.ContainsFunc(change.Placed, func(placed history.Placement) bool { return placed.Path == path })
}

func (r rename) settings() history.Renaming {
	return history.Renaming{From: r.before.String() + settingsOfOne, To: r.after.String() + settingsOfOne}
}

func canRename(directory string, names history.Renaming) bool {
	_, fromErr := os.Lstat(filepath.Join(directory, filepath.FromSlash(names.From)))
	_, toErr := os.Lstat(filepath.Join(directory, filepath.FromSlash(names.To)))
	return fromErr == nil && errors.Is(toErr, fs.ErrNotExist)
}

func (r rename) edits(directory string) ([]history.Edit, error) {
	if r.after.Type == ResourcePack {
		return editsIn(directory, gameOptions, r.packEdits)
	}
	var edits []history.Edit
	for _, file := range shaderChoices {
		found, err := editsIn(directory, file, r.shaderEdits)
		if err != nil {
			return nil, err
		}
		edits = append(edits, found...)
	}
	return edits, nil
}

func editsIn(directory, file string, find func(content string) []history.Edit) ([]history.Edit, error) {
	location := filepath.Join(directory, filepath.FromSlash(file))
	information, err := os.Lstat(location)
	if errors.Is(err, fs.ErrNotExist) || (err == nil && !information.Mode().IsRegular()) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	content, err := os.ReadFile(location)
	if err != nil {
		return nil, err
	}
	edits := find(string(content))
	for i := range edits {
		edits[i].Path = file
	}
	return edits, nil
}

var (
	packList   = regexp.MustCompile(`(?m)^(?:resourcePacks|incompatibleResourcePacks):.*$`)
	quotedText = regexp.MustCompile(`"(?:[^"\\]|\\.)*"`)
)

// packEdits also finds the names without file/, from versions before 1.13.
func (r rename) packEdits(options string) []history.Edit {
	var edits []history.Edit
	for _, list := range packList.FindAllString(options, -1) {
		for _, written := range quotedText.FindAllString(list, -1) {
			var name string
			if json.Unmarshal([]byte(written), &name) != nil {
				continue
			}
			folder, file := path.Split(name)
			if file != r.before.Name || (folder != "" && folder != "file/") {
				continue
			}
			edit := history.Edit{Before: written, After: asGameText(folder + r.after.Name)}
			if !slices.Contains(edits, edit) {
				edits = append(edits, edit)
			}
		}
	}
	return edits
}

// asGameText writes a text as the game does, so it can be found again after the game saves it.
func asGameText(text string) string {
	written, _ := json.Marshal(text)
	return strings.NewReplacer("'", `\u0027`, "=", `\u003d`).Replace(string(written))
}

func (r rename) shaderEdits(properties string) []history.Edit {
	for line := range strings.Lines(properties) {
		line = strings.TrimRight(line, "\r\n")
		value, found := strings.CutPrefix(line, chosenShader)
		if found && fromProperty(value) == r.before.Name {
			return []history.Edit{{Before: line, After: chosenShader + asProperty(r.after.Name)}}
		}
	}
	return nil
}

var propertyEscape = regexp.MustCompile(`(?:\\u[0-9A-Fa-f]{4})+|\\.`)

// fromProperty and asProperty follow the .properties files of Java.
func fromProperty(value string) string {
	return propertyEscape.ReplaceAllStringFunc(value, func(escaped string) string {
		codes := strings.Split(escaped, `\u`)[1:]
		if len(codes) == 0 {
			return strings.TrimPrefix(escaped, `\`)
		}
		units := make([]uint16, len(codes))
		for i, code := range codes {
			unit, _ := strconv.ParseUint(code, 16, 16)
			units[i] = uint16(unit)
		}
		return string(utf16.Decode(units))
	})
}

func asProperty(text string) string {
	var written strings.Builder
	for i, unit := range utf16.Encode([]rune(text)) {
		switch {
		case unit < ' ' || unit > '~':
			fmt.Fprintf(&written, `\u%04X`, unit)
		case strings.ContainsRune(`\:=#!`, rune(unit)) || (unit == ' ' && i == 0):
			written.WriteString(`\` + string(rune(unit)))
		default:
			written.WriteByte(byte(unit))
		}
	}
	return written.String()
}

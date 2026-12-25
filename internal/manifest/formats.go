package manifest

import (
	"bytes"
	"encoding/json"
	"strings"
)

// description is what one file of an archive says.
type description struct {
	mods []Mod
	// carried has the paths of other files inside the archive.
	carried []string
}

type format struct {
	path   string
	loader string // empty when the file only tells what the archive carries
	parse  func(text []byte, archive entries) (description, error)
}

var formats = []format{
	{path: "fabric.mod.json", loader: Fabric, parse: parseFabric},
	{path: "quilt.mod.json", loader: Quilt, parse: parseQuilt},
	{path: "mcmod.info", loader: Forge, parse: parseOldForge},
	{path: "META-INF/mods.toml", loader: Forge, parse: parseForge},
	{path: "META-INF/neoforge.mods.toml", loader: NeoForge, parse: parseForge},
	{path: "META-INF/jarjar/metadata.json", parse: parseCarriedByForge},
}

// decode accepts line breaks inside texts, which JSON forbids and the loaders accept.
func decode(text []byte, answer any) error {
	text = bytes.TrimPrefix(text, []byte("\xef\xbb\xbf"))
	return json.Unmarshal(bytes.Map(func(character rune) rune {
		if character < ' ' {
			return ' '
		}
		return character
	}, text), answer)
}

// oneOrMany is a text or a list of texts.
type oneOrMany []string

func (o *oneOrMany) UnmarshalJSON(text []byte) error {
	var one string
	if err := json.Unmarshal(text, &one); err == nil {
		*o = oneOrMany{one}
		return nil
	}
	return json.Unmarshal(text, (*[]string)(o))
}

func parseFabric(text []byte, _ entries) (description, error) {
	var read struct {
		ID          string
		Name        string
		Version     string
		Environment oneOrMany
		Provides    []string
		Depends     map[string]oneOrMany
		Breaks      map[string]oneOrMany
		Jars        []struct{ File string }
	}
	if err := decode(text, &read); err != nil {
		return description{}, err
	}
	var found description
	for _, jar := range read.Jars {
		found.carried = append(found.carried, jar.File)
	}
	// Elo cares for the client, where the loader ignores a mod for servers.
	if len(read.Environment) == 1 && read.Environment[0] == "server" {
		return found, nil
	}
	mod := Mod{ID: read.ID, Name: read.Name, Version: read.Version, Aliases: read.Provides}
	for id, versions := range read.Depends {
		mod.Relations = append(mod.Relations, Relation{ID: id, Kind: Required, Accepts: semanticRange(versions, exactly)})
	}
	for id, versions := range read.Breaks {
		mod.Relations = append(mod.Relations, Relation{ID: id, Kind: Incompatible, Accepts: semanticRange(versions, exactly)})
	}
	found.mods = []Mod{mod}
	return found, nil
}

func parseCarriedByForge(text []byte, _ entries) (description, error) {
	var read struct{ Jars []struct{ Path string } }
	err := decode(text, &read)
	var found description
	for _, jar := range read.Jars {
		found.carried = append(found.carried, jar.Path)
	}
	return found, err
}

// withoutGroup drops the optional group of an identifier, as in "org.example:mod".
func withoutGroup(id string) string {
	return id[strings.LastIndex(id, ":")+1:]
}

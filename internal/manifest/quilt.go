package manifest

import "encoding/json"

// https://github.com/QuiltMC/rfcs/blob/main/specification/0002-quilt.mod.json.md
type quiltDescription struct {
	Loader struct {
		ID       string
		Version  string
		Metadata struct{ Name string }
		Provides []quiltAlias
		Depends  []quiltRelation
		Breaks   []quiltRelation
		Jars     []string
	} `json:"quilt_loader"`
	Minecraft struct{ Environment string }
}

// quiltAlias is an identifier, or an object with one.
type quiltAlias struct{ ID string }

func (a *quiltAlias) UnmarshalJSON(text []byte) error {
	if err := json.Unmarshal(text, &a.ID); err == nil {
		return nil
	}
	type object quiltAlias
	return json.Unmarshal(text, (*object)(a))
}

// quiltRelation is an identifier, an object, or a list of alternatives.
type quiltRelation struct {
	ID       string
	Versions quiltVersions
	Optional bool
	// Unless names a mod that makes the relation unnecessary.
	Unless json.RawMessage
	// isConditional means that the relation alone does not tell whether something is wrong.
	isConditional bool
}

func (r *quiltRelation) UnmarshalJSON(text []byte) error {
	if err := json.Unmarshal(text, &r.ID); err == nil {
		return nil
	}
	var alternatives []json.RawMessage
	if err := json.Unmarshal(text, &alternatives); err == nil {
		r.isConditional = true
		return nil
	}
	type object quiltRelation
	err := json.Unmarshal(text, (*object)(r))
	r.isConditional = len(r.Unless) > 0
	return err
}

func (r quiltRelation) kind() Kind {
	if r.Optional {
		return Optional
	}
	return Required
}

// quiltVersions is a text, a list where any is enough, or an object with "any" or "all".
type quiltVersions struct{ accepts Range }

func (v *quiltVersions) UnmarshalJSON(text []byte) error {
	// Each level is read again by the one outside, which takes too long in a huge text.
	const largestVersions = 16 << 10
	if len(text) > largestVersions {
		v.accepts = Range{isUnclear: true}
		return nil
	}
	var texts oneOrMany
	if err := json.Unmarshal(text, &texts); err == nil {
		v.accepts = semanticRange(texts, upToNextMajor)
		return nil
	}
	var object struct {
		Any []quiltVersions
		All []quiltVersions
	}
	if err := json.Unmarshal(text, &object); err != nil {
		return err
	}
	if len(object.All) > 0 {
		v.accepts = combine(object.All, Range.and)
		return nil
	}
	v.accepts = combine(object.Any, Range.or)
	return nil
}

func combine(parts []quiltVersions, join func(Range, Range) Range) Range {
	if len(parts) == 0 {
		return Range{}
	}
	whole := parts[0].accepts
	for _, part := range parts[1:] {
		whole = join(whole, part.accepts)
	}
	return whole
}

func parseQuilt(text []byte, _ entries) (description, error) {
	var read quiltDescription
	if err := decode(text, &read); err != nil {
		return description{}, err
	}
	loader := read.Loader
	if read.Minecraft.Environment == "dedicated_server" {
		return description{carried: loader.Jars}, nil
	}
	mod := Mod{ID: loader.ID, Name: loader.Metadata.Name, Version: loader.Version}
	for _, alias := range loader.Provides {
		mod.Aliases = append(mod.Aliases, withoutGroup(alias.ID))
	}
	for _, needed := range loader.Depends {
		mod.relate(needed, needed.kind())
	}
	for _, broken := range loader.Breaks {
		mod.relate(broken, Incompatible)
	}
	return description{mods: []Mod{mod}, carried: loader.Jars}, nil
}

func (m *Mod) relate(other quiltRelation, kind Kind) {
	if other.isConditional {
		return
	}
	m.Relations = append(m.Relations, Relation{ID: withoutGroup(other.ID), Kind: kind, Accepts: other.Versions.accepts})
}

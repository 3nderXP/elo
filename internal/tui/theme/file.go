package theme

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"slices"
	"strconv"
	"strings"

	"github.com/BurntSushi/toml"
)

// Nothing in a file may make the landscape slow, or bigger than any screen.
const (
	mostArt     = 64 // rows and columns
	mostThings  = 40
	mostHills   = 6
	mostSpacing = 1000
	mostStems   = 20
	mostLetters = 32 // of a name
	fastest     = 10 // pixels in a breeze
)

// written is a theme as its file has it. docs/specs/gifts.md explains each part.
type written struct {
	Format  int
	Kind    string
	Name    string
	Palette map[string]ink
	Sky     writtenSky
	Hills   []writtenLand
	Things  []writtenThing
	Ground  writtenLand
	Ceiling *writtenLand
}

type writtenSky struct {
	Top, Bottom ink
	Things      []writtenThing
	Motes       struct {
		Color ink
		Drift [2]int
	}
}

type writtenThing struct {
	Art      string
	Finer    string
	At       float64
	Colors   map[string]ink
	Position string
	Spacing  int
	Room     int
	Distance int
	Stem     Stem
	Smaller  []string
}

type writtenLand struct {
	Shape   []writtenShape
	Surface ink
	Soil    ink
	Cover   float64
	Glow    ink
	Liquid  struct {
		Color ink
		Level float64
	}
}

// ink is a color such as "#E8702A". Without one, its color is nil.
type ink struct{ color.Color }

func (i *ink) UnmarshalText(text []byte) error {
	digits, hasMark := strings.CutPrefix(string(text), "#")
	value, err := strconv.ParseUint(digits, 16, 24)
	if !hasMark || len(digits) != 6 || err != nil {
		return fmt.Errorf("%q is not a color", text)
	}
	i.Color = color.RGBA{R: uint8(value >> 16), G: uint8(value >> 8), B: uint8(value), A: 0xff}
	return nil
}

var positions = map[string]Position{
	"standing": Standing, "hanging": Hanging, "floating": Floating, "afloat": Afloat, "distant": Distant,
}

// faults gathers everything that is wrong, so the author corrects it at once.
type faults []error

func (f *faults) add(format string, values ...any) { *f = append(*f, fmt.Errorf(format, values...)) }

// requireBetween also refuses what is not a number, because no comparison accepts it.
func (f *faults) requireBetween(what string, value, least, most float64) {
	if value >= least && value <= most {
		return
	}
	f.add("%s is %v, and goes from %v to %v", what, value, least, most)
}

func (f *faults) requireInk(what string, chosen ink) color.Color {
	if chosen.Color == nil {
		f.add("%s has no color", what)
	}
	return chosen.Color
}

// Read returns the theme of a file, which is only data. It refuses what cannot be drawn.
func Read(content []byte) (Theme, error) {
	var file written
	// An editor on Windows ends the rows of the art in another way.
	details, err := toml.Decode(strings.ReplaceAll(string(content), "\r\n", "\n"), &file)
	if err != nil {
		return Theme{}, err
	}
	var found faults
	for _, unknown := range details.Undecoded() {
		found.add("%s is unknown", unknown)
	}
	found.requireName(file.Name)
	read := Theme{Name: file.Name, Palette: found.palette(file.Palette), Scene: found.scene(file)}
	return read, errors.Join(found...)
}

func (f *faults) requireName(name string) {
	f.requireBetween("the length of the name", float64(len(name)), 1, mostLetters)
	isInvisible := func(letter rune) bool { return !strconv.IsPrint(letter) }
	if strings.TrimSpace(name) != name || strings.ContainsFunc(name, isInvisible) {
		f.add("the name %q has something that nobody sees", name)
	}
}

func (f *faults) palette(inks map[string]ink) Palette {
	chosen := Palette{Controls: trafficLights}
	purposes := map[string]*color.Color{
		"text": &chosen.Text, "muted": &chosen.Muted, "accent": &chosen.Accent, "structure": &chosen.Structure,
		"selection": &chosen.Selection, "alert": &chosen.Alert, "ink": &chosen.Ink, "panel": &chosen.Panel,
		"stone": &chosen.Stone, "stone-lit": &chosen.StoneLit, "stone-dark": &chosen.StoneDark,
		"wood": &chosen.Wood, "wood-lit": &chosen.WoodLit, "wood-dark": &chosen.WoodDark,
	}
	for purpose, place := range purposes {
		*place = f.requireInk("palette."+purpose, inks[purpose])
	}
	for purpose := range inks {
		if purposes[purpose] == nil {
			f.add("palette.%s is unknown", purpose)
		}
	}
	return chosen
}

func (f *faults) scene(file written) Scene {
	f.requireBetween("the number of hills", float64(len(file.Hills)), 0, mostHills)
	scene := Scene{
		SkyTop:    f.requireInk("sky.top", file.Sky.Top),
		SkyBottom: f.requireInk("sky.bottom", file.Sky.Bottom),
		Motes:     Motes{Color: f.requireInk("sky.motes", file.Sky.Motes.Color)},
		Sky:       f.things("sky.things", file.Sky.Things),
		Things:    f.things("things", file.Things),
		Ground:    f.land("ground", file.Ground),
	}
	drift := file.Sky.Motes.Drift
	for _, pixels := range drift {
		f.requireBetween("the drift of the motes", float64(pixels), -fastest, fastest)
	}
	scene.Motes.Drift = image.Pt(drift[0], drift[1])
	for i, hills := range file.Hills {
		scene.Hills = append(scene.Hills, f.land(fmt.Sprintf("hills %d", i+1), hills))
	}
	if file.Ceiling != nil {
		scene.Ceiling = f.land("ceiling", *file.Ceiling)
	}
	return scene
}

func (f *faults) land(name string, file writtenLand) Land {
	f.requireBetween(name+".cover", file.Cover, 0, mostBlocks)
	f.requireBetween(name+".liquid.level", file.Liquid.Level, -mostBlocks, mostBlocks)
	top, below := f.shape(name+".shape", file.Shape)
	return Land{
		Shape: top, Below: below,
		Surface: f.requireInk(name+".surface", file.Surface),
		Soil:    f.requireInk(name+".soil", file.Soil),
		Cover:   file.Cover,
		Glow:    file.Glow.Color,
		Liquid:  Liquid{Color: file.Liquid.Color.Color, Level: file.Liquid.Level},
	}
}

func (f *faults) things(name string, files []writtenThing) []Thing {
	f.requireBetween("the number of "+name, float64(len(files)), 0, mostThings)
	things := make([]Thing, len(files))
	for i, file := range files {
		things[i] = f.thing(fmt.Sprintf("%s %d", name, i+1), file)
	}
	return things
}

func (f *faults) thing(name string, file writtenThing) Thing {
	position, isKnown := positions[file.Position]
	if !isKnown {
		f.add("%s: %q is not a position", name, file.Position)
	}
	colors := f.colors(name, file.Colors)
	width, height := f.art(name, file.Art, colors)
	if file.Finer != "" {
		finer, _ := f.art(name+".finer", file.Finer, colors)
		width = max(width, (finer+1)/2)
	}
	f.requirePlace(name, file, width)
	f.requireBetween(name+".room", float64(file.Room), 0, mostSpacing)
	f.requireBetween(name+".distance", float64(file.Distance), 0, mostBlocks)
	f.requireStem(name, file, height)
	for _, art := range file.Smaller {
		f.requireCells(name+".smaller", art, colors)
	}
	return Thing{
		Art: file.Art, Finer: file.Finer, Colors: colors, Position: position, Spacing: file.Spacing, At: file.At,
		Room: file.Room, Stem: file.Stem, Distance: file.Distance, Smaller: file.Smaller,
	}
}

func (f *faults) colors(name string, inks map[string]ink) map[rune]color.Color {
	colors := make(map[rune]color.Color, len(inks))
	for letter, chosen := range inks {
		if len(letter) != 1 || letter == "." {
			f.add("%s: %q is not a letter of the art", name, letter)
			continue
		}
		colors[rune(letter[0])] = chosen.Color
	}
	return colors
}

// requirePlace accepts either a place or a distance between copies.
func (f *faults) requirePlace(name string, file writtenThing, width int) {
	if file.At == 0 {
		f.requireBetween(name+".spacing", float64(file.Spacing), float64(max(1, width)), mostSpacing)
		return
	}
	f.requireBetween(name+".at", file.At, 0, 1)
	if file.Spacing != 0 {
		f.add("%s has a place, so it appears once and has no spacing", name)
	}
}

func (f *faults) requireStem(name string, file writtenThing, height int) {
	stem := file.Stem
	if stem.Most > 0 && file.Finer != "" {
		f.add("%s: finer art cannot have a stem", name)
	}
	f.requireBetween(name+".stem.most", float64(stem.Most), 0, mostStems)
	isPart := stem.Rows >= 0 && stem.Above >= 0 && stem.Rows+stem.Above <= height
	if !isPart || (stem.Most > 0) != (stem.Rows > 0) {
		f.add("%s: the stem %+v is not a part of the %d rows", name, stem, height)
	}
}

// requireCells is for the finer art: a cell of the terminal has two rows and two halves of a
// column.
func (f *faults) requireCells(name, art string, colors map[rune]color.Color) {
	width, height := f.art(name, art, colors)
	if width%2 != 0 || height%2 != 0 {
		f.add("%s: %d rows of %d letters do not fill cells", name, height, width)
	}
}

// art returns the size of a picture, whose rows have the same width and only known letters.
func (f *faults) art(name, art string, colors map[rune]color.Color) (width, height int) {
	rows := strings.Split(strings.TrimSpace(art), "\n")
	width, height = len(rows[0]), len(rows)
	f.requireBetween(name+": the width of the art", float64(width), 1, mostArt)
	f.requireBetween(name+": the height of the art", float64(height), 1, mostArt)
	if uneven := slices.IndexFunc(rows, func(row string) bool { return len(row) != width }); uneven >= 0 {
		f.add("%s: the row %q is not as wide as the first", name, rows[uneven])
	}
	for _, letter := range strings.Join(rows, "") {
		if letter != '.' && colors[letter] == nil {
			f.add("%s: %q has no color", name, letter)
		}
	}
	return width, height
}

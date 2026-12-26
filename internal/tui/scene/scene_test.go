package scene

import (
	"fmt"
	"image"
	"image/color"
	"slices"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/tui/theme"
)

func TestDrawFillsTheSize(t *testing.T) {
	for _, size := range []image.Point{{X: 80, Y: 24}, {X: 7, Y: 3}, {X: 1, Y: 1}} {
		for line := range strings.SplitSeq(Draw(theme.Overworld.Scene, size, 0).Render(), "\n") {
			if got := lipgloss.Width(line); got != size.X {
				t.Fatalf("%v: a line is %d wide", size, got)
			}
		}
	}
	if got := Draw(theme.Overworld.Scene, image.Point{}, 0).Render(); got != "" {
		t.Errorf("an empty size drew %q", got)
	}
}

func TestDrawNeverFlickers(t *testing.T) {
	size := image.Pt(40, 12)
	if Draw(theme.End.Scene, size, 0).Render() != Draw(theme.End.Scene, size, 0).Render() {
		t.Error("the same landscape was drawn in two ways")
	}
}

func TestEveryThingIsSeen(t *testing.T) {
	size := image.Pt(300, 40)
	for _, chosen := range theme.All() {
		complete := Draw(chosen.Scene, size, 0).Render()
		for position, thing := range chosen.Scene.Things {
			without := chosen.Scene
			without.Things = slices.Clone(without.Things)
			// The place of a thing depends on its order, so the others keep theirs.
			without.Things[position].Colors = nil
			if Draw(without, size, 0).Render() == complete {
				t.Errorf("%s: thing %d, %d wide, is not in the landscape", chosen.Name, position, thing.Spacing)
			}
		}
	}
}

func TestDrawFitsThingsInAnySize(t *testing.T) {
	for _, chosen := range theme.All() {
		for _, size := range []image.Point{{X: 3, Y: 2}, {X: 48, Y: 16}, {X: 300, Y: 90}} {
			for _, wind := range []int{0, 7, 5000} {
				Draw(chosen.Scene, size, wind)
			}
		}
	}
}

func TestThingsHaveTheSameProportionsInEveryTerminal(t *testing.T) {
	const units = 50
	for _, size := range []image.Point{{X: 80, Y: 24}, {X: 120, Y: 32}, {X: 190, Y: 50}, {X: 240, Y: 65}, {X: 320, Y: 90}} {
		p := newPainting(theme.Overworld.Scene, image.Pt(size.X, 2*size.Y), 0)
		if got := p.size.Y / p.unit; got < units*4/5 || got > units*7/5 {
			t.Errorf("%v: %d pixels of the art fit in the height, want about %d", size, got, units)
		}
	}
}

func TestEveryThemeHasItsOwnGround(t *testing.T) {
	shapes := map[string]string{}
	for _, chosen := range theme.All() {
		p := newPainting(chosen.Scene, image.Pt(160, 90), 0)
		var shape strings.Builder
		for x := range p.size.X {
			fmt.Fprint(&shape, p.surfaceOf(chosen.Scene.Ground, x), " ")
		}
		if other, isTaken := shapes[shape.String()]; isTaken {
			t.Errorf("%s has the ground of %s", chosen.Name, other)
		}
		shapes[shape.String()] = chosen.Name
	}
}

func TestThingsStandOnTheGround(t *testing.T) {
	for _, chosen := range theme.All() {
		p := newPainting(chosen.Scene, image.Pt(320, 90), 0)
		for _, thing := range chosen.Scene.Things {
			if thing.Position != theme.Standing {
				continue
			}
			drawn := p.spriteOf(thing)
			start, width := drawn.feet()
			for left := range p.size.X {
				corner, hasPlace := p.placeFor(drawn, thing, left, 0)
				if !hasPlace {
					continue
				}
				first, bottom := corner.X+start, corner.Y+drawn.size().Y
				if chosen.Scene.Ground.Below != nil && !p.isLevel(first, width) {
					t.Fatalf("%s: something from %d on is partly out of an island", chosen.Name, first)
				}
				if middle := first + width/2; !p.isDry(middle) || p.surfaceOf(chosen.Scene.Ground, middle) > bottom {
					t.Fatalf("%s: something from %d on is in the air", chosen.Name, first)
				}
			}
		}
	}
}

func TestThingWithAPlaceAppearsOnce(t *testing.T) {
	const share = 0.25
	guest := theme.Thing{Art: "gg\ngg", Finer: "ggg\nggg\nggg\nggg", Colors: map[rune]color.Color{'g': color.White}, At: share}
	for size, pixel := range map[image.Point]int{
		{X: 80, Y: 24}: 1, {X: 160, Y: 45}: 1, {X: 240, Y: 65}: 1, {X: 320, Y: 90}: 2,
	} {
		p := newPainting(theme.Overworld.Scene, image.Pt(size.X, 2*size.Y), 0)
		placed := p.place(guest, 0)
		if len(placed) != 1 {
			t.Fatalf("%v: appears %d times", size, len(placed))
		}
		only := placed[0]
		if isFine := len(only.rows) == 4; only.pixel != pixel || isFine != (p.unit > 1) {
			t.Errorf("%v: has %d rows with pixels of %d", size, len(only.rows), only.pixel)
		}
		middle, want := only.area().Min.X+only.size().X/2, int(share*float64(p.size.X))
		if away := max(middle-want, want-middle); away > farthest*p.block()+1 {
			t.Errorf("%v: is %d pixels away from its place", size, away)
		}
	}
}

func TestFarThingsLeaveTheGroundToNearOnes(t *testing.T) {
	tower := theme.Thing{
		Art: strings.Repeat("t\n", 12), Colors: map[rune]color.Color{'t': color.White}, Position: theme.Standing, At: 0.5, Room: 4,
	}
	alone := theme.Overworld.Scene
	alone.Sky, alone.Things = nil, []theme.Thing{tower}
	behind := alone
	behind.Sky = []theme.Thing{tower}
	size := image.Pt(160, 90)
	_, want := newPainting(alone, size, 0).placeThings()
	_, got := newPainting(behind, size, 0).placeThings()
	if len(want.pictures) != 1 || len(got.pictures) != 1 {
		t.Fatalf("appears %d times alone and %d times with a far tower", len(want.pictures), len(got.pictures))
	}
	if got.pictures[0].area() != want.pictures[0].area() {
		t.Errorf("the far tower moved the near one from %v to %v", want.pictures[0].area(), got.pictures[0].area())
	}
}

func TestWindMovesOnlyTheSky(t *testing.T) {
	size := image.Pt(80, 24)
	before := strings.Split(Draw(theme.Overworld.Scene, size, 0).Render(), "\n")
	after := strings.Split(Draw(theme.Overworld.Scene, size, 6).Render(), "\n")
	if strings.Join(before, "") == strings.Join(after, "") {
		t.Error("the clouds did not move")
	}
	const soil = 3 // rows that no hill leaves open
	for y := size.Y - soil; y < size.Y; y++ {
		if before[y] != after[y] {
			t.Errorf("row %d of the ground moved", y)
		}
	}
}

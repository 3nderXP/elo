package widget

import (
	"image"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/3nderXP/elo/internal/tui/theme"
)

// Branch is an item of a tree. A heading has only a title, and cannot be chosen.
type Branch struct {
	Depth     int
	Title     string
	Detail    string
	Picture   func() string // called only for what is visible
	IsHeading bool
}

// Tree connects each branch to the one that it belongs to, like the folders of a disk. The
// cursor counts branches, and the view moves by lines.
type Tree struct {
	ID       string
	Branches []Branch
	// Picture is the size of the pictures, or zero for a tree of names.
	Picture image.Point
	Cursor  *Cursor
}

func (t Tree) heightOf(branch Branch) int {
	if branch.IsHeading {
		return 1
	}
	return max(1, t.Picture.Y)
}

// Height is what the whole tree takes.
func (t Tree) Height() int {
	total := 0
	for _, branch := range t.Branches {
		total += t.heightOf(branch)
	}
	return total
}

func (t Tree) Draw(palette theme.Palette, size image.Point, focused bool) Block {
	tops := make([]int, len(t.Branches)+1)
	for i, branch := range t.Branches {
		tops[i+1] = tops[i] + t.heightOf(branch)
	}
	t.follow(tops, size.Y)
	width := size.X
	if t.Cursor.overflows() {
		width--
	}
	visible := image.Rect(0, t.Cursor.first, width, t.Cursor.End())
	var block Block
	var lines []string
	for i, branch := range t.Branches {
		area := image.Rect(0, tops[i], width, tops[i+1]).Intersect(visible)
		if area.Empty() {
			continue
		}
		drawn := t.drawBranch(palette, i, width, focused && i == t.Cursor.position)
		lines = append(lines, drawn[area.Min.Y-tops[i]:area.Max.Y-tops[i]]...)
		if !branch.IsHeading {
			block.Targets = append(block.Targets, Target{ID: t.ID, Index: i, Area: area.Sub(visible.Min)})
		}
	}
	block.Text = strings.Join(lines, "\n")
	return t.Cursor.drawBar(palette, block, size)
}

// follow brings the chosen branch into view, with the heading that explains it.
func (t Tree) follow(tops []int, height int) {
	t.Cursor.Scroll.fit(tops[len(t.Branches)], height)
	if !t.Cursor.isFollowed {
		return
	}
	t.Cursor.isFollowed = false
	at := t.Cursor.position
	top := tops[at]
	if at > 0 && t.Branches[at-1].IsHeading {
		top = tops[at-1]
	}
	t.Cursor.to(max(t.Cursor.first, tops[at+1]-height))
	t.Cursor.to(min(t.Cursor.first, top))
}

func (t Tree) drawBranch(palette theme.Palette, i, width int, chosen bool) []string {
	branch, height := t.Branches[i], t.heightOf(t.Branches[i])
	trunk := lipgloss.NewStyle().Foreground(palette.Structure)
	title, detail := lipgloss.NewStyle().Bold(true), lipgloss.NewStyle().Foreground(palette.Muted)
	name := branch.Title
	if branch.IsHeading {
		title = trunk
	}
	if chosen {
		title = title.Foreground(palette.Ink).Background(palette.Selection)
		name = "▸ " + name
	}
	var picture []string
	if t.Picture.Y > 0 && branch.Picture != nil {
		picture = strings.Split(branch.Picture(), "\n")
	}
	middle := height / 2
	texts := map[int]string{middle: title.Render(name), middle + 1: detail.Render(branch.Detail)}
	lines := make([]string, height)
	for row := range lines {
		line := trunk.Render(t.connect(i, row-middle))
		if picture != nil {
			line += lineAt(picture, row) + " "
		}
		lines[row] = fit(line+texts[row], width)
	}
	return lines
}

// connect draws the lines that come from the branches above. The offset is the distance to
// the line of the title.
func (t Tree) connect(i, offset int) string {
	const passes, ends = "│  ", "   "
	depth := t.Branches[i].Depth
	var drawn strings.Builder
	for level := range depth {
		drawn.WriteString(map[bool]string{true: passes, false: ends}[t.continues(i, level)])
	}
	isLast := !t.continues(i, depth)
	switch {
	case offset == 0 && isLast:
		drawn.WriteString("└─ ")
	case offset == 0:
		drawn.WriteString("├─ ")
	case offset > 0 && isLast:
		drawn.WriteString(ends)
	default:
		drawn.WriteString(passes)
	}
	return drawn.String()
}

// continues tells whether another branch comes from the same place below this one.
func (t Tree) continues(i, level int) bool {
	for _, below := range t.Branches[i+1:] {
		if below.Depth <= level {
			return below.Depth == level
		}
	}
	return false
}

// Step moves the cursor over the headings, and stays where there is nothing else.
func (t Tree) Step(rows int) {
	direction := 1
	if rows < 0 {
		direction = -1
	}
	at := t.Cursor.position
	for next := at + direction; rows != 0 && next >= 0 && next < len(t.Branches); next += direction {
		if !t.Branches[next].IsHeading {
			at = next
			rows -= direction
		}
	}
	t.Cursor.MoveTo(at, len(t.Branches))
}

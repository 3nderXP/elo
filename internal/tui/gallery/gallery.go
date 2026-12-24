// Package gallery shows every widget and theme with sample content. Developers use
// it to review the interface; it is not part of the installed program.
package gallery

import (
	"fmt"
	"image"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"

	"github.com/3nderXP/elo/assets/branding"
	"github.com/3nderXP/elo/internal/tui/desktop"
	"github.com/3nderXP/elo/internal/tui/motion"
	"github.com/3nderXP/elo/internal/tui/picture"
	"github.com/3nderXP/elo/internal/tui/scene"
	"github.com/3nderXP/elo/internal/tui/theme"
	"github.com/3nderXP/elo/internal/tui/widget"
)

const (
	menuWindow     = "menu"
	tableWindow    = "table"
	controlsWindow = "controls"
	optionsWindow  = "options"

	menuList      = "menu-list"
	instanceTable = "instance-table"
	confirmButton = "confirm"
	cancelButton  = "cancel"

	hints = " tab window · ↑↓ row · ←→ button · t theme · d dialog · f form · n toast · - min · + max · x close · r restore · q quit"

	progressTotal = 20
)

type Gallery struct {
	themes  []theme.Theme
	theme   int
	size    image.Point
	profile colorprofile.Profile
	desktop *desktop.Desktop

	landscape *lipgloss.Canvas

	menu     widget.List
	table    widget.Table
	tiles    widget.Cursor
	options  widget.Cursor
	button   int
	progress int

	formOpen     bool
	dialogOpen   bool
	dialogButton int
	toastOpen    bool
}

func New() *Gallery {
	g := &Gallery{
		themes:    theme.All(),
		profile:   colorprofile.TrueColor,
		menu:      sampleMenu(),
		table:     sampleTable(),
		progress:  13,
		toastOpen: true,
	}
	g.desktop = desktop.New(true,
		&desktop.Window{ID: tableWindow, Title: "instances", Content: g.drawTable},
		&desktop.Window{ID: controlsWindow, Title: "controls", Content: g.drawControls},
		&desktop.Window{ID: optionsWindow, Title: "tabs, options, and tiles", Content: g.drawOptions},
		&desktop.Window{ID: menuWindow, Title: "elo", Content: g.drawMenu},
	)
	return g
}

func (g *Gallery) openWindows() {
	for _, window := range []string{optionsWindow, tableWindow, controlsWindow, menuWindow} {
		g.desktop.Open(window, image.Rectangle{})
	}
}

func (g *Gallery) Init() tea.Cmd { return nextFrame() }

type frame struct{}

func nextFrame() tea.Cmd {
	return tea.Tick(motion.Frame, func(time.Time) tea.Msg { return frame{} })
}

func (g *Gallery) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	switch message := message.(type) {
	case tea.WindowSizeMsg:
		g.resize(image.Pt(message.Width, message.Height))
	case tea.ColorProfileMsg:
		g.profile = message.Profile
		g.drawLandscape()
	case tea.KeyPressMsg:
		return g, g.press(message.String())
	case frame:
		g.desktop.Step()
		return g, nextFrame()
	case tea.MouseMotionMsg:
		g.desktop.Drag(image.Pt(message.X, message.Y))
	case tea.MouseReleaseMsg:
		g.desktop.Drop()
	case tea.MouseClickMsg:
		g.click(image.Pt(message.X, message.Y))
	case tea.MouseWheelMsg:
		g.scroll(message.Button)
	}
	return g, nil
}

func (g *Gallery) palette() theme.Palette { return g.themes[g.theme].PaletteFor(g.profile) }

func (g *Gallery) resize(size image.Point) {
	g.size = size
	g.desktop.Resize(size.Sub(image.Pt(0, 1)))
	g.desktop.Place(menuWindow, image.Rect(2, 1, 44, 20))
	g.desktop.Place(tableWindow, image.Rect(size.X-62, 2, size.X-2, 13))
	g.desktop.Place(controlsWindow, image.Rect(size.X-62, 14, size.X-14, 24))
	g.desktop.Place(optionsWindow, image.Rect(2, 21, 60, 46))
	g.openWindows()
	g.drawLandscape()
}

func (g *Gallery) drawLandscape() {
	g.landscape = nil
	if g.profile >= colorprofile.ANSI256 {
		g.landscape = lipgloss.NewCanvas(g.size.X, g.size.Y)
		g.landscape.Compose(lipgloss.NewLayer(scene.Draw(g.themes[g.theme].Scene, g.size)))
	}
}

func (g *Gallery) press(key string) tea.Cmd {
	if key == "q" || key == "ctrl+c" {
		return tea.Quit
	}
	if g.dialogOpen {
		g.pressInDialog(key)
		return nil
	}
	actions := map[string]func(){
		"tab":   g.desktop.FocusNext,
		"-":     g.desktop.Minimize,
		"+":     g.desktop.Maximize,
		"x":     g.desktop.Close,
		"r":     g.openWindows,
		"t":     g.nextTheme,
		"d":     func() { g.dialogOpen = true },
		"f":     func() { g.formOpen = !g.formOpen },
		"n":     func() { g.toastOpen = !g.toastOpen },
		"up":    func() { g.move(-1) },
		"down":  func() { g.move(1) },
		"left":  func() { g.button = max(0, g.button-1) },
		"right": func() { g.button = min(len(sampleButtons)-1, g.button+1) },
		"enter": g.advance,
	}
	if action, found := actions[key]; found {
		action()
	}
	return nil
}

func (g *Gallery) pressInDialog(key string) {
	switch key {
	case "left", "right", "tab":
		g.dialogButton = 1 - g.dialogButton
	case "enter", "esc":
		g.dialogOpen = false
	}
}

func (g *Gallery) nextTheme() {
	g.theme = (g.theme + 1) % len(g.themes)
	g.drawLandscape()
}

func (g *Gallery) advance() {
	g.progress = (g.progress + 1) % (progressTotal + 1)
}

func (g *Gallery) move(delta int) {
	switch g.desktop.Focused() {
	case menuWindow:
		g.menu.Cursor.MoveBy(delta, len(g.menu.Items))
	case tableWindow:
		g.table.Cursor.MoveBy(delta, len(g.table.Rows))
	case optionsWindow:
		g.options.MoveBy(delta, len(sampleOptions))
		g.tiles.MoveBy(delta, sampleTiles)
	}
}

func (g *Gallery) scroll(button tea.MouseButton) {
	switch button {
	case tea.MouseWheelUp:
		g.move(-1)
	case tea.MouseWheelDown:
		g.move(1)
	}
}

func (g *Gallery) click(point image.Point) {
	if g.dialogOpen {
		g.clickInDialog(point)
		return
	}
	if toast, area := g.drawToast(); g.toastOpen && point.In(area) {
		target, _ := toast.TargetAt(point.Sub(area.Min))
		g.toastOpen = target.ID != widget.CloseButton
		return
	}
	target, hit := g.desktop.Click(g.palette(), point, false)
	if !hit {
		return
	}
	switch target.ID {
	case menuList:
		g.menu.Cursor.MoveTo(target.Index, len(g.menu.Items))
	case instanceTable:
		g.table.Cursor.MoveTo(target.Index, len(g.table.Rows))
	default:
		g.clickButton(target.ID)
	}
}

func (g *Gallery) clickButton(id string) {
	for i, button := range sampleButtons {
		if button.ID == id {
			g.button = i
			g.advance()
		}
	}
}

func (g *Gallery) clickInDialog(point image.Point) {
	dialog, area := g.drawDialog()
	target, _ := dialog.TargetAt(point.Sub(area.Min))
	switch target.ID {
	case confirmButton, cancelButton, widget.CloseButton:
		g.dialogOpen = false
	}
}

func (g *Gallery) View() tea.View {
	view := tea.NewView(g.draw())
	view.AltScreen = true
	view.MouseMode = tea.MouseModeCellMotion
	view.WindowTitle = "Elo gallery"
	return view
}

func (g *Gallery) draw() string {
	if g.size.X == 0 || g.size.Y == 0 {
		return ""
	}
	screen := g.desktop.Draw(g.palette(), !g.dialogOpen && !g.formOpen)
	if g.toastOpen {
		screen = append(screen, placed(g.drawToast()))
	}
	if g.formOpen {
		screen = append(screen, placed(g.drawForm()))
	}
	if g.dialogOpen {
		screen = append(screen, placed(g.drawDialog()))
	}
	hints := widget.Text(g.drawHints())
	screen = append(screen, placed(hints, areaOf(hints, image.Pt(0, g.size.Y-1))))
	return widget.Compose(g.size, g.landscape, image.Rectangle{}, screen...)
}

func placed(block widget.Block, area image.Rectangle) widget.Placed {
	return widget.Placed{Block: block, Area: area}
}

func (g *Gallery) drawHints() string {
	palette := g.palette()
	return lipgloss.NewStyle().Foreground(palette.Muted).Background(palette.Panel).
		Inline(true).Width(g.size.X).MaxWidth(g.size.X).Render(hints + strings.Repeat(" ", g.size.X))
}

func (g *Gallery) drawToast() (widget.Block, image.Rectangle) {
	toast := widget.Toast{Title: "elo", Heading: "Instance activated!", Message: "cool-mine is ready to play."}.Draw(g.palette(), 34)
	return toast, areaOf(toast, g.size.Sub(image.Pt(35, lipgloss.Height(toast.Text)+2)))
}

func (g *Gallery) drawDialog() (widget.Block, image.Rectangle) {
	dialog := widget.Dialog{
		Title:   "remove instance",
		Message: "Permanently remove instance 'cool-mine'?\nIts mods, settings, and worlds are deleted.",
		Buttons: []widget.Button{{ID: cancelButton, Label: "Cancel"}, {ID: confirmButton, Label: "Remove"}},
		Focused: g.dialogButton,
	}.Draw(g.palette(), image.Pt(min(54, g.size.X), g.size.Y))
	size := image.Pt(lipgloss.Width(dialog.Text), lipgloss.Height(dialog.Text))
	return dialog, areaOf(dialog, g.size.Sub(size).Div(2))
}

func (g *Gallery) drawForm() (widget.Block, image.Rectangle) {
	form := sampleForm.Draw(g.palette(), image.Pt(min(54, g.size.X), g.size.Y))
	size := image.Pt(lipgloss.Width(form.Text), lipgloss.Height(form.Text))
	return form, areaOf(form, g.size.Sub(size).Div(2))
}

func areaOf(block widget.Block, corner image.Point) image.Rectangle {
	size := image.Pt(lipgloss.Width(block.Text), lipgloss.Height(block.Text))
	return image.Rectangle{Min: corner, Max: corner.Add(size)}
}

func (g *Gallery) drawMenu(palette theme.Palette, size image.Point, focused bool) widget.Block {
	logo := lipgloss.NewStyle().Foreground(palette.Selection).Bold(true).Render(strings.TrimRight(branding.Wordmark, "\n"))
	subtitle := lipgloss.NewStyle().Foreground(palette.Structure).Render("Minecraft instance manager")
	return widget.Stack(
		widget.Centered(size.X, widget.Text(logo)),
		widget.Centered(size.X, widget.Text(subtitle)),
		widget.Text(""),
		g.menu.Draw(palette, image.Pt(size.X, g.menuHeight()), focused),
	)
}

func (g *Gallery) menuHeight() int { return len(g.menu.Items) }

func (g *Gallery) drawTable(palette theme.Palette, size image.Point, focused bool) widget.Block {
	area := widget.Area{Title: "Instances", Size: size, Focused: focused}
	return area.Draw(palette, g.table.Draw(palette, area.ContentSize(), focused))
}

func (g *Gallery) tableHeight() int { return 6 }

func (g *Gallery) drawControls(palette theme.Palette, size image.Point, _ bool) widget.Block {
	progress := widget.Progress{Label: "Downloading mods", Done: g.progress, Total: progressTotal}
	return widget.Stack(
		widget.Text(""),
		widget.Buttons(palette, widget.Tall, g.button, sampleButtons...),
		widget.Text(""),
		progress.Draw(palette, size.X),
	)
}

func (g *Gallery) drawOptions(palette theme.Palette, size image.Point, focused bool) widget.Block {
	const optionsHeight = 6
	options := widget.Options{Items: sampleOptions, Cursor: &g.options}
	grid := widget.Grid{Picture: image.Pt(12, 6), Cursor: &g.tiles}
	for i := range sampleTiles {
		grid.Items = append(grid.Items, widget.Tile{
			Title: fmt.Sprintf("Instance %d", i+1), Detail: "1.21.1 · fabric",
			Picture: func() string {
				return picture.Draw(picture.ForInstance(strconv.Itoa(i)), grid.Picture, palette.Panel)
			},
		})
	}
	return widget.Stack(
		sampleTabs.Draw(palette, size.X, focused),
		widget.Text(""),
		options.Draw(palette, image.Pt(size.X, optionsHeight), focused),
		grid.Draw(palette, image.Pt(size.X, max(0, size.Y-widget.TabsHeight-optionsHeight-1)), focused),
	)
}

package gallery

import "github.com/3nderXP/elo/internal/tui/widget"

var sampleButtons = []widget.Button{
	{ID: "play", Label: "Activate"},
	{ID: "edit", Label: "Change version"},
	{ID: "remove", Label: "Remove"},
}

func sampleValue(text string) func(int) string { return func(int) string { return text } }

var sampleForm = widget.Form{
	Title:   "new instance",
	Fields:  []widget.Field{{Label: "Name", Value: sampleValue("cool-mine")}, {Label: "Mod loader", Value: sampleValue("◂ fabric ▸")}},
	Problem: "Instance 'cool-mine' already exists.",
	Buttons: []widget.Button{{ID: confirmButton, Label: "Save"}, {ID: cancelButton, Label: "Cancel"}},
}

func sampleMenu() widget.List {
	return widget.List{ID: menuList, Cursor: &widget.Cursor{}, Items: []widget.Item{
		{Title: "Instances", Detail: "3"},
		{Title: "Addons", Detail: "24"},
		{Title: "System"},
		{Title: "Quit"},
	}}
}

func sampleTable() widget.Table {
	return widget.Table{
		ID:      instanceTable,
		Cursor:  &widget.Cursor{},
		Columns: []string{"NAME", "VERSION", "LOADER", "STATUS"},
		Rows: [][]string{
			{"cool-mine", "1.21.1", "fabric", "active"},
			{"create-world", "1.20.1", "forge", "-"},
			{"vanilla-plus", "1.21.4", "fabric", "-"},
			{"skyblock", "1.19.2", "forge", "-"},
			{"tech-modded", "1.20.1", "neoforge", "-"},
			{"old-times", "1.7.10", "forge", "-"},
			{"snapshots", "unknown", "vanilla", "-"},
			{"server-friends", "1.21.1", "quilt", "-"},
			{"hardcore", "1.21.4", "vanilla", "-"},
		},
	}
}

const sampleTiles = 5

var sampleTabs = widget.Tabs{Items: []widget.TabItem{{Symbol: "◐", Label: "Appearance"}, {Symbol: "▤", Label: "Minecraft"}, {Symbol: "?", Label: "About"}}}

var sampleOptions = []widget.Option{
	{Label: "Theme", Purpose: "Colors and landscape", Value: "Overworld"},
	{Label: "Animations", Purpose: "Windows and clouds that move", Value: "On"},
}

package tui

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/launcher"
	"github.com/3nderXP/elo/internal/tui/widget"
)

func (o operations) changeFolder() tea.Msg {
	return offered{window: o.askFolder(launcher.Launcher{}, func(changed string) tea.Msg {
		return finished{notice: o.text.Settings.DirectoryChanged(shortPath(changed))}
	})}
}

// askFolder makes the window that asks where the game is. A launcher that cannot start the
// game from the folder in use explains why it asks.
func (o operations) askFolder(chosen launcher.Launcher, after func(changed string) tea.Msg) overlay {
	text, folders := o.text.Folders, launcher.FoldersFor(chosen, o.core.Launchers.Folders())
	another := newFolderForm(o.text, o, after)
	if len(folders) == 0 {
		another.introduction = text.NoneFound + "\n\n" + another.introduction
		return another
	}
	status, _ := o.core.Links.Status()
	current := slices.IndexFunc(folders, func(folder launcher.Folder) bool { return folder.Path == status.Minecraft })
	if chosen.Product != "" {
		current = 0
	}
	options := append(folderItems(folders, text), widget.Item{Title: text.Another})
	asked := newDetailedPicker(text.Which, options, max(0, current), func(position int) response {
		if position == len(folders) {
			return response{overlay: another}
		}
		return response{operation: o.changeMinecraft(folders[position].Path, after)}
	})
	if chosen.Product != "" {
		asked.introduction = text.OfLauncher(chosen.Product)
	}
	return asked
}

func folderItems(folders []launcher.Folder, text i18n.FolderMessages) []widget.Item {
	items := make([]widget.Item, len(folders))
	for i, folder := range folders {
		items[i] = widget.Item{Title: text.Usual, Detail: shortPath(folder.Path)}
		if folder.Product != "" {
			items[i].Title = text.Of(folder.Product, folder.Profile)
		}
	}
	return items
}

func (o operations) changeMinecraft(path string, after func(changed string) tea.Msg) tea.Cmd {
	return func() tea.Msg {
		changed, err := o.core.Links.ChangeMinecraft(path)
		if err != nil {
			return failed{problem: err}
		}
		return after(changed)
	}
}

// shortPath uses "~", as people write the paths of their own folder.
func shortPath(path string) string {
	home, err := os.UserHomeDir()
	inside, isInside := strings.CutPrefix(path, home+string(filepath.Separator))
	if err != nil || !isInside {
		return path
	}
	return filepath.Join("~", inside)
}

package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/tui/widget"
)

func newInstanceForm(text i18n.InterfaceMessages, run operations) *form {
	var loaders []string
	for _, loader := range instance.CommonLoaders() {
		loaders = append(loaders, string(loader))
	}
	created := &form{
		title: text.NewInstance,
		fields: []field{
			newTextField(text.NameField, ""),
			newTextField(text.VersionField, ""),
			&choiceField{name: text.LoaderField, options: loaders},
		},
		buttons: []widget.Button{{ID: acceptButton, Label: text.Save}, {ID: cancelButton, Label: text.Cancel}},
		submit: func(values []string) tea.Cmd {
			name, version, loader := strings.TrimSpace(values[0]), strings.TrimSpace(values[1]), values[2]
			return run.create(name, instance.MinecraftVersion(version), instance.Loader(loader))
		},
	}
	created.focus(0)
	return created
}

func newSetupForm(text i18n.InterfaceMessages, suggestedPath string, run operations) *form {
	created := &form{
		title:        text.SetupTitle,
		introduction: text.SetupText,
		fields:       []field{newTextField(text.MinecraftPath, suggestedPath)},
		buttons:      []widget.Button{{ID: acceptButton, Label: text.Save}, {ID: cancelButton, Label: text.Quit}},
		submit:       func(values []string) tea.Cmd { return run.initialize(strings.TrimSpace(values[0])) },
		leave:        tea.Quit,
	}
	created.focus(0)
	return created
}

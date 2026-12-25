package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/tui/widget"
)

func newInstanceForm(messages i18n.Messages, run operations) *form {
	text, tips := messages.Interface, messages.Tips
	var loaders []string
	for _, loader := range instance.CommonLoaders() {
		loaders = append(loaders, string(loader))
	}
	settings := &choiceField{
		description: description{text.GameSettingsField, tips.GameSettings},
		options:     []string{text.CurrentSettings, text.DefaultSettings},
	}
	created := &form{
		title: text.NewInstance,
		fields: []field{
			newTextField(description{text.NameField, tips.Name}, ""),
			newTextField(description{text.VersionField, tips.Version}, ""),
			&choiceField{description: description{text.LoaderField, tips.Loader}, options: loaders},
			settings,
		},
		buttons: []widget.Button{{ID: acceptButton, Symbol: acceptSymbol, Label: text.Save}, {ID: cancelButton, Label: text.Cancel}},
		submit: func(values []string) tea.Cmd {
			name, version, loader := strings.TrimSpace(values[0]), strings.TrimSpace(values[1]), values[2]
			return run.create(name, instance.MinecraftVersion(version), instance.Loader(loader), settings.chosen == 1)
		},
	}
	created.focus(0)
	return created
}

func newFolderForm(text i18n.Messages, run operations, current string) *form {
	folder := newTextField(description{text.Settings.DirectoryField, text.Tips.MinecraftPath}, current)
	return newForm(text.Settings.ChangeDirectory, text.Interface.Save, text.Interface.Cancel, func(values []string) tea.Cmd {
		return run.changeMinecraft(run.typedPath(values[0]))
	}, folder).searchable(run.searchFolder(folder, text.Settings.DirectoryField))
}

func newForm(title string, accept, cancel string, submit func(values []string) tea.Cmd, fields ...field) *form {
	created := &form{
		title:   title,
		fields:  fields,
		buttons: []widget.Button{{ID: acceptButton, Symbol: acceptSymbol, Label: accept}, {ID: cancelButton, Label: cancel}},
		submit:  submit,
	}
	created.focus(0)
	return created
}

// newPackFileForm asks for a modpack on the disk. Without a target, it also asks for
// the name of a new instance.
func newPackFileForm(text i18n.Messages, run operations, target instance.Name) *form {
	path := newTextField(description{text.Workshop.PathField, text.Tips.PackFile}, "")
	search := run.searchFile(path, text.Workshop.PathField, "mrpack")
	if target != "" {
		return newForm(text.Workshop.AddModpackFile, text.Workshop.Continue, text.Interface.Cancel, func(values []string) tea.Cmd {
			return run.addPack(target, packSource{file: run.typedPath(values[0])})
		}, path).searchable(search)
	}
	return newForm(text.Interface.Import, text.Workshop.Continue, text.Interface.Cancel, func(values []string) tea.Cmd {
		return run.importPack(strings.TrimSpace(values[0]), packSource{file: run.typedPath(values[1])})
	}, newTextField(description{text.Interface.NameField, text.Tips.Name}, ""), path).searchable(search)
}

func newIconForm(text i18n.Messages, run operations, name instance.Name) *form {
	image := newTextField(description{text.Workshop.ImageField, text.Tips.ImageFile}, "")
	return newForm(text.Workshop.ChangeIcon, text.Interface.Save, text.Interface.Cancel, func(values []string) tea.Cmd {
		return run.chooseIcon(name, run.typedPath(values[0]))
	}, image).searchable(run.searchFile(image, text.Workshop.ChangeIcon, "png", "jpg", "jpeg", "webp"))
}

func newImportForm(text i18n.Messages, run operations, chosen addon.Result) *form {
	return newForm(chosen.Name, text.Workshop.Continue, text.Interface.Cancel, func(values []string) tea.Cmd {
		return run.importPack(strings.TrimSpace(values[0]), packSource{project: chosen.ID, name: chosen.Name})
	}, newTextField(description{text.Interface.NameField, text.Tips.Name}, chosen.Slug))
}

func newShaderForm(text i18n.Messages, run operations, order addon.Order) *form {
	platforms := []addon.Platform{addon.Iris, addon.Optifine}
	choice := &choiceField{description: description{text.Browser.PlatformField, text.Tips.Platform}, options: []string{"Iris", "OptiFine"}}
	return newForm(text.Browser.Install, text.Workshop.Continue, text.Interface.Cancel, func([]string) tea.Cmd {
		order.Platform = platforms[choice.chosen]
		return run.install(order)
	}, choice)
}

func newVersionForm(text i18n.Messages, run operations, current instance.Instance) *form {
	policy := &choiceField{description: description{text.Workshop.PolicyField, text.Tips.Policy}, options: []string{
		text.Workshop.MigrateAddons, text.Workshop.MigrateAndRemove, text.Workshop.KeepAddons,
	}}
	return newForm(text.Workshop.ChangeVersion, text.Workshop.Continue, text.Interface.Cancel, func(values []string) tea.Cmd {
		version := instance.MinecraftVersion(strings.TrimSpace(values[0]))
		return run.changeVersion(current.Name, version, addonPolicy(policy.chosen))
	}, newTextField(description{text.Workshop.NewVersionField, text.Tips.Version}, string(current.MinecraftVersion)), policy)
}

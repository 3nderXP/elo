package tui

import (
	"runtime"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/launcher"
	"github.com/3nderXP/elo/internal/modpack"
	"github.com/3nderXP/elo/internal/parcel"
	"github.com/3nderXP/elo/internal/replica"
	"github.com/3nderXP/elo/internal/tui/widget"
)

// newLoaderField suggests the usual loaders, starting with the one that is known.
func newLoaderField(messages i18n.Messages, known instance.Loader) *choiceField {
	loaders := &choiceField{description: description{messages.Interface.LoaderField, messages.Tips.Loader}}
	for position, loader := range instance.CommonLoaders() {
		loaders.options = append(loaders.options, string(loader))
		if loader == known {
			loaders.chosen = position
		}
	}
	return loaders
}

func newInstanceForm(messages i18n.Messages, run operations) *form {
	text, tips := messages.Interface, messages.Tips
	settings := &choiceField{
		description: description{text.GameSettingsField, tips.GameSettings},
		options:     []string{text.CurrentSettings, text.DefaultSettings},
	}
	created := &form{
		title: text.NewInstance,
		fields: []field{
			newTextField(description{text.NameField, tips.Name}, ""),
			newTextField(description{text.VersionField, tips.Version}, ""),
			newLoaderField(messages, instance.Vanilla),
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

// newCaptureForm starts with what Elo discovered about the game of the user.
func newCaptureForm(text i18n.Messages, run operations, found replica.Found) *form {
	fields := []field{
		newTextField(description{text.Interface.NameField, text.Tips.Name}, ""),
		newTextField(description{text.Interface.VersionField, text.Tips.Version}, string(found.Target.Version)),
		newLoaderField(text, found.Target.Loader),
	}
	unknown := &choiceField{
		description: description{text.Replicas.UnknownField, text.Tips.Unknown},
		options:     []string{text.Replicas.LeaveUnknown, text.Replicas.CopyUnknown},
	}
	if len(found.Unknown) > 0 {
		fields = append(fields, unknown)
	}
	return newForm(text.Replicas.FromMinecraft, text.Workshop.Continue, text.Interface.Cancel, func(values []string) tea.Cmd {
		target := instance.Target{Version: instance.MinecraftVersion(strings.TrimSpace(values[1])), Loader: instance.Loader(values[2])}
		return run.capture(strings.TrimSpace(values[0]), replica.Choice{Target: target, IncludesUnknown: unknown.chosen == 1}, found)
	}, fields...)
}

func newDuplicateForm(text i18n.Messages, run operations, original instance.Name) *form {
	return newForm(text.Replicas.Duplicate, text.Workshop.Continue, text.Interface.Cancel, func(values []string) tea.Cmd {
		return run.duplicate(original, strings.TrimSpace(values[0]))
	}, newTextField(description{text.Interface.NameField, text.Tips.Name}, string(original)+"-2"))
}

// newExportPicker asks who the file is for, because that decides what goes in it.
func newExportPicker(text i18n.Messages, run operations, exported instance.Instance) *picker {
	labels := text.Exports
	forms := []func() *form{
		func() *form { return newCompleteExportForm(text, run, exported.Name) },
		func() *form { return newFriendsExportForm(text, run, exported.Name) },
		func() *form { return newModpackExportForm(text, run, exported) },
	}
	return newPicker(labels.Export, []string{labels.Complete, labels.Friends, labels.Modpack}, 0, func(position int) response {
		return response{overlay: forms[position]()}
	})
}

func newExportPathField(text i18n.Messages, name instance.Name, extension string) *textField {
	return newTextField(description{text.Exports.PathField, text.Tips.ExportPath}, "~/"+string(name)+extension)
}

func newCompleteExportForm(text i18n.Messages, run operations, name instance.Name) *form {
	path := newExportPathField(text, name, parcel.Extension)
	return newForm(text.Exports.Export, text.Workshop.Continue, text.Interface.Cancel, func(values []string) tea.Cmd {
		return run.exportParcel(parcel.Order{Instance: name, Path: values[0], Audience: instance.Everything})
	}, path).searchable(run.searchFolder(path, text.Exports.PathField))
}

func newFriendsExportForm(text i18n.Messages, run operations, name instance.Name) *form {
	path := newExportPathField(text, name, parcel.Extension)
	audience := newAudienceFields(text)
	return newForm(text.Exports.Export, text.Workshop.Continue, text.Interface.Cancel, func([]string) tea.Cmd {
		return run.exportParcel(parcel.Order{Instance: name, Path: path.value(), Audience: audience.chosen()})
	}, append([]field{path}, audience.all()...)...).searchable(run.searchFolder(path, text.Exports.PathField))
}

// audienceFields leave out what is private until the user includes it. The settings go
// along, because without them the instance is not ready to play.
type audienceFields struct{ settings, personal, worlds *choiceField }

func newAudienceFields(text i18n.Messages) audienceFields {
	labels, options := text.Exports, []string{text.Exports.LeaveOut, text.Exports.Include}
	return audienceFields{
		settings: &choiceField{description: description{labels.SettingsField, text.Tips.SharedSettings}, options: options, chosen: includes},
		personal: &choiceField{description: description{labels.PersonalField, text.Tips.Personal}, options: options},
		worlds:   &choiceField{description: description{labels.WorldsField, text.Tips.Worlds}, options: options},
	}
}

// includes is the position of the option in the fields of an audience.
const includes = 1

func (f audienceFields) all() []field { return []field{f.settings, f.personal, f.worlds} }

func (f audienceFields) chosen() instance.Audience {
	return instance.Audience{
		LeavesOutSettings: f.settings.chosen != includes,
		IncludesPersonal:  f.personal.chosen == includes,
		IncludesWorlds:    f.worlds.chosen == includes,
	}
}

func newModpackExportForm(text i18n.Messages, run operations, exported instance.Instance) *form {
	labels := text.Exports
	path := newExportPathField(text, exported.Name, modpack.Extension)
	version := newTextField(description{labels.PackVersionField, ""}, modpack.FirstVersion)
	loader := newTextField(description{labels.LoaderVersionField, text.Tips.LoaderVersion}, run.loaderVersion(exported.Name))
	audience := newAudienceFields(text)
	fields := append([]field{path, version}, audience.all()...)
	if exported.Loader != instance.Vanilla {
		fields = append(fields, loader)
	}
	return newForm(labels.Export, text.Workshop.Continue, text.Interface.Cancel, func([]string) tea.Cmd {
		return run.exportModpack(modpack.Sharing{
			Instance: exported.Name, Path: path.value(),
			Version: strings.TrimSpace(version.value()), LoaderVersion: strings.TrimSpace(loader.value()),
			Audience: audience.chosen(),
		})
	}, fields...).searchable(run.searchFolder(path, labels.PathField))
}

func newFolderForm(text i18n.Messages, run operations, after func(changed string) tea.Msg) *form {
	folder := newTextField(description{text.Settings.DirectoryField, text.Tips.MinecraftPath}, "")
	created := newForm(text.Folders.Which, text.Interface.Save, text.Interface.Cancel, func(values []string) tea.Cmd {
		return run.changeMinecraft(run.typedPath(values[0]), after)
	}, folder).searchable(run.searchFolder(folder, text.Settings.DirectoryField))
	created.introduction = text.Folders.WhatToLookFor.In(runtime.GOOS)
	return created
}

// newLauncherForm accepts any file, because launchers come in many forms.
func newLauncherForm(text i18n.Messages, run operations, after func(launcher.Launcher) tea.Msg) *form {
	labels := text.Launchers
	program := newTextField(description{labels.Field, labels.FieldTip}, "")
	created := newForm(labels.Which, text.Workshop.Continue, text.Interface.Cancel, func(values []string) tea.Cmd {
		return run.chooseLauncher(run.typedPath(values[0]), after)
	}, program).searchable(run.searchFile(program, labels.Field))
	created.introduction = labels.WhatToLookFor.In(runtime.GOOS)
	return created
}

func newTerminalForm(text i18n.Messages, run operations) *form {
	labels := text.Shortcut
	created := newForm(text.Guide.OtherTerminal, text.Workshop.Continue, text.Interface.Cancel, func(values []string) tea.Cmd {
		return run.useOtherTerminal(values[0])
	}, newTextField(description{labels.Field, ""}, ""))
	created.introduction = labels.HowToWrite
	return created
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
	if target != "" {
		path := newTextField(description{text.Workshop.PathField, text.Tips.PackFile}, "")
		return newForm(text.Workshop.AddModpackFile, text.Workshop.Continue, text.Interface.Cancel, func(values []string) tea.Cmd {
			return run.addPack(target, packSource{file: run.typedPath(values[0])})
		}, path).searchable(run.searchFile(path, text.Workshop.PathField, "mrpack"))
	}
	path := newTextField(description{text.Workshop.ImportField, text.Tips.PackFile}, "")
	return newForm(text.Interface.Import, text.Workshop.Continue, text.Interface.Cancel, func(values []string) tea.Cmd {
		return run.importFile(strings.TrimSpace(values[0]), run.typedPath(values[1]))
	}, newTextField(description{text.Interface.NameField, text.Tips.Name}, ""), path).searchable(run.searchFile(path, text.Workshop.ImportField, "mrpack", "elo"))
}

// newPackUpdateForm asks for a newer file of a modpack that Elo cannot look for.
func newPackUpdateForm(text i18n.Messages, run operations, name instance.Name) *form {
	path := newTextField(description{text.Workshop.PathField, text.Tips.PackFile}, "")
	return newForm(text.Workshop.UpdateModpack, text.Workshop.Continue, text.Interface.Cancel, func(values []string) tea.Cmd {
		return run.updatePack(modpack.UpdateOrder{Instance: name, Path: run.typedPath(values[0])})
	}, path).searchable(run.searchFile(path, text.Workshop.PathField, "mrpack"))
}

func newIconForm(text i18n.Messages, run operations, name instance.Name) *form {
	image := newTextField(description{text.Workshop.ImageField, text.Tips.ImageFile}, "")
	return newForm(text.Workshop.ChangeIcon, text.Interface.Save, text.Interface.Cancel, func(values []string) tea.Cmd {
		return run.chooseIcon(name, run.typedPath(values[0]))
	}, image).searchable(run.searchFile(image, text.Workshop.ChangeIcon, "png", "jpg", "jpeg", "webp"))
}

func newImportForm(text i18n.Messages, run operations, chosen addon.Result) *form {
	return newForm(chosen.Name, text.Workshop.Continue, text.Interface.Cancel, func(values []string) tea.Cmd {
		return run.importPack(strings.TrimSpace(values[0]), sourceOf(chosen))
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

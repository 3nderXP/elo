package tui

import (
	"context"
	"os"
	"path/filepath"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/modpack"
	"github.com/3nderXP/elo/internal/parcel"
)

func (o operations) loaderVersion(name instance.Name) string {
	return o.core.Replicas.LoaderVersion(name)
}

// exportPath accepts only a folder too, which is what the window of the system returns.
func (o operations) exportPath(text string, name instance.Name, extension string) string {
	path := o.typedPath(text)
	if info, err := os.Stat(path); err == nil && info.IsDir() {
		return filepath.Join(path, string(name)+extension)
	}
	if filepath.Ext(path) != extension {
		return path + extension
	}
	return path
}

func (o operations) exportComplete(name instance.Name, pathText string) tea.Cmd {
	return func() tea.Msg {
		path := o.exportPath(pathText, name, parcel.Extension)
		planned, err := o.core.Parcels.PlanExport(name, path)
		if err != nil {
			return failed{problem: err}
		}
		return o.askToExport(path, planned.Size(), explain.CompleteExport(planned, o.text), planned.Apply)
	}
}

// exportModpack asks Modrinth about the addons before it asks the user.
func (o operations) exportModpack(sharing modpack.Sharing) tea.Cmd {
	return func() tea.Msg {
		sharing.Path = o.exportPath(sharing.Path, sharing.Instance, modpack.Extension)
		planned, err := o.core.Exporter.PlanExport(o.work.context, sharing)
		if err != nil {
			return failed{problem: err}
		}
		return o.askToExport(sharing.Path, planned.Size(), explain.ModpackExport(planned, o.text), planned.Apply)
	}
}

func (o operations) askToExport(path string, size int64, contents string, apply func(context.Context, func(addon.Progress)) error) tea.Msg {
	text := o.text.Exports
	return asked{
		title:    text.Export,
		question: text.Confirm(path, o.text.Replicas.Size(size)) + "\n\n" + contents,
		accept:   text.Export,
		apply: o.work.watchAs(text.Exporting, func(ctx context.Context, report func(addon.Progress)) tea.Msg {
			if err := apply(ctx, report); err != nil {
				return failed{problem: err}
			}
			return finished{notice: text.Done(path)}
		}),
	}
}

// importFile creates an instance from a modpack or from an instance that Elo exported.
func (o operations) importFile(nameText, path string) tea.Cmd {
	if filepath.Ext(path) == parcel.Extension {
		return o.importParcel(nameText, path)
	}
	return o.importPack(nameText, packSource{file: path})
}

func (o operations) importParcel(nameText, path string) tea.Cmd {
	return func() tea.Msg {
		name, err := instance.ParseName(nameText)
		if err != nil {
			return failed{problem: err}
		}
		opened, err := parcel.Open(path)
		if err != nil {
			return failed{problem: err}
		}
		planned, err := o.core.Parcels.PlanImport(name, opened)
		if err != nil {
			return failed{problem: err}
		}
		text := o.text.Exports
		return asked{
			title:    nameText,
			question: text.ConfirmImport(nameText, o.text.Replicas.Size(opened.Size())) + "\n\n" + explain.Parcel(opened, o.text),
			accept:   o.text.Interface.Create,
			apply: o.work.watchAs(text.Extracting, func(ctx context.Context, report func(addon.Progress)) tea.Msg {
				if err := planned.Apply(ctx, report); err != nil {
					return failed{problem: err}
				}
				return finished{notice: o.text.Instances.Created(nameText), created: name}
			}),
		}
	}
}

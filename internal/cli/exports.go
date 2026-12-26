package cli

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/modpack"
	"github.com/3nderXP/elo/internal/parcel"
)

const exportExamples = `  elo instances export fabric-1_21 ~/fabric-1_21.elo
  elo instances export fabric-1_21 ~/for-friends.elo --share
  elo instances export fabric-1_21 ~/fabric-1_21.mrpack --loader-version 0.16.5`

type exportOptions struct {
	sharing           modpack.Sharing
	forFriends        bool
	dryRun, assumeYes bool
}

// writer is an export of any format, after its plan.
type writer interface {
	Size() int64
	Apply(ctx context.Context, report func(addon.Progress)) error
}

func (a App) parcels() parcel.Manager {
	return parcel.NewManager(a.Home, a.library(), a.replicas(), a.Files)
}

func (a App) exporter() modpack.Exporter {
	return modpack.NewExporter(a.Home, a.library(), a.replicas(), a.Publisher, a.Files)
}

func (a App) newExportInstanceCommand() *cobra.Command {
	var options exportOptions
	command := &cobra.Command{
		Use:     "export <name> <file.elo|file.mrpack>",
		Short:   a.Messages.Commands.ExportInstance.Summary,
		Long:    a.Messages.Commands.ExportInstance.Details,
		Example: exportExamples,
		Args:    requireAll("<name>", "<file.elo|file.mrpack>"),
		RunE: func(cmd *cobra.Command, args []string) error {
			return a.exportInstance(cmd.Context(), args[0], args[1], options)
		},
	}
	flags, text := command.Flags(), a.Messages.Flags
	flags.StringVar(&options.sharing.Version, "pack-version", "", text.PackVersion)
	flags.StringVar(&options.sharing.LoaderVersion, "loader-version", "", text.LoaderVersion)
	flags.BoolVar(&options.forFriends, "share", false, text.Share)
	flags.BoolVar(&options.sharing.IncludesWorlds, "include-worlds", false, text.IncludeWorlds)
	flags.BoolVar(&options.sharing.IncludesPersonal, "include-personal", false, text.IncludePersonal)
	flags.BoolVar(&options.sharing.LeavesOutSettings, "without-settings", false, text.WithoutSettings)
	flags.BoolVar(&options.dryRun, "dry-run", false, text.DryRun)
	flags.BoolVar(&options.assumeYes, "yes", false, text.Yes)
	return command
}

func (a App) exportInstance(ctx context.Context, nameText, file string, options exportOptions) error {
	ctx, stop := stopWhenAsked(ctx)
	defer stop()
	name, err := instance.ParseName(nameText)
	if err != nil {
		return err
	}
	path, err := filepath.Abs(file)
	if err != nil {
		return err
	}
	switch filepath.Ext(path) {
	case parcel.Extension:
		return a.exportParcel(ctx, name, path, options)
	case modpack.Extension:
		return a.exportModpack(ctx, name, path, options)
	}
	return unknownFormatError{path: file}
}

func (a App) exportParcel(ctx context.Context, name instance.Name, path string, options exportOptions) error {
	audience := options.sharing.Audience
	isForModpacks := options.sharing != modpack.Sharing{Audience: audience}
	if isForModpacks || !options.forFriends && audience != (instance.Audience{}) {
		return exportOptionError{}
	}
	if !options.forFriends {
		audience = instance.Everything
	}
	planned, err := a.parcels().PlanExport(parcel.Order{Instance: name, Path: path, Audience: audience})
	if err != nil {
		return err
	}
	fmt.Fprintln(a.Console.Stdout, explain.ParcelExport(planned, a.Messages))
	return a.write(ctx, planned, path, options)
}

func (a App) exportModpack(ctx context.Context, name instance.Name, path string, options exportOptions) error {
	options.sharing.Instance, options.sharing.Path = name, path
	planned, err := a.exporter().PlanExport(ctx, options.sharing)
	if err != nil {
		return err
	}
	fmt.Fprintln(a.Console.Stdout, explain.ModpackExport(planned, a.Messages))
	return a.write(ctx, planned, path, options)
}

func (a App) write(ctx context.Context, planned writer, path string, options exportOptions) error {
	if options.dryRun {
		return nil
	}
	text := a.Messages.Exports
	err := unlessStopped(ctx, func() error {
		return a.confirm(text.Confirm(path, a.Messages.Replicas.Size(planned.Size())), options.assumeYes, text.Cancelled)
	})
	if err != nil {
		return err
	}
	err = planned.Apply(ctx, a.progressReporter(text.Progress))
	a.endProgress()
	if err != nil {
		return err
	}
	a.inform(text.Done(path))
	return nil
}

// importParcel creates an instance from a file that Elo exported.
func (a App) importParcel(ctx context.Context, name instance.Name, path string, assumeYes bool) error {
	ctx, stop := stopWhenAsked(ctx)
	defer stop()
	opened, err := parcel.Open(path)
	if err != nil {
		return err
	}
	planned, err := a.parcels().PlanImport(name, opened)
	if err != nil {
		return err
	}
	fmt.Fprintln(a.Console.Stdout, explain.Parcel(opened, a.Messages))
	text := a.Messages.Exports
	err = unlessStopped(ctx, func() error {
		return a.confirm(text.ConfirmImport(string(name), a.Messages.Replicas.Size(opened.Size())), assumeYes, a.Messages.Addons.InstallCancelled)
	})
	if err != nil {
		return err
	}
	err = planned.Apply(ctx, a.progressReporter(text.ImportProgress))
	a.endProgress()
	if err != nil {
		return err
	}
	a.inform(a.Messages.Instances.Created(string(name)))
	return nil
}

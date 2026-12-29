package cli

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/modpack"
	"github.com/3nderXP/elo/internal/parcel"
)

const importExamples = `  elo instances import adventure ~/Downloads/adventure.mrpack
  elo instances import optimized fabulously-optimized`

func (a App) modpacks() modpack.Manager {
	return modpack.NewManager(a.Home, a.library(), a.addons(), a.ModpackHosts, a.Files)
}

func (a App) newImportInstanceCommand() *cobra.Command {
	var provider, version string
	var assumeYes bool
	command := &cobra.Command{
		Use:     "import <name> <file.mrpack|file.elo|id-or-slug>",
		Short:   a.Messages.Commands.ImportInstance.Summary,
		Long:    a.Messages.Commands.ImportInstance.Details,
		Example: importExamples,
		Args:    requireAll("<name>", "<file.mrpack|file.elo|id-or-slug>"),
		RunE: func(command *cobra.Command, args []string) error {
			order := modpack.Order{Modpack: args[1], Provider: provider, Release: version}
			return a.importInstance(command.Context(), args[0], order, assumeYes)
		},
	}
	command.Flags().StringVar(&provider, "provider", "", a.Messages.Flags.Provider)
	command.Flags().StringVar(&version, "pack-version", "", a.Messages.Flags.OtherPackVersion)
	command.Flags().BoolVar(&assumeYes, "yes", false, a.Messages.Flags.Yes)
	return command
}

func (a App) importInstance(ctx context.Context, nameText string, order modpack.Order, assumeYes bool) error {
	name, err := instance.ParseName(nameText)
	if err != nil {
		return err
	}
	// Checked before a download that may be long.
	if err := a.library().CheckAvailable(name); err != nil {
		return err
	}
	if filepath.Ext(order.Modpack) == parcel.Extension {
		if isForAProvider(order) {
			return providerNotAllowedError{}
		}
		return a.importParcel(ctx, name, order.Modpack, assumeYes)
	}
	return a.withPack(ctx, order, func(ctx context.Context, pack modpack.Pack) error {
		installation, err := a.modpacks().PlanImport(name, pack)
		if err != nil {
			return err
		}
		return a.installPack(ctx, installation, installOptions{assumeYes: assumeYes})
	})
}

// isModpackFile tells a path from the name of a project, which never has a separator.
func isModpackFile(text string) bool {
	return strings.HasSuffix(text, modpack.Extension) || strings.ContainsAny(text, "/"+string(filepath.Separator))
}

// isForAProvider finds options that a file does not have.
func isForAProvider(order modpack.Order) bool { return order.Provider != "" || order.Release != "" }

// withPack opens a file, or downloads the modpack and discards it at the end.
func (a App) withPack(ctx context.Context, order modpack.Order, use func(context.Context, modpack.Pack) error) error {
	ctx, stop := stopWhenAsked(ctx)
	defer stop()
	isFile := isModpackFile(order.Modpack)
	if isFile && isForAProvider(order) {
		return providerNotAllowedError{}
	}
	if isFile {
		pack, err := a.modpacks().Open(order.Modpack)
		if err != nil {
			return err
		}
		return use(ctx, pack)
	}
	a.inform(a.Messages.Modpacks.Fetching(order.Modpack))
	pack, discard, err := a.modpacks().Fetch(ctx, order)
	defer discard()
	if err != nil {
		return err
	}
	return use(ctx, pack)
}

// addModpack installs a modpack in an existing instance.
func (a App) addModpack(ctx context.Context, name instance.Name, requested string, options installOptions) error {
	if options.platform != "" {
		return addon.PlatformNotAllowedError{}
	}
	order := modpack.Order{Modpack: requested, Provider: options.provider, Instance: name}
	return a.withPack(ctx, order, func(ctx context.Context, pack modpack.Pack) error {
		installation, err := a.modpacks().PlanInstallation(name, pack)
		if !installation.IsEmpty {
			a.warnNotEmpty(name, err)
		}
		if err != nil {
			return err
		}
		return a.installPack(ctx, installation, options)
	})
}

// warnNotEmpty explains why a modpack may conflict with an instance.
func (a App) warnNotEmpty(name instance.Name, err error) {
	if _, missing := errors.AsType[instance.NotFoundError](err); !missing {
		a.warn(a.Messages.Modpacks.NotEmpty(string(name)))
	}
}

func (a App) installPack(ctx context.Context, installation modpack.Installation, options installOptions) error {
	a.showPack(installation)
	if options.dryRun {
		return nil
	}
	messages := a.Messages.Modpacks
	err := unlessStopped(ctx, func() error {
		return a.confirm(messages.Confirm(string(installation.Name)), options.assumeYes, a.Messages.Addons.InstallCancelled)
	})
	if err != nil {
		return err
	}
	err = installation.Apply(ctx, a.progressReporter(messages.Progress))
	a.endProgress()
	if err != nil {
		return err
	}
	a.explainPack(installation)
	return nil
}

func (a App) showPack(installation modpack.Installation) {
	text, pack := a.Messages.Modpacks, installation.Pack
	fmt.Fprintf(a.Console.Stdout, "%s\n", text.Plan)
	for _, line := range [][2]string{
		{text.PackLabel, fmt.Sprintf("%s (%s)", pack.Name, pack.Version)},
		{text.InstanceLabel, string(installation.Name)},
		{text.MinecraftLabel, string(pack.Target.Version)},
		{text.LoaderLabel, string(pack.Target.Loader)},
		{text.DownloadsLabel, fmt.Sprint(installation.Downloads())},
	} {
		fmt.Fprintf(a.Console.Stdout, "  %s: %s\n", line[0], line[1])
	}
	if count := pack.OptionalFiles(); count > 0 {
		fmt.Fprintf(a.Console.Stdout, "  %s: %d\n", text.OptionalLabel, count)
	}
	if kept := explain.KeptByPack(installation, text); kept != "" {
		a.inform(kept)
	}
	if extras := pack.Extras(); len(extras) > 0 {
		a.inform(text.Extras(extras))
	}
}

func (a App) explainPack(installation modpack.Installation) {
	text, pack := a.Messages.Modpacks, installation.Pack
	if len(pack.Ignored) > 0 {
		a.inform(text.Ignored(pack.Ignored))
	}
	if pack.HasServerFiles {
		a.inform(text.ServerFilesIgnored)
	}
	a.inform(text.Installed(string(installation.Name)))
	if found, err := a.library().Find(installation.Name); err == nil && found.Active && len(pack.Extras()) > 0 {
		a.warn(text.ActivateAgain(string(installation.Name)))
	}
	if pack.Target.Loader != instance.Vanilla {
		a.warn(explain.LoaderOfModpack(pack.Target, "", text))
	}
	if !installation.IsEmpty {
		a.warnProblems(installation.Name)
	}
}

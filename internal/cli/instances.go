package cli

import (
	"cmp"
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/3nderXP/elo/internal/instance"
)

const (
	createExamples = "  elo instances create fabric-1_21 --version 1.21 --loader fabric"
	removeExamples = `  elo instances remove fabric-1_21
  elo instances remove fabric-1_21 --reset`

	instanceRow = "%-24s %-12s %-12s %s\n"
)

func (a App) newInstancesCommand() *cobra.Command {
	command := &cobra.Command{
		Use:   "instances",
		Short: a.Messages.Commands.Instances.Summary,
		Long:  a.Messages.Commands.Instances.Details,
		Args:  rejectUnknownCommand,
		RunE:  showHelp,
	}
	command.AddCommand(
		a.newActivateInstanceCommand(),
		a.newPlayInstanceCommand(),
		a.newCaptureMinecraftCommand(),
		a.newDuplicateInstanceCommand(),
		a.newExportInstanceCommand(),
		a.newChangeVersionCommand(),
		a.newUpdateModpackCommand(),
		a.newCreateInstanceCommand(),
		a.newInstanceIconCommand(),
		a.newImportInstanceCommand(),
		a.newListInstancesCommand(),
		a.newRemoveInstanceCommand(),
		a.newResetInstancesCommand(),
	)
	return command
}

func (a App) newCreateInstanceCommand() *cobra.Command {
	var version, loader string
	var usesDefaults bool
	command := &cobra.Command{
		Use:     "create <name>",
		Short:   a.Messages.Commands.CreateInstance.Summary,
		Long:    a.Messages.Commands.CreateInstance.Details,
		Example: createExamples,
		Args:    requireAll("<name>"),
		RunE: func(_ *cobra.Command, args []string) error {
			return a.createInstance(args[0], instance.MinecraftVersion(version), instance.Loader(loader), usesDefaults)
		},
	}
	command.Flags().StringVar(&version, "version", "", a.Messages.Flags.MinecraftVersion)
	command.Flags().StringVar(&loader, "loader", "", a.Messages.Flags.Loader)
	command.Flags().BoolVar(&usesDefaults, "default-settings", false, a.Messages.Flags.DefaultSettings)
	return command
}

func (a App) createInstance(text string, version instance.MinecraftVersion, loader instance.Loader, usesDefaults bool) error {
	name, err := instance.ParseName(text)
	if err != nil {
		return err
	}
	if err := a.library().Create(name, version, loader); err != nil {
		return err
	}
	if usesDefaults {
		if err := a.library().UseDefaultSettings(name); err != nil {
			return err
		}
	}
	a.inform(a.Messages.Instances.Created(text))
	return nil
}

func (a App) newListInstancesCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: a.Messages.Commands.ListInstances.Summary,
		Long:  a.Messages.Commands.ListInstances.Details,
		Args:  rejectArguments,
		RunE: func(*cobra.Command, []string) error {
			return a.listInstances()
		},
	}
}

func (a App) listInstances() error {
	instances, err := a.library().List()
	if err != nil {
		return err
	}
	text := a.Messages.Instances
	fmt.Fprintf(a.Console.Stdout, instanceRow, text.NameColumn, text.VersionColumn, text.LoaderColumn, text.StatusColumn)
	for _, listed := range instances {
		status := "-"
		if listed.Active {
			status = text.Active
		}
		fmt.Fprintf(a.Console.Stdout, instanceRow,
			listed.Name, cmp.Or(listed.MinecraftVersion, "-"), cmp.Or(listed.Loader, "-"), status)
	}
	if len(instances) == 0 {
		a.inform(text.None)
	}
	return nil
}

func (a App) newRemoveInstanceCommand() *cobra.Command {
	var resetFirst, assumeYes bool
	command := &cobra.Command{
		Use:     "remove <name>",
		Short:   a.Messages.Commands.RemoveInstance.Summary,
		Long:    a.Messages.Commands.RemoveInstance.Details,
		Example: removeExamples,
		Args:    requireAll("<name>"),
		RunE: func(_ *cobra.Command, args []string) error {
			return a.removeInstance(args[0], resetFirst, assumeYes)
		},
	}
	command.Flags().BoolVar(&resetFirst, "reset", false, a.Messages.Flags.ResetFirst)
	command.Flags().BoolVar(&assumeYes, "yes", false, a.Messages.Flags.Yes)
	return command
}

func (a App) removeInstance(text string, resetFirst, assumeYes bool) error {
	name, err := instance.ParseName(text)
	if err != nil {
		return err
	}
	removal, err := a.links().PlanRemoval(name)
	if _, active := errors.AsType[instance.ActiveError](err); active && resetFirst {
		if err := a.resetInstances(assumeYes); err != nil {
			return err
		}
		removal, err = a.links().PlanRemoval(name)
	}
	if err != nil {
		return err
	}
	messages := a.Messages.Instances
	if err := a.confirm(messages.ConfirmRemoval(text), assumeYes, messages.RemovalCancelled); err != nil {
		return err
	}
	if err := removal.Apply(); err != nil {
		return err
	}
	a.inform(messages.Removed(text))
	return nil
}

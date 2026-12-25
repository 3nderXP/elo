package cli

import (
	"cmp"
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/replica"
)

const (
	captureExamples = `  elo instances capture my-minecraft
  elo instances capture my-minecraft --version 1.21.1 --loader fabric --dry-run`
	duplicateExamples = "  elo instances duplicate fabric-1_21 experiments"
)

type replicaOptions struct {
	target            instance.Target
	includesUnknown   bool
	dryRun, assumeYes bool
}

func (a App) replicas() replica.Manager {
	return replica.NewManager(a.Home, a.library(), a.links(), a.Files)
}

func (a App) newCaptureMinecraftCommand() *cobra.Command {
	var options replicaOptions
	command := &cobra.Command{
		Use:     "capture <name>",
		Short:   a.Messages.Commands.CaptureMinecraft.Summary,
		Long:    a.Messages.Commands.CaptureMinecraft.Details,
		Example: captureExamples,
		Args:    requireAll("<name>"),
		RunE: func(cmd *cobra.Command, args []string) error {
			return a.captureMinecraft(cmd.Context(), args[0], options)
		},
	}
	command.Flags().StringVar((*string)(&options.target.Version), "version", "", a.Messages.Flags.MinecraftVersion)
	command.Flags().StringVar((*string)(&options.target.Loader), "loader", "", a.Messages.Flags.Loader)
	command.Flags().BoolVar(&options.includesUnknown, "include-unknown", false, a.Messages.Flags.IncludeUnknown)
	a.addReplicaFlags(command, &options)
	return command
}

func (a App) addReplicaFlags(command *cobra.Command, options *replicaOptions) {
	command.Flags().BoolVar(&options.dryRun, "dry-run", false, a.Messages.Flags.DryRun)
	command.Flags().BoolVar(&options.assumeYes, "yes", false, a.Messages.Flags.Yes)
}

func (a App) captureMinecraft(ctx context.Context, text string, options replicaOptions) error {
	name, err := instance.ParseName(text)
	if err != nil {
		return err
	}
	found, err := a.replicas().FindInMinecraft()
	if err != nil {
		return err
	}
	target := instance.Target{
		Version: cmp.Or(options.target.Version, found.Target.Version),
		Loader:  cmp.Or(options.target.Loader, found.Target.Loader),
	}
	if target.Version == "" {
		return versionNeededError{}
	}
	planned, err := a.replicas().PlanFromMinecraft(replica.Choice{Name: name, Target: target, IncludesUnknown: options.includesUnknown})
	if err != nil {
		return err
	}
	fmt.Fprintln(a.Console.Stdout, target)
	return a.makeReplica(ctx, planned, explain.LeftBehind(found, options.includesUnknown, a.Messages.Replicas), options)
}

func (a App) newDuplicateInstanceCommand() *cobra.Command {
	var options replicaOptions
	command := &cobra.Command{
		Use:     "duplicate <instance> <name>",
		Short:   a.Messages.Commands.DuplicateInstance.Summary,
		Long:    a.Messages.Commands.DuplicateInstance.Details,
		Example: duplicateExamples,
		Args:    requireAll("<instance>", "<name>"),
		RunE: func(cmd *cobra.Command, args []string) error {
			return a.duplicateInstance(cmd.Context(), args[0], args[1], options)
		},
	}
	a.addReplicaFlags(command, &options)
	return command
}

func (a App) duplicateInstance(ctx context.Context, originalText, text string, options replicaOptions) error {
	original, err := instance.ParseName(originalText)
	if err != nil {
		return err
	}
	name, err := instance.ParseName(text)
	if err != nil {
		return err
	}
	planned, err := a.replicas().PlanDuplicate(original, name)
	if err != nil {
		return err
	}
	return a.makeReplica(ctx, planned, "", options)
}

func (a App) makeReplica(ctx context.Context, planned replica.Replica, notes string, options replicaOptions) error {
	ctx, stop := stopWhenAsked(ctx)
	defer stop()
	text := a.Messages.Replicas
	fmt.Fprintln(a.Console.Stdout, explain.Replica(planned, text))
	if notes != "" {
		fmt.Fprintln(a.Console.Stdout, notes)
	}
	if options.dryRun {
		return nil
	}
	err := unlessStopped(ctx, func() error {
		return a.confirm(text.Confirm(string(planned.Name), text.Size(planned.Size())), options.assumeYes, text.Cancelled)
	})
	if err != nil {
		return err
	}
	err = planned.Apply(ctx, a.progressReporter(text.Progress))
	a.endProgress()
	if err != nil {
		return err
	}
	a.inform(a.Messages.Instances.Created(string(planned.Name)))
	return nil
}

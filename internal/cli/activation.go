package cli

import (
	"github.com/spf13/cobra"

	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/link"
)

const activateExamples = `  elo instances activate fabric-1_21
  elo instances activate fabric-1_21 --mode replace`

func (a App) newActivateInstanceCommand() *cobra.Command {
	var mode string
	var assumeYes bool
	command := &cobra.Command{
		Use:     "activate <name>",
		Short:   a.Messages.Commands.ActivateInstance.Summary,
		Long:    a.Messages.Commands.ActivateInstance.Details,
		Example: activateExamples,
		Args:    requireAll("<name>"),
		RunE: func(_ *cobra.Command, args []string) error {
			return a.activateInstance(args[0], mode, assumeYes)
		},
	}
	command.Flags().StringVar(&mode, "mode", string(link.Backup), a.Messages.Flags.Mode)
	command.Flags().BoolVar(&assumeYes, "yes", false, a.Messages.Flags.Yes)
	return command
}

func (a App) activateInstance(nameText, modeText string, assumeYes bool) error {
	name, err := instance.ParseName(nameText)
	if err != nil {
		return err
	}
	mode, err := link.ParseMode(modeText)
	if err != nil {
		return err
	}
	activation, err := a.links().PlanActivation(name, mode)
	if err != nil {
		return err
	}
	a.warnProblems(name)
	if len(activation.Ignored) > 0 {
		a.warn(a.Messages.Instances.IgnoredPaths(activation.Ignored))
	}
	if err := a.confirmActivation(activation, assumeYes); err != nil {
		return err
	}
	if err := activation.Apply(); err != nil {
		return err
	}
	a.inform(a.Messages.Instances.Activated(nameText))
	return nil
}

func (a App) confirmActivation(activation link.Activation, assumeYes bool) error {
	question := explain.ActivationQuestion(activation, a.Messages.Instances)
	if question == "" {
		return nil
	}
	return a.confirm(question, assumeYes, a.Messages.Instances.ActivationCancelled)
}

func (a App) newResetInstancesCommand() *cobra.Command {
	var assumeYes bool
	command := &cobra.Command{
		Use:   "reset",
		Short: a.Messages.Commands.ResetInstances.Summary,
		Long:  a.Messages.Commands.ResetInstances.Details,
		Args:  rejectArguments,
		RunE: func(*cobra.Command, []string) error {
			return a.resetInstances(assumeYes)
		},
	}
	command.Flags().BoolVar(&assumeYes, "yes", false, a.Messages.Flags.Yes)
	return command
}

func (a App) resetInstances(assumeYes bool) error {
	reset, err := a.links().PlanReset()
	if err != nil {
		return err
	}
	messages := a.Messages.Instances
	if !reset.IsNeeded() {
		a.inform(messages.NothingToReset)
		return nil
	}
	if err := a.confirm(messages.ConfirmReset, assumeYes, messages.ResetCancelled); err != nil {
		return err
	}
	if err := reset.Apply(); err != nil {
		return err
	}
	a.inform(messages.Reset)
	return nil
}

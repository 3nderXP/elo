package cli

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/launcher"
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
	a.succeed(a.Messages.Instances.Activated(nameText))
	return nil
}

func (a App) confirmActivation(activation link.Activation, assumeYes bool) error {
	question := explain.ActivationQuestion(activation, a.Messages.Instances)
	if question == "" {
		return nil
	}
	return a.confirm(question, assumeYes, a.Messages.Instances.ActivationCancelled)
}

const playExamples = `  elo instances play fabric-1_21
  elo instances play fabric-1_21 --launcher minecraft-launcher`

func (a App) newPlayInstanceCommand() *cobra.Command {
	var mode, wanted string
	var assumeYes bool
	command := &cobra.Command{
		Use:     "play <name>",
		Short:   a.Messages.Commands.PlayInstance.Summary,
		Long:    a.Messages.Commands.PlayInstance.Details,
		Example: playExamples,
		Args:    requireAll("<name>"),
		RunE: func(command *cobra.Command, args []string) error {
			return a.playInstance(command.Context(), args[0], mode, wanted, assumeYes)
		},
	}
	command.Flags().StringVar(&wanted, "launcher", "", a.Messages.Flags.Launcher)
	command.Flags().StringVar(&mode, "mode", string(link.Backup), a.Messages.Flags.Mode)
	command.Flags().BoolVar(&assumeYes, "yes", false, a.Messages.Flags.Yes)
	return command
}

// playInstance finds the launcher first, so that a mistake about it changes nothing.
func (a App) playInstance(ctx context.Context, nameText, modeText, wanted string, assumeYes bool) error {
	played, err := a.library().Find(instance.Name(nameText))
	if err != nil {
		return err
	}
	chosen, err := a.findLauncher(wanted)
	if err != nil {
		return err
	}
	if err := a.letSeeInstances(chosen, assumeYes); err != nil {
		return err
	}
	release := a.library().LoaderVersion(played.Name)
	missing := a.Loaders.Plan(played.Target(), release, chosen)
	// Before the installation, because the launcher may still need the game that a new loader extends.
	game := a.Loaders.Game(played.Target(), release, chosen)
	isInstalled, err := a.installLoader(ctx, missing, assumeYes)
	if err != nil {
		return err
	}
	if err := a.activateInstance(nameText, modeText, assumeYes); err != nil {
		return err
	}
	text := a.Messages.Launchers
	whatToDo := explain.WhatToChoose(played.Target(), release, a.Launchers.ProfileOf(chosen), text)
	if isInstalled {
		whatToDo = explain.WhatToStart(missing, text)
	}
	explanation := explain.UserStarts(chosen, played.Target(), whatToDo, text)
	if a.Launchers.CanStart(chosen, game) {
		explanation = explain.GameStarts(chosen, played.Target(), text)
	}
	a.inform(explanation)
	return a.Launchers.Play(chosen, game)
}

// letSeeInstances never takes --yes as an answer, because it changes the permissions of another
// program.
func (a App) letSeeInstances(chosen launcher.Launcher, assumeYes bool) error {
	missing := a.Launchers.MissingPermission(chosen)
	if !missing.IsMissing() {
		return nil
	}
	if assumeYes || !a.Console.Input.IsTerminal() {
		return missing.Refused()
	}
	text := a.Messages.Launchers
	if err := a.confirm(text.CannotSee(chosen.Name, missing.Command), false, text.NotAllowed); err != nil {
		return err
	}
	return a.Launchers.Grant(missing)
}

// findLauncher asks only when there is more than one, and when somebody can answer.
func (a App) findLauncher(wanted string) (launcher.Launcher, error) {
	if wanted != "" {
		return a.Launchers.Choose(wanted)
	}
	if usual, isKnown := a.Launchers.Usual(); isKnown {
		return usual, nil
	}
	if !a.Console.Input.IsTerminal() {
		return launcher.Launcher{}, launcherNeededError{}
	}
	text, installed := a.Messages.Launchers, a.Launchers.Suitable()
	if len(installed) == 0 {
		return a.askLauncher(text.NoneFound)
	}
	var names []string
	for _, found := range installed {
		names = append(names, found.Name)
	}
	position, err := a.Console.choose(text.Which, append(names, text.Another), a.Messages.Program.ChoiceHint)
	if err != nil {
		return launcher.Launcher{}, err
	}
	if position == len(installed) {
		return a.askLauncher(text.Field + ":")
	}
	return a.Launchers.Choose(installed[position].Path)
}

func (a App) askLauncher(question string) (launcher.Launcher, error) {
	answer, err := a.Console.prompt(question)
	if err != nil {
		return launcher.Launcher{}, err
	}
	return a.Launchers.Choose(answer)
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
	a.succeed(messages.Reset)
	return nil
}

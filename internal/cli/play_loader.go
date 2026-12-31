package cli

import (
	"context"

	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/loader"
)

// installLoader goes on without it when the user refuses, and when nobody can answer, because the
// user may install it in the launcher.
func (a App) installLoader(ctx context.Context, missing loader.Installation, assumeYes bool) (isInstalled bool, err error) {
	if !missing.IsNeeded() || (!assumeYes && !a.Console.Input.IsTerminal()) {
		return false, nil
	}
	text := a.Messages.Launchers
	name, minecraft := explain.LoaderName(missing.Target.Loader), string(missing.Target.Version)
	if !assumeYes {
		accepted, err := a.Console.ask(text.ConfirmLoader(name, minecraft), a.Messages.Confirmation)
		if err != nil || !accepted {
			return false, err
		}
	}
	if missing.RunsInstaller() {
		a.inform(text.RunsInstaller(name))
	}
	if err := a.Loaders.Install(ctx, missing, func(loader.Stage) {}); err != nil {
		return false, err
	}
	a.succeed(text.LoaderInstalled(name, minecraft))
	return true, nil
}

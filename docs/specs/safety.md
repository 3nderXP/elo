# Safety invariants

- Validate instance and managed-folder names before path composition.
- Never remove an external or divergent symlink.
- Never overwrite an original backup.
- Keep the files of the user by default. Replace mode is a choice.
- Never repair a path that is not of Elo.
- Never execute `.conf` files.
- Never run a program that was downloaded without checking its hash, nor let the installer of a loader
  write in the folder of the game.
- On Windows, never give the rights of an administrator to the launcher, the game, or the browser.
- Test the links, and look for files in use, before the first change of an activation.
- Never change a permission of another program without showing it and having a yes. `--yes` is not enough.
- Require confirmation for replace mode and instance removal.
- Keep recovery state after reset failures.
- `ACTIVE_INSTANCE`, `LINKED_*`, `ORIGINAL_*`, symlinks, and backups must agree.
- Self-uninstall must validate the active installed release and installer-owned
  command links before removal.
- Never remove an addon that another installed addon is known to require without a
  separate confirmation or `--force`; `--yes` alone is not enough. The same goes for any
  change after which something would stop working.
- Never replace or remove a file that the user changed without saying which one.
- Never reset settings, controls, or worlds when addons or modpacks change.
- Write down every change of addons before it starts, and refuse another one while an
  interrupted change waits to be undone.
- Send only the SHA-512 of a file to identify it, never its name or content.
- Preserve `ELO_HOME` unless `--purge` is explicit, the directory has initialized
  Elo state, and the path is not `/` or `$HOME`.
- Keep a working copy of Gum when a command outside the installation is a link to the
  private one of the Bash version.
- Treat addon integrity caches as derived hints only. Destructive operations
  must recalculate current hashes and must never trust cached display state.

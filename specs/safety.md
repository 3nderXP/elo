# Safety invariants

- Validate instance and managed-folder names before path composition.
- Never remove an external or divergent symlink.
- Never overwrite an original backup.
- Never execute `.conf` files.
- Require confirmation for replace mode and instance removal.
- Keep recovery state after reset failures.
- `ACTIVE_INSTANCE`, `LINKED_*`, `ORIGINAL_*`, symlinks, and backups must agree.
- Self-uninstall must validate the active installed release and installer-owned
  command links before removal.
- Never remove an addon that another installed addon is known to require without a
  separate confirmation or `--force`; `--yes` alone is not enough.
- Preserve `ELO_HOME` unless `--purge` is explicit, the directory has initialized
  Elo state, and the path is not `/` or `$HOME`.
- Keep a working copy of Gum when a command outside the installation is a link to the
  private one of the Bash version.
- Treat addon integrity caches as derived hints only. Destructive operations
  must recalculate current hashes and must never trust cached display state.

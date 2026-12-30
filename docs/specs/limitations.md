# Current limitations

- Activating an instance has no transaction journal and no rollback command. Only changes of
  addons and modpacks can be undone, the last five of each instance
- One configured `.minecraft` directory
- Elo knows the folders of common mods, such as `xaero` and `journeymap`. What it does not
  know is shared until the user separates it
- Trees that a modpack brings (`icon.png`, `data`, `defaultconfigs`, `kubejs`, `scripts`)
  are tracked per instance through `MANAGED_PATHS`; transient logs, caches, crash
  reports and screenshots remain unmanaged
- Addons come only from Modrinth, and modpacks from Modrinth and Feed The Beast; no CurseForge
  provider or provider authentication; see [providers.md](providers.md)
- Play installs Fabric, Quilt, Forge, and NeoForge only for launchers that share one folder of the game.
  The ones with profiles install it themselves; see [launchers.md](launchers.md#loaders)
- Forge for Minecraft older than 1.7.10 is left to the launcher
- The installers of Forge, from Minecraft 1.12.2 on, and of NeoForge need Java, which Elo does not download
- Elo does not notice that the launcher is open while it installs a loader, and only asks to close it
- `.mrpack` files that belong to the launcher are skipped
- Shader ZIP installation does not install or configure Iris or OptiFine; Elo
  only uses that platform choice to resolve compatible provider versions
- What a mod needs is only known when the provider or its file says so. Elo names the mods
  that it cannot read
- Whether a config file, a data pack, or a script needs a mod is not known
- Changing the loader of an instance does not change its addons
- When every instance shares `options.txt`, a resource pack whose file gets another name in an
  update has to be turned on again
- A resource pack that was off has to be chosen in the game again, because the game forgets the ones
  that it does not find
- A modpack from a file is updated with another file, and it is not compared with Modrinth
- Cached list status relies on portable file metadata fingerprints; destructive
  addon operations always bypass it and recalculate SHA-512
- On Windows, Elo needs an administrator or the Developer Mode, because of the links; see
  [linking.md](linking.md#on-windows). Nobody tried it yet with the game open on a real Windows
  ([#59](https://github.com/3nderXP/elo/issues/59))
- On Windows, the program has no signature, so the question about an administrator says that the publisher is
  unknown, SmartScreen warns about a file that a browser downloaded, and Smart App Control may block Elo; see [infrastructure.md](infrastructure.md#signature-on-windows)
- On Windows, the program is in a folder of the user, who can change it, and it opens as an administrator. A
  malicious program that already runs in that account could take its place and wait for the yes to the question of
  Windows. With the Developer Mode, Elo can open without an administrator, and this does not exist
- On Windows, a file that opens in the middle of an activation, or that is in use more than two folders deep,
  stops it halfway. Repeating it continues
- On Windows, a Warp that was already open without the rights of an administrator opens Elo without them
- **Play** starts the game only in Legacy Launcher, Prism Launcher, PolyMC, MultiMC, and ATLauncher, and
  only when they already have the version of the instance; see
  [launchers.md](launchers.md#starting-the-game). In the others the user starts it, and Elo does not check
  whether the launcher has that version
- Starting the game was only tried with Legacy Launcher on Linux. The others follow their source code
- Elo recognizes the launchers of a list, by their name; see [launchers.md](launchers.md). Any other
  program has to be chosen by hand, and so does a folder of the game that was moved
- Only one profile at a time in Prism, MultiMC, and others with one folder for each
- The launcher from the Microsoft Store is not found on Windows
- A launcher from Flatpak only sees the instances with a permission. **Play** offers it, and who only
  activates and opens the launcher by hand gives it by hand; see
  [launchers.md](launchers.md#launchers-from-flatpak)
- A terminal that opens a program in a way that Elo does not know needs the complete command of the user.
  Without it, the shortcut opens only the terminal
- The shortcut was not tried with Kitty and Warp on macOS
- GNOME Terminal, Ptyxis, GNOME Console, Konsole, Warp, Apple Terminal, iTerm2, and others always show
  their title bar, because they have no option to hide it in one window; see
  [runtime](runtime.md#the-title-bar)
- Human-oriented output only; no JSON

# How it writes files

Paths, overrides, symlinks, and backups. Moved out of the README.

- Rendered theme assets are written once to the durable store under `$XDG_DATA_HOME/sf2/<app>/` (`~/.local/share/sf2/<app>/` when unset), so an installed theme keeps working after any source checkout or tool cache is removed.
  The file at the application's own location is a managed symlink into that store, one link per asset file; sf2 never replaces or links a whole `colors/`, `themes/`, or configuration directory.
  Assets are content-addressed by what they hold: unchanged assets are shared across targets and across theme switches with no rewrite, and a changed catalog or renderer regenerates exactly the files whose content differs.
  A re-apply of the same selection writes nothing.
- With `--link-from <checkout>`, assets render inside `<checkout>/.sf2/<app>/` from that checkout's own catalog instead, and the application's links point there with no copy in the durable store.
  The dependency is recorded per target and sticks to later plain `apply` runs, so editing a palette in the checkout and re-running `sf2 apply` refreshes what the application loads through the unchanged links.
  A moved or deleted checkout stops mutation with an error naming the checkout and the remedy; sf2 never falls back to the embedded catalog silently, and running sf2 inside a checkout never enables linking on its own.
- WezTerm schemes appear in `$XDG_CONFIG_HOME/wezterm/colors/` (each a link into the store, which WezTerm follows), or `~/.config/wezterm/colors/` when `XDG_CONFIG_HOME` is unset, even when `--config-dir` or `WEZTERM_CONFIG_FILE` selects another `wezterm.lua`, or `WEZTERM_CONFIG_DIR` is set.
- WezTerm scheme files, Herdr managed ids, Neovim colorschemes, and Codex themes use the `sf2-<catalog-id>` installed identity.
- The active WezTerm scheme is a managed pointer that auto-switches the selected character's dark and light siblings from host appearance.
  Each WezTerm configuration file has its own pointer, at `sf2-theme/wezterm-current-<digest>.lua` beside the file the filesystem opens and named after its path, so `--config-dir`, `WEZTERM_CONFIG_FILE`, or a symlink to the same file all share it; for `~/.wezterm.lua` that is `~/sf2-theme/`.
- A `wezterm.lua` whose sf2-themes integration still loads a pointer an earlier release wrote, such as the shared `~/.config/sf2-theme/wezterm-current.lua`, keeps that selection and is moved to its own pointer on the next `setup` or `apply`; the older file is never written or removed, since another config may still load it.
- sf2-themes writes `wezterm.lua` only as a new file, by replacing its own integration as a whole, or, with `--adopt`, by adding its integration to a file whose every line it can verify. It leaves every other `wezterm.lua` unchanged.
- A config path that goes through `..`, or spells an existing directory or file differently from the disk (letter case or Unicode normalization), is refused for every app; pass the real path.
  The same holds for every symlink the path follows: a link to another spelling of a file, or through a missing directory and back out with `..`, is refused rather than resolved to whatever file a lexical reading names.
- Herdr app installs `~/.config/herdr-app/themes/sf2-*.json` and selects a light/dark pair in `~/.config/herdr-app/settings.json`.
- Herdr TUI updates only a marked block in `~/.config/herdr/config.toml`, including `auto_switch` and per-mode `[theme.custom.dark]`/`[theme.custom.light]` overlays for the selected character.
- Neovim colorschemes appear in `~/.config/nvim/colors/` as links into the store, with the active character pair at `~/.config/nvim/sf2-theme/current.lua`.
- Neovim also manages the startup loader at `~/.config/nvim/plugin/sf2-theme.lua`.
- Codex custom themes appear in `~/.codex/themes/` as links into the store, with the active theme in `~/.codex/config.toml` under `[tui]`.
- Claude Code custom themes appear in `~/.claude/themes/` as links into the store, with the active theme in `~/.claude/settings.json` under `theme`.
- Starship updates the marked palette before the first table in `~/.config/starship.toml` and refreshes `~/.config/sf2-theme/zsh-syntax-highlighting.zsh`.
- Lazygit themes go in its `themes/` directory, and the selected `gui.theme` plus wildcard author color are managed in `config.yml`.
- Every write is planned and checked before the first one happens, so a refusal, a symlink, or a file sf2 cannot replace anywhere in the plan leaves every file untouched.
- Before writing, sf2 checks that each write can succeed: nothing but a regular file stands where it writes, the file is not immutable or append-only, and its directory takes new files.
- `apply` and `setup` delete nothing, and they replace a file other than the app's own config only when it wrote that file: the manifest records its SHA-256, or it holds exactly what sf2 writes there for some theme, as releases before the manifest wrote. A file you made or changed, whatever its name, stops the command until you move it aside.
- Files earlier releases named `street-fighter-ii-*` (WezTerm and Neovim) or `<id>.tmTheme` (Codex) are left in place; remove them yourself when you no longer use them.
- Symlinks are refused unless you pass `--follow-symlinks`.
- `sf2 remove` deletes only what the manifest verifies sf2 wrote: each managed link whose target still matches, each store asset no other target uses, and each integration file still holding exactly what sf2 recorded.
  A file or link you changed after sf2 wrote it stays, and the command says so; a prior setting sf2 kept is restored byte for byte only when you have not edited that file since.
  Store assets shared with another managed target stay until the last target using them is removed.
- Existing files keep their mode and get a timestamped `.bak.*` copy before the first real change; a second copy in the same second gets a `.1` suffix instead of replacing the first.
- Every `setup` or `apply` that writes records what it owns in `~/.local/state/sf2/manifest.json` (or under `XDG_STATE_HOME`): per app and configuration target, the selection, each managed file with its SHA-256, and the edited setting file.
- The first time sf2 changes a setting file you already had, a copy of your original is kept under `~/.local/state/sf2/backups/<app>/`.
- `--dry-run` writes no state, and an unreadable manifest, or a symlink or wrong kind of file where sf2 keeps its state, stops the command before any file is written.
- Commands that write take a lock on `manifest.lock` and decide their changes again under it, so concurrent runs record every target and a queued run never undoes one that finished first.
- Before it takes the lock, a run that would change files checks that sf2 can record them: no symlink or wrong kind of file where it keeps its state or lock, and a manifest it can replace (not immutable or append-only, replaceable in a sticky directory, in a directory it can write). Such a refusal writes nothing, not even the lock, and `--dry-run` makes the same checks and reports the same refusal.
- A run that changes no app file writes no backup or kept copy, but it can still create or update the manifest and its lock to record what sf2 owns, such as the first run after an install from before the manifest.
- A run that fails part way, or whose record cannot be saved, puts back every file it wrote (bytes, mode, and times, and the times of the nearest existing directory it wrote under), removes the backups and directories it made, and returns the manifest and kept copies to what they were. Only the state directory and its `manifest.lock` stay, because another command may be waiting on the lock.
- If a command is killed after changing an application but before recording it, run the same command again: it records what is on disk and removes the leftover `.manifest.json.*` file.

Override configuration locations with `--config-dir`, `CODEX_HOME`, `CLAUDE_CONFIG_DIR`, `WEZTERM_CONFIG_FILE`, `HERDR_CONFIG_PATH`, `NVIM_CONFIG_DIR`, or `XDG_CONFIG_HOME`; `WEZTERM_CONFIG_DIR` moves neither the WezTerm target nor its scheme files, and the state directory follows `XDG_STATE_HOME`.

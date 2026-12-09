# Apply, and the setup fallback

One command per app, then nothing. Moved out of the README.

`apply` prepares the theme assets, installs or repairs the app's integration, and selects a theme (default: `main`) in one step.
It is idempotent: the first run and the hundredth do the same work, and a repeat with nothing to do reports `no changes`.

Rendered assets are written once into `~/.local/share/sf2/<app>/` and the application location holds a managed symlink per file, so themes keep working without any checkout or cache, and switching themes rewrites nothing but the selection pointer.
`sf2 remove <app>` reverses the integration: it removes exactly what the manifest verifies sf2 wrote, restores your prior setting when you have not edited it since, keeps assets another target still uses, and never touches your own files, links, or themes.

`setup` runs the same integration but keeps an existing selection unless `--theme` is given.
Use it to repair integration without changing the active theme.

## Who owns the theme setting

Before writing anything, every command reads the app's config and decides who owns its theme setting.
The whole run is planned and checked first, so a run that refuses writes nothing and creates no backup, and a run that fails part way puts everything back.
`apply` and `setup` delete nothing, and never replace a file they did not write, whatever its name: a scheme or pointer file you made or edited stops the command until you move it aside.
`--dry-run` prints exactly the writes the real run would make.

| The app's theme setting | `apply`, or `setup --theme` | `setup` |
|---|---|---|
| Not set yet | selects the theme | selects the theme |
| Managed by sf2-themes | replaces it in place | keeps the selection |
| Written by an older sf2-themes | upgrades it | upgrades it and keeps the selection |
| Your own theme | refuses; `--adopt` replaces it | installs the theme files and keeps your theme; `--adopt` replaces it |
| A shape sf2-themes cannot edit | refuses and prints the manual fix | same |
| Broken (invalid file or incomplete sf2-themes markers) | refuses | refuses |

Every refusal exits nonzero with one message on stderr, and writes nothing: no theme files, pointer, backup, or state.
For a shape it cannot edit, the message is the manual fix, then an instruction to run the command again.

`--adopt` works for every app except Slack, and does nothing where no theme of your own is in the way.

`setup` reports what it did with the selection:

- `kept sf2-ryu` when it found a selection it can read, which is what `current` prints.
- `no selection found, selected sf2-main` when there was none.
- `selection unreadable, reset to sf2-main` when an sf2-themes selection exists but does not name a catalog theme.
- `kept your own theme` when the setting belongs to you.

The CLI keeps short catalog ids such as `ken` and `ryu-light` for input.
File-writing adapters install and select the corresponding prefixed ids such as `sf2-ken` and `sf2-ryu-light`.
Slack prints a paste string and does not install an `sf2-` identity.

Every mutation command takes `--dry-run` to print the full plan without writing, `--verbose` to list every file operation, `--config-dir` to write under a different directory, `--follow-symlinks` to write through destination symlinks, and `--adopt` to replace a theme setting sf2-themes does not manage.

`apply` and `setup` also take `--link-from <checkout>` to render assets inside that checkout from its own catalog and link them with no copy in the durable store; the dependency sticks to the target, is surfaced by the command summary and `status`, and a missing checkout stops mutation with an error rather than a silent fallback.

Examples below assume the installed binary; `sf2-themes` works in place of `sf2`.
From a checkout, use `mise run apply -- …` or `mise run setup -- …` in place of `sf2 apply …` or `sf2 setup …`.

```sh
sf2 apply wezterm
sf2 apply wezterm --theme ryu

sf2 apply herdr --theme chun-li
herdr server reload-config

sf2 apply nvim --theme ryu-light

sf2 apply codex --theme ryu-light

sf2 apply claude --theme ryu-light

sf2 apply starship --theme vega

sf2 apply lazygit --theme vega

sf2 apply slack --theme ken
```

Starship apply writes a marked block with `palette = "sf2"` and the `[palettes.sf2]` table before the first table in `starship.toml`, because Starship reads `palette` only as a top-level key.
A marked block an older version appended at the end of the file moves there on the next run.
A top-level `palette` of your own is your own theme, so `apply` refuses it until you pass `--adopt`.
Starship apply also refreshes `~/.config/sf2-theme/zsh-syntax-highlighting.zsh`; source it after `zsh-syntax-highlighting.zsh` to tint zsh command tokens.
When plain `setup` keeps your own palette, it writes neither file.

Lazygit installs all 36 complete theme fragments under its `themes/` directory and selects the requested theme in `config.yml`.
An unmarked `gui.theme` section is your own theme.

Slack setup and apply print one four-color import line: `ui.background`, `ui.accent`, `semantic.green`, and `semantic.red`.
Paste that line into Preferences, Appearance, Custom theme, Import theme.
Set Color Mode to match the theme and turn Darker sidebars off.
Slack writes no file, ignores `--config-dir`, `--follow-symlinks`, and `--adopt`, and `current slack` fails because there is no theme file to read.

WezTerm apply writes every catalog scheme to WezTerm's standard search directory (`$XDG_CONFIG_HOME/wezterm/colors/` or `~/.config/wezterm/colors/`), a pointer that returns the selected character's dark or light sibling from `wezterm.gui.get_appearance()`, and a Lua integration in `wezterm.lua` that loads the pointer.
`--config-dir` and `WEZTERM_CONFIG_FILE` choose the `wezterm.lua` and its pointer, but never move the scheme files; `WEZTERM_CONFIG_DIR` moves neither the target nor the scheme files.
Applying `ryu` or `ryu-light` selects the same pair.
An empty or missing `wezterm.lua` gets a starter config.
An integration sf2-themes wrote, including the older forms and the `config.color_scheme = "street-fighter-2"` line from early releases, is replaced as a whole by the current one.
sf2-themes never edits a line you wrote.
`--adopt` adds its integration to your `wezterm.lua` only when every line is something it can verify: a blank line, a `--` line comment, `local wezterm = require("wezterm")` (either quote; parentheses optional), one `local <name> = wezterm.config_builder()`, a single-line `<name>.<setting> = <literal>` other than `color_scheme`, and `return <name>`. A literal is an integer or a simple decimal (`12`, `-1.5`), `true`, `false`, a quoted string with no escapes, or `wezterm.<fn>()` with no argument, one double-quoted string, or a number. `<fn>` is a lowercase name.
The adopted file is your file's exact bytes with the integration inserted before `return <name>`, its lines ending as yours do; a file whose lines end differently (LF and CRLF mixed) gets the manual steps instead.
Anything else is left unchanged in `wezterm.lua`. A shape sf2-themes cannot edit is refused by every command, which writes nothing and prints where to paste the integration. A `color_scheme` of your own is your theme, so `--adopt` leaves that assignment in place: `apply`, `setup --theme`, and `--adopt` write nothing and print where to paste the integration and which assignment to remove. Plain `setup` installs the scheme files and the pointer and leaves `wezterm.lua` unchanged, as it does for any theme of your own.
Every command writes nothing, and names the binding, when a name the integration uses (`pcall`, `require`, `loadfile`, `_ENV`) is bound before the integration.
That check reads the file, not what it does when it runs. The integration protects its runtime work and does not read `type`, `dofile`, or `string.find`; code that changes those names or the modules they use at run time, such as `_G.type = nil` or `string.find = nil`, fails soft: the theme still applies when it can, and otherwise the rest of your config loads without it.
A `wezterm.lua` that is not valid Lua, or whose path, or a symlink it follows, goes through `..` or a spelling that differs from the disk, is refused with nothing written.
Comments and strings never count as integration.
The pointer is the selection only while sf2-themes' integration loads it. With your own color scheme, `current wezterm` exits with `error: no WezTerm theme applied yet`.

Neovim apply installs every catalog colorscheme as `sf2-<catalog-id>.lua` under `~/.config/nvim/colors/`, a managed current-theme pointer under `~/.config/nvim/sf2-theme/current.lua`, and a plugin loader under `~/.config/nvim/plugin/sf2-theme.lua` so the pointer is read on every startup.
The pointer selects the matching dark or light colorscheme from `TERM_THEME` (set by the WezTerm integration) or `'background'`. Applying `ryu` or `ryu-light` selects the same pair.

Codex apply writes every catalog theme as `sf2-<catalog-id>.tmTheme` under `$CODEX_HOME/themes/` and selects the active prefixed theme with `[tui].theme` in `$CODEX_HOME/config.toml`.
A `[tui].theme` that is neither an `sf2-` id nor a short catalog id from an older version is your own theme.
An inline `tui = { ... }` value is a shape sf2-themes cannot edit; convert it to a `[tui]` table and run the command again.
Restart Codex after applying a theme, or reselect it with `/theme` in an existing session.

Claude Code apply writes every catalog theme as `sf2-<catalog-id>.json` under `~/.claude/themes/` and selects it with `theme` in `~/.claude/settings.json`. Reselect it with `/theme` in an existing session. Claude Code has no host-appearance auto-switch for custom themes, so applying `ryu` or `ryu-light` just pins that one sibling, like Codex.

Applying or setting up a theme replaces the managed unprefixed files from older versions so the old and `sf2-` identities are not left side by side.

Herdr apply enables `auto_switch` for the selected character (or `main`) and writes per-mode `[theme.custom.dark]`/`[theme.custom.light]` overlays, so the character palette itself follows host appearance (needs Herdr v0.9.0 or newer, which ships herdr#2324). Applying `chun-li` or `chun-li-light` selects the same pair. Reload with `herdr server reload-config` after applying.

An unmarked `[theme]`, `[theme.*]`, or top-level `theme =` in the Herdr config is your own theme.

## Herdr desktop app

```sh
sf2 apply herdr-app --theme chun-li
sf2 setup herdr-app
sf2 current herdr-app
```

`herdr-app` installs all catalog entries as `sf2-<catalog-id>.json` in `~/.config/herdr-app/themes/`.
It merges `theme.light` and `theme.dark` into `settings.json` in that directory's parent, preserving unrelated settings and theme keys.
Applying either sibling selects the same character pair.
A selection that is not a matching SF2 pair, including two different SF2 characters, is your own theme.
Use `--config-dir` for a different app directory, or `XDG_CONFIG_HOME` to change the config root.

Each theme contains its terminal palette and mode-specific canvas, chrome, surface, border, and accent colors.
Settings apply live.
Appearance is preserved: omit it in Herdr settings to follow the system, or use Herdr's `appearance` setting to force light or dark.
Layout themes take precedence over settings, and the theme picker overrides both.
Top-level settings and layout color overrides apply to both modes; SF2 keeps its mode-specific colors inside theme files.
The `herdr` target continues to configure the TUI separately.

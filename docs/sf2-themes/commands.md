# Commands

Inspection commands and boss aliases. Moved out of the README.

```sh
sf2 apps
sf2 themes
sf2 show ryu
sf2 show ryu-light
sf2 validate --all
sf2 status
sf2 status codex
sf2 current wezterm
sf2 apply herdr --theme boxer --dry-run
sf2 remove nvim
sf2 remove wezterm --config-dir ~/dotfiles/wezterm
sf2 apply nvim --theme ryu --link-from ~/src/sf2-themes
sf2 apply herdr-app --theme ryu-light
sf2 current herdr-app
sf2 current nvim
sf2 current codex
sf2 current claude
sf2 current starship
sf2 current lazygit
```

`sf2` and `sf2-themes` are the same entry point, and each command has its own `--help` for supported flags.
From a checkout the same commands work as `go run ./cmd/sf2-themes …`.

Boss aliases: `boxer` (Balrog), `claw` (Vega), `dictator` (M. Bison).

`herdr` targets the TUI; `herdr-app` targets the desktop app.
`current herdr-app` reads the configured matching SF2 pair and reports its dark installed ID.
It fails for foreign or independently mixed pairs and cannot observe layout or picker overrides.
Every `current` command reads the same selection `setup` reports as kept, and fails when there is none it can read.

`status` prints one tab-separated line per configurable app in `apps` order, with no header: app, ownership class, and current sf2 theme id or `-`.
The ownership classes are `absent`, `managed`, `legacy`, `foreign`, `unknown-shape`, and `broken`.
It reads configuration and writes nothing.
It exits zero whenever every app could be inspected, even when a config is foreign, unknown-shape, or broken.
`status <app>` prints that app only and accepts `--config-dir`.
A target recorded as linked from a checkout prints an extra line naming the checkout, and says so when the checkout is missing.

`sf2 remove <app>` takes the same target overrides as `apply` (`--config-dir` and the per-app environment variables) plus `--dry-run`.
It removes every file and link the manifest verifies sf2 wrote for that target, restores a prior setting it kept only when you have not edited the file since, and leaves store assets another managed target still uses in place.
It never deletes a file you wrote or edited, a link you made, or a theme that is not sf2's, and it never removes the `sf2` binary itself.
Slack is excluded because it has no configuration file or installed sf2 identity.

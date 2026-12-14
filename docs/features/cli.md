# sf2-themes CLI and app adapters

The `sf2-themes` binary, also linked as `sf2`, lets a user inspect the embedded catalog, validate themes, inspect ownership state, and apply a complete theme integration for supported applications while preserving unrelated configuration.

## Sub-features

- `cli.entry-points` makes one binary answer as both `sf2-themes` and `sf2`, prints only the bare stamped version for `--version`, embeds the catalog, and treats the removed `install` command as a usage error.
- `cli.commands` provides the `apps`, `themes`, `show`, `validate`, `status`, `current`, `remove`, and boss-alias behavior documented in `docs/sf2-themes/commands.md`, plus per-command `--help` with real flags independent of terminal width.
- `cli.assets` writes rendered theme assets once into the durable store under `XDG_DATA_HOME` and reaches them from each application through managed per-file symlinks, so installed themes survive checkout and cache removal, unchanged assets are shared across targets and theme switches, and `--link-from <checkout>` renders inside the checkout with no store copy, records the dependency, and diagnoses a missing checkout without falling back.
- `cli.adapters` makes `apply` one complete idempotent step for every app, refuses a foreign theme unless `--adopt`, keeps a foreign theme during plain `setup`, writes nothing on refusal, repairs with `setup` without reselecting, preserves unrelated configuration, refuses unsafe symlinks, backs up overwritten files, and reports the target, appearance behavior, and reload step.
- `cli.standalone` makes a copied binary with no sibling files list and apply all 36 themes, and makes release assets install through `install.sh` with checksum verification and a working theme application.
- `cli.apply-real` activates a selected theme in a real supported application after `apply` against its real configuration shape.

## How to get to it (user POV)

- Install the released binary with the `install.sh` command in `docs/sf2-themes/install.md`, then run `sf2 <command>` or `sf2-themes <command>`.
- Run inspection commands such as `sf2 apps`, `sf2 themes`, `sf2 show ryu`, `sf2 status`, or `sf2 current wezterm`.
- Run mutation commands such as `sf2 apply wezterm --theme ryu` or `sf2 setup wezterm`.
- Run removal commands such as `sf2 remove wezterm` or `sf2 remove nvim --config-dir <dir> --dry-run`.
- From a checkout, run `go run ./cmd/sf2-themes <command>`, `mise run apply -- <app> --theme <id>`, or `mise run setup -- <app>`.
- Open the target application after `apply` to observe the activated theme; Slack receives a paste string instead of a written configuration.

## Driving it with mise

Preconditions:

- Run from the repository root of the checkout under test.
- Use disposable `HOME`, `XDG_CONFIG_HOME`, `XDG_DATA_HOME`, `XDG_STATE_HOME`, and application configuration paths for mutation proof.
- Do not run mutation proof against a real user configuration unless the operator deliberately chooses that manual test.

- **Binary entry proof.** Run `go test -count=1 ./cmd/sf2-themes/...`; `TestVersionPrintsStampedVersionOnly` and `TestBinaryCarriesTheCatalog` pass.
- **Installer entry proof.** Run `go test -count=1 ./internal/parity/...`; `TestInstallerInstallsAndLinksSf2` and the parity cases for the removed `install` command pass.
- **Command surface proof.** Run `go test -count=1 ./internal/cli/... ./internal/catalog/... ./internal/parity/...`; command parsing, help, aliases, catalog lookup, output bytes, and usage errors pass against the CLI tests and parity goldens.
- **Adapter mutation proof.** Run `go test -count=1 ./internal/adapters/... ./internal/plan/... ./internal/fsys/... ./internal/cli/... ./internal/parity/...`; adapter planning, ownership outcomes, dry runs, backups, symlink refusal, idempotence, and written-file bytes pass.
- **Asset lifecycle proof.** Run `go test -count=1 ./internal/cli/ -run 'TestInstalled|TestTwoTargets|TestLinkFrom|TestRemove' -v`; durable-store reuse across targets, per-file symlinks, checkout-backed linking with palette re-renders and missing-checkout diagnostics, independent targets, and verified-only removal pass.
- **Standalone binary proof.** Run `mise run test`; the embedded-catalog binary test, installer tests, parity goldens, and repository contract tests pass.
- **Release rehearsal proof.** Inspect `.github/workflows/verify.yml` for the `release-rehearsal` job; it runs `scripts/ci/build-release.sh` and `scripts/ci/rehearse-install.sh` on Linux and macOS, including the Debian clean-machine rehearsal.
- **Real application proof.** In a disposable environment run `tmp_home="$(mktemp -d)"; HOME="$tmp_home" XDG_CONFIG_HOME="$tmp_home/.config" XDG_DATA_HOME="$tmp_home/.local/share" XDG_STATE_HOME="$tmp_home/.local/state" mise run apply -- wezterm --theme vega`, then open WezTerm; the selected Vega theme is active and the command's summary names the written target.
- **Aggregate proof.** Run `mise run verify`; build, Go tests, lint, catalog validation, shell checks, and web checks all pass.

## Gotchas

- Unit tests use synthetic configuration trees, so real application quirks such as WezTerm reload timing, Herdr server reload, and Starship sourcing order remain manual proof.
- The parity goldens pin CLI output and written files; re-record them with `mise run parity:record` only for an intended behavior change, and treat a golden diff in review as one.
- The release rehearsal proves the locally built release assets, not the upload or availability of a published GitHub Release.
- A dry-run must record nothing in state, so do not use it as mutation proof.

# Vision

SF2 Themes exists so people can bring Street Fighter II-inspired colors to the tools they use.
It serves people working in supported terminal and desktop applications, turning one theme catalog into usable app-specific themes.
It owns exactly one thing: a coherent theme pack and the tooling needed to use and explore it.

## One catalog, distinct identities

The catalog is the source of truth for theme colors and semantic roles, and standard theme names do not conceal local color overrides.
The catalog stays focused on the Street Fighter II arcade roster rather than expanding into unrelated community themes.
Each supported integration translates those colors into the host application's actual theme format.
Dark and light variants retain a recognizable shared identity while meeting the needs of each mode.
Theme identities remain easy to select and distinguish from themes supplied by other projects.
Visual choices prioritize readable text and meaningful semantic distinctions over decorative color alone.
The project validates theme data and keeps generated previews and site data aligned with the catalog.

## Useful in real applications

A theme is useful when the host application can actually load and select it.
Integrations use the host's supported configuration surfaces rather than assuming every app has the same capabilities.
Where the host supports appearance switching, related dark and light variants work together.
Where it does not, selection is explicit about the variant in use.
A new integration earns its place by faithfully applying the shared catalog and documenting host-specific limitations.
An integration with only a small subset of the catalog colors is not enough.
The project favors a straightforward path from installation to a selected theme.
A single command can synchronize the selected theme across installed applications while respecting their configuration.
Repeating an operation should not create needless changes.

## Respect user configuration

The project changes only configuration and assets it can identify as its own or the user explicitly authorizes it to adopt.
Unrecognized configuration is preserved rather than rewritten on a guess, even when a backup is available.
Symlinks are not followed without an explicit choice.
Backups and dry runs give people a way to inspect and recover from changes.
Removal does not delete unrelated files or settings.
When an operation cannot safely finish, its result says so instead of claiming success.

## Ship a self-contained experience

People can install and run the CLI without installing a language runtime.
Release artifacts contain the catalog needed to operate without a source checkout or separately downloaded catalog updates.
The installer checks downloaded artifacts for integrity and explains supported installation and upgrade paths.
Documentation and command output describe the behavior that actually ships.
Changes to public behavior are checked against real command and configuration contracts.
Tests isolate themselves from a person's real application configuration.

## Explore before applying

The site makes the catalog visible and helps people find a theme and an appropriate install command.
Site colors and previews derive from the same catalog as the CLI.
The site remains usable across screen sizes and with keyboard navigation.
Site fonts and assets can be bundled to support previewing without third-party network access.
The visual presentation reflects the terminal-oriented character of the pack without obscuring its content.

## Scope

SF2 Themes is an unofficial fan project, not a product affiliated with or endorsed by Capcom.
It is a theme pack and integration tool, not a general-purpose configuration manager or a separate arcade game.
It is not a substitute for the applications it themes or their own documentation.
It does not silently take ownership of arbitrary user configuration.

A change aligns when it makes the shared themes more usable or understandable while respecting host behavior and user configuration.
A change should be resisted when it fragments the catalog, misrepresents a result, or trades safe ownership for convenience.

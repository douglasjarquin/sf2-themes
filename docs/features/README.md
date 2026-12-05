# SF2 Themes verification map

This directory is the maintained source for verifying the user-facing behavior of SF2 Themes.
Read this index before driving the product, then use the matching feature file as the recipe.

## Baseline preconditions

- Run commands from the repository root of the checkout under test.
- Install the pinned tools with `mise install` and the project dependencies with `mise run deps` before browser verification on a fresh checkout.
- Treat `themes/`, the CLI, and the static site as one product surface whose canonical data comes from the checkout under test.
- Never point `setup` or `apply` at a real user configuration; use a disposable `HOME` and XDG directories for mutation recipes.
- Let the e2e runner own the Astro preview process it starts, and do not reuse or stop another worktree's server.
- Treat the live GitHub Release and GitHub Pages deployment as production proof outside the local baseline.

## Driving conventions

- Start every recipe from the baseline state unless its preconditions say otherwise.
- Use `mise run verify` as the final aggregate gate, and use the narrower mise, Go, or Aube commands named in a feature file while iterating.
- Treat every command as literal, except that text inside angle brackets is a required substitution.
- `mise run apply` and `mise run setup` forward their arguments to the project CLI.
- Browser behavior is driven by the locator-only TypeScript e2e suite in `web/tests/*.e2e.ts` through the `web` package scripts.
- Name the exact automated command, test file, or manual operator step behind each claim instead of inferring coverage from a nearby feature.
- Do not hand-edit generated catalog, preview, favicon, or web-data output while verifying it.

## Proof and skip reporting

- Capture the user action and the resulting state, not only the final screen or command.
- CLI proof includes the command, relevant stdout, relevant stderr, and exit code.
- Browser proof identifies the e2e spec and assertion, or the manual browser state and screenshot when no automated proof exists.
- Mutation proof includes a read-only second view of the stored value, such as `status`, `current`, or an inspected file in disposable state.
- Record the feature ID and entry point used with every proof artifact.
- Report an unreachable path with the attempted command and the unmet precondition.
- Do not report a skipped entry point as verified through a different path.

## Feature entry contract

Each feature file starts with an H1 title and one paragraph describing the user-visible behavior.
It then uses exactly four H2 sections in this order.

1. `Sub-features` lists short IDs with one line for each behavior.
2. `How to get to it (user POV)` lists every user entry point.
3. `Driving it with <harness>` starts with `Preconditions:` and uses labeled bullets that pair each user action with an exact command or operator step and its observable result.
4. `Gotchas` lists traps that can waste or invalidate a verification run.

Keep implementation details out of the map.
Name only user paths, stable handles, required state, commands, and observable proof.

## Features

- [Theme catalog and generated data](./catalog.md) covers catalog validation, generated web data, rejection cases, and preview assets.
- [sf2-themes CLI and app adapters](./cli.md) covers the binary, commands, adapters, release installation, and real application activation.
- [Static theme site](./site.md) covers the Astro package, browsing and preview interactions, install guidance, SEO, retired routes, responsiveness, and deployment.

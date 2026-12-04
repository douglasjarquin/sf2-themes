# STATIC ASTRO WEB APPLICATION

The repository-level guidance in `../AGENTS.md` still applies, and this file records only web-specific seams that are easy to miss.

## DEPLOYMENT AND ROUTING

- Keep `astro.config.mjs` on static output with the `/sf2-themes` GitHub Pages base and the configured production site origin.
- Build every internal page and asset URL with `sitePath()` so local preview, the e2e suite, and GitHub Pages retain the same trailing-slash base contract.
- Use relative route URLs against the e2e suite's base URL (`url()` in `tests/e2e/support.mjs`), and assert `/sf2-themes/.../` when the prefix itself is part of the behavior under test.
- Treat `web/dist/` as the disposable static package consumed by preview and the Pages artifact upload.

## SOURCE OWNERSHIP

- `src/layouts/SiteLayout.astro` owns the document shell, metadata, global theme properties, `SiteHeader`, `SiteFooter`, and the single import of `global.css`.
- Keep shared navigation and footer behavior in their components instead of reproducing site chrome in route files.
- Keep shared tokens, focus treatment, shell layout, and cross-route responsive rules in `src/styles/global.css`, while route-only styling stays co-located with its route or component.
- Route files under `src/pages/` own page composition and progressive route-local interactions, and every normal route renders through `SiteLayout`.
- `src/scripts/site-theme.mjs` owns runtime family/mode switching, URL and localStorage persistence, the `⌘K` palette, SampleBlock binding, and install-step state; presence-guard every binding so pages may opt out.
- Treat `data-*` hooks on the shell and page surfaces as a tested browser contract, and update their Node and e2e consumers with any intentional change.
- `src/data/theme-data.mjs` is the web adapter over the root TOML catalog, so pages and components consume its exports instead of duplicating theme parsing or palette order.
- Run source-importing web commands with `web/` as the working directory because the default theme-data paths resolve the root catalog relative to that directory.

## TYPESCRIPT AND LEGACY JAVASCRIPT

- Write new JavaScript-family code, scripts, tests, and tooling in TypeScript.
- Do not add hand-written `.mjs` files.
- Run TypeScript scripts and tests with the pinned Node 24 runtime and type-check the web project with `astro check` through `mise run web:check`.
- Write Node-run TypeScript in the erasable-syntax subset supported by that runtime.
- Treat the existing `.mjs` files named in this guide, including `src/scripts/site-theme.mjs`, `src/lib/seo.mjs`, `tests/e2e/support.mjs`, and the current `.test.mjs` and `.spec.mjs` suites, as legacy JavaScript.
- Keep those files at their current paths when changing their owned behavior, and do not migrate or rename them merely to satisfy this rule.

## ACCESSIBILITY AND FALLBACKS

- Keep every route useful as static HTML before client scripts run, with native links, buttons, labels, selects, headings, landmarks, and readable content.
- Preserve the existing `aria-current`, `aria-pressed`, accessible names, live regions, status roles, keyboard order, and visible `:focus-visible` treatment when changing interactions.
- Respect reduced motion by removing transitions.
- Feature-detect clipboard APIs, hide unsupported controls where appropriate, and announce success only after the browser operation succeeds.
- Prefer logical CSS properties and verify both desktop and mobile behavior when changing shared layout or controls.

## AUBE AND MISE BOUNDARIES

- From the repository root, use the `mise run web:*` tasks so Node 24 and Aube 2.2.4 come from the pinned toolchain.
- From `web/`, use `aube run <script>` or use `aube -C web ...` from the root for focused package scripts.
- Treat `aubr` as package-script composition used inside `package.json`, not as the repository-level entry point.
- Install from `aube-lock.yaml` with `mise run web:install` locally or the containerized `mise run web:install` path in CI, matching both `verify.yml` and `deploy.yml`.
- Keep `web/.npmrc` on `node-linker=hoisted` so Astro prerender can resolve native bindings and client entry files from an npm-compatible tree.
- Keep `astro check`, unit tests, browser tests, and the production build as separate evidence because none substitutes for another.
- The normal web CI path installs with aube, builds, then runs check and the unit and e2e tests, while the Pages workflow uploads `web/dist/` and deploys only outside pull requests.

## STABLE LOCAL DOMAIN (PORTLESS)

- `mise run web:dev:local` runs the Astro dev server through [portless](https://github.com/vercel-labs/portless) at `https://sf2-themes.test` instead of a raw port. Run `web:install` first so portless can invoke the `dev` script through the aube-managed tree.
- The project TLD is `.test` (portless's own recommendation), pinned via `PORTLESS_TLD=test` in the task itself rather than a one-time `portless proxy start --tld test`, so a clean machine gets `https://sf2-themes.test` with no imperative setup step. Deliberately not `.local`: portless's own docs warn it conflicts with mDNS/Bonjour and is the TLD its LAN mode already claims. The proxy is a persistent daemon shared by every portless app on the machine (it can even be installed at OS boot via `portless service install`), so if one is already running under a different TLD, it wins over `PORTLESS_TLD` - portless only warns, it doesn't override a live proxy's settings. Run `portless proxy stop` first (or `portless doctor` to check the running TLD) if the domain doesn't come up as `.test`.
- First run binds port 443 and trusts a local CA, which needs a one-time interactive sudo prompt in a real terminal (`portless doctor` reports status; `portless trust` re-runs the CA step alone if it was skipped).
- `ASTRO_DEV_BACKGROUND=1` is set in the task deliberately: Astro 7's `astro dev` auto-daemonizes when it detects an agentic environment (via `am-i-vibing`), which makes the wrapping process exit immediately and breaks portless's route registration (it tracks the app by that process's lifetime). The env var disables the auto-detection so the server stays in the foreground for both humans and agents. Reproduced and confirmed: without it, `portless list` shows the route deregistering the moment `astro dev` backgrounds itself, even though the dev server is still running.
- `portless clean` fully tears down state (proxy, CA trust, `/etc/hosts` entries) if you want to remove the local domain entirely.

## TEST SURFACES AND OWNED SERVERS

- `tests/unit/*.test.mjs` and `test/*.test.mjs` are the existing legacy Node tests for config, data, and import boundaries without a browser page.
- Write new unit tests in TypeScript rather than adding hand-written `.test.mjs` files, and extend the unit test command when the first TypeScript unit test arrives.
- `tests/e2e/*.spec.mjs` are the existing legacy `node:test` files that drive desktop Chromium through Stagehand v4 (`localBrowser`, deterministic `page.locator()` and DOM reads only; no `act()`, `extract()`, model, or Browserbase) against a production build served under `/sf2-themes/`.
- Write new e2e specs in TypeScript rather than adding hand-written `.spec.mjs` files, and extend the e2e runner's pattern when the first TypeScript spec arrives.
- Stagehand does not auto-wait and has no `expect()`; use the polling assertions and `click()` in `tests/e2e/support.mjs`, and add an explicit wait before any read that follows an action.
- `playwright-core` stays only to download Chromium (`playwright-core install chromium`, Linux arm64 included) and report its path; `CHROME_PATH` overrides it.
- Use `aube -C web run test:unit` or `test:e2e` for a focused layer, while `mise run web:test` runs both layers in sequence.
- `tests/e2e/run.mjs` builds and starts its own Astro preview on `E2E_PORT`, which defaults to `4321`, and local runs may reuse a server already listening there.
- The runner passes `--ignore-lock` to the preview so concurrent E2E runs on different `E2E_PORT` values can start independent preview servers instead of colliding on Astro's preview lockfile.
- For concurrent or manual E2E runs, select an unused `E2E_PORT` and confirm that any reused server belongs to this worktree.
- Let the runner close the preview it starts, and when starting a preview manually record its PID and port so cleanup stops only that owned process.

## GENERATED OUTPUTS

- Treat `node_modules/`, `.astro/`, and `dist/` as generated dependency, cache, or build output rather than source.
- Preserve traces and screenshots long enough to diagnose browser failures, then remove only artifacts created by the current run.

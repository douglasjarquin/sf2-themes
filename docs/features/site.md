# Static theme site

The Astro site is a single-page static catalog where visitors can preview all fighter themes, switch dark and light modes, deep-link a selection, copy install commands for supported applications, and reach accurate documentation and SEO metadata under the `/sf2-themes/` base.

## Sub-features

- `site.install` resolves web dependencies from `web/package.json` through `web/aube-lock.yaml`.
- `site.check` keeps `astro check` clean over `web/src/`.
- `site.build` emits the home page, 404 page, and retired-route stubs under the `/sf2-themes/` base in `web/dist`.
- `site.theme` switches the palette through the header select, dark and light buttons, the `t` key, and left and right arrows while persisting state to localStorage.
- `site.palette` opens with `⌘K` or `Ctrl+K`, filters by family, mode words, and boss aliases, applies a selection with Enter, shows an empty state, and restores focus on Escape.
- `site.deeplink` applies `?theme=` and `?mode=` state at boot before paint and lets those deep links override stored state.
- `site.preview` switches SampleBlock's seven panes with roving selection state and rewrites fighter names, file IDs, and palette presentation when the theme or mode changes.
- `site.install-steps` rewrites the persistent installer command and one `sf2 apply` command for the selected port across eight apps, covering every `sf2 apps` ID except Slack and including both `herdr` and `herdr-app`, copies the shown payload, and hides copy controls when clipboard support is unavailable.
- `site.nojs` keeps the home page useful as static HTML when client JavaScript is blocked.
- `site.seo` serves correct canonical, description, JSON-LD, robots, sitemap, llms.txt, license, documentation, price, app-count, and index.html canonicalization metadata, with the ports, hero app count, and shared description matching the CLI app list.
- `site.stubs` serves retired routes as noindex meta-refresh stubs targeting the right home anchors and leaves `/game/` absent.
- `site.favicon` links and serves the Ryu-derived favicon ICO declared as `16x16 32x32 48x48`, SVG, and Apple touch icon with correct media types on real pages while retired-route stubs omit icon links.
- `site.404` serves a branded noindexed 404 page without canonical, `og:url`, or JSON-LD and links known recovery routes.
- `site.responsive` keeps the 760px home column free of page-level horizontal overflow at desktop and 375px mobile widths.
- `site.visual` matches the v2 design across themes and modes at desktop and mobile widths.
- `site.deploy` deploys `web/dist` to GitHub Pages after a qualifying `main`-ref update.

## How to get to it (user POV)

- Open `https://douglasjarquin.github.io/sf2-themes/` in a browser.
- Choose a fighter in the header select, press the dark or light mode button, press `t`, or use the left and right arrow keys.
- Press `⌘K` or `Ctrl+K`, filter the palette, and choose a theme or mode.
- Open a URL with `?theme=<family>` or `?mode=<dark|light>`.
- Select an application in the ports section and copy the shown install or apply command.
- Visit a retired `/themes/`, `/themes/<id>/`, `/preview/`, `/palette/`, or `/install/` URL and follow its redirect stub.
- From a checkout, run `mise run web:dev:local` for development or build `web/dist` and preview the static package locally.

## Driving it with mise

Preconditions:

- Run from the repository root of the checkout under test.
- Install dependencies with `mise run web:install` or `mise run deps` before browser proof.
- Let the e2e runner provision its pinned Chromium and own the Astro preview process.
- Do not reuse or stop another worktree's preview server.

- **Dependency proof.** Install the web toolchain dependencies with `mise run web:install`; the command exits 0 from `web/package.json` and `web/aube-lock.yaml`.
- **Static analysis proof.** Run `mise run web:check`; the package `check` script regenerates-and-checks theme data and `astro check` exits 0.
- **Build proof.** Run `mise run web:build`; the package `build` script regenerates-and-checks theme data and emits the static package in `web/dist`.
- **Theme control proof.** Run `mise run web:test`; `web/tests/browse-themes.e2e.ts` passes its header, theme-selection, keyboard-stepping, and mode assertions, while `web/tests/preview.e2e.ts` passes its mode-button assertions.
- **Palette proof.** Run `mise run web:test`; `web/tests/browse-themes.e2e.ts` passes filtering, alias selection, empty-state, and focus-restoration assertions, and `web/tests/preview.e2e.ts` passes the in-palette mode-toggle assertion.
- **Deep-link proof.** Run `mise run web:test`; the `theme and mode persist through localStorage and deep links` test in `web/tests/browse-themes.e2e.ts` passes.
- **Preview proof.** Run `mise run web:test`; `web/tests/preview.e2e.ts` passes the seven-pane tab and roving-selection assertions, and `web/tests/browse-themes.e2e.ts` passes the fighter name and file-ID rewrite assertions.
- **Install-step proof.** Run `mise run web:test`; `web/tests/install.e2e.ts` passes port selection, Herdr desktop selection, copy-payload, and clipboard-unavailable assertions.
- **No-JavaScript proof.** Run `mise run web:test`; `web/tests/install.e2e.ts` passes the `script-src 'none'` home-page assertions.
- **SEO proof.** Run `mise run web:test`; `web/tests/unit/seo.test.mjs` passes the metadata, robots, sitemap, llms.txt, JSON-LD, install-command, and app-list assertions, while `web/tests/home.e2e.ts` passes the served metadata and link assertions.
- **Retired-route proof.** Run `mise run web:test`; `web/tests/browse-themes.e2e.ts`, `web/tests/preview.e2e.ts`, `web/tests/install.e2e.ts`, and `web/tests/home.e2e.ts` pass the noindex meta-refresh and removed-game assertions.
- **Favicon proof.** Run `mise run web:test`; the raw-HTML favicon test in `web/tests/home.e2e.ts` passes, and run `go test -count=1 ./internal/devtools/...` so the favicon generation tests pass.
- **404 proof.** Run `mise run web:test`; `web/tests/home.e2e.ts` passes the branded, linked, noindexed 404 assertions.
- **Responsive proof.** Run `mise run web:test`; `web/tests/preview.e2e.ts` passes the no-horizontal-overflow assertions at desktop and 375px widths.
- **Visual proof.** Build with `mise run web:build`, serve the package with `aube -C web run preview`, and compare desktop and mobile pages against `DESIGN.md`; the reviewer confirms theme, mode, spacing, and responsive appearance.
- **Deployment proof.** After a qualifying `main`-ref update, inspect `.github/workflows/deploy.yml` and the Pages deployment; `https://douglasjarquin.github.io/sf2-themes/` serves the new static package.
- **Aggregate proof.** Run `mise run verify`; install, check, build, unit tests, and browser tests all pass in sequence.

## Gotchas

- Automated e2e runs in desktop Chromium only; WebKit, Firefox, real mobile devices, and visual design judgment remain manual.
- The e2e suite proves behavior against a production Astro preview, not the dev server.
- `web/dist` is generated output, so do not edit it as source or treat its existence alone as proof of behavior.
- The retired-route tests assert redirect HTML and status behavior in the static package; production edge behavior still belongs to deployment proof.
- The arcade cabinet is deleted, and the removed `/game/` route is expected to return 404.

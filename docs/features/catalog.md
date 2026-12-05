# Theme catalog and generated data

The 36-entry TOML catalog under `themes/` is the single source of truth for every palette, and maintainers validate it, reject malformed input before publication, and regenerate the web payload and preview assets that present it to users.

## Sub-features

- `catalog.validate` validates every catalog entry against the schema and semantic rules.
- `catalog.freshness` keeps the committed `web/src/data/generated-theme-data.json` byte-identical to fresh output generated from `themes/`.
- `catalog.shape` exposes 18 families with dark and light variants, aliases, and the flattened token set consumed by the site's boot script.
- `catalog.rejects` rejects malformed TOML, missing fields, unknown keys, missing canonical fields, and invalid canonical colors before they can reach the site.
- `catalog.previews` keeps the generated `docs/previews/` SVG and PNG assets aligned with the current catalog.

## How to get to it (user POV)

- Author or review a `themes/*.toml` file according to `docs/theme-guidelines.md`.
- Run `sf2 validate --all` from an installed binary, or `mise run validate-catalog` from a checkout.
- Regenerate the site payload with `mise run generate-web-theme-data` or `aube -C web run themes:generate`.
- See the catalog through `sf2 themes`, `sf2 show <theme>`, or the static site's theme picker.

## Driving it with mise

Preconditions:

- Run from the repository root of the checkout under test.
- Install dependencies with `mise run deps` before the first web proof.
- Do not hand-edit `web/src/data/generated-theme-data.json` or `docs/previews/` while verifying them.

- **Catalog validation.** Validate every entry by running `mise run validate-catalog`; exit code 0 means the catalog passes schema and semantic validation.
- **Catalog unit proof.** Exercise the model, TOML parser, validator, and loader by running `go test -count=1 ./internal/catalog/...`; all package tests pass.
- **Generated-data freshness.** Run `mise run web:test`; `web/test/theme-data.test.mjs` regenerates the browser artifact and passes only when the committed JSON byte-matches canonical output.
- **Site payload shape.** Run `mise run web:test`; `web/test/theme-data.test.mjs` proves the exported cards, aliases, designer fields, and token shape, while `web/tests/browse-themes.e2e.ts` proves the runtime picker consumes the payload and `web/tests/install.e2e.ts` proves the home preview renders it.
- **Rejection cases.** Run `mise run web:test`; the rejection cases in `web/test/theme-data.test.mjs` pass for malformed TOML, missing schema or canonical fields, unknown keys, and invalid canonical colors.
- **Preview regeneration.** Regenerate preview assets with `mise run generate-previews` and inspect `git diff -- docs/previews`; any diff is the exact generated artifact change to review.
- **Aggregate proof.** Run `mise run verify`; the catalog validation, Go tests, web unit tests, build, and browser tests all pass in one run.

## Gotchas

- The catalog is data, so visual contrast and family cohesion still require human judgment against `docs/theme-guidelines.md`.
- `docs/previews/` is generated output, and only a person can confirm that a theme change intentionally regenerated it.
- A successful schema validation does not prove that the generated web payload is fresh; use the freshness proof separately.
- Do not treat `web/src/data/generated-theme-data.json` as an authored source; change `themes/` and regenerate it.

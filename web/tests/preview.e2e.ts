import assert from "node:assert/strict";
import { test } from "@e2e-dev/web";
import {
  by,
  click,
  eventually,
  expectAttr,
  expectCSS,
  expectHidden,
  expectText,
  expectURLContains,
  expectVisible,
  noOverflow,
} from "./support";

const PALETTE = '[role="dialog"][aria-label="Theme palette"]';
const PALETTE_TRIGGER = 'button[aria-label="Open theme palette"]';

test("SampleBlock tabs switch panes with roving selection state", async ({ app, browser }) => {
  await app.open();

  await expectAttr(browser, "[data-tab]", "aria-selected", "true");
  await expectVisible(browser, '[data-pane="shell"]');
  await expectHidden(browser, '[data-pane="nvim"]');

  await click(browser, '[data-tab="ansi"]');
  await expectVisible(browser, '[data-pane="ansi"]');
  await expectHidden(browser, '[data-pane="shell"]');
  await expectAttr(browser, '[data-tab="ansi"]', "aria-selected", "true");
  await expectAttr(browser, "[data-tab]", "aria-selected", "false");
});

test("mode buttons switch the palette and update aria-pressed", async ({ app, browser }) => {
  await app.open();

  await click(browser, '[data-site-mode="light"]');
  await expectAttr(browser, '[data-site-mode="light"]', "aria-pressed", "true");
  await expectAttr(browser, '[data-site-mode="dark"]', "aria-pressed", "false");
  await expectAttr(browser, "html", "data-mode", "light");
  await expectCSS(browser, "html", "color-scheme", "light");
  await expectText(browser, "#preview [data-t='fileId']", "sf2-ryu-light");
  await expectURLContains(browser, "mode=light");
});

test("the palette mode toggle switches without leaving the overlay", async ({ app, browser }) => {
  await app.open();

  await click(browser, PALETTE_TRIGGER);
  await expectVisible(browser, by('[role="option"]', /Switch to light mode/));
  await click(browser, '[role="option"][data-mode-toggle]');

  await expectHidden(browser, PALETTE);
  await expectAttr(browser, "html", "data-mode", "light");
  await expectAttr(browser, '[data-site-mode="light"]', "aria-pressed", "true");
});

test("the home column reflows without horizontal overflow", async ({ app, browser }) => {
  await browser.setViewport({ width: 1280, height: 900 });
  await app.open();
  await eventually(() => browser.evaluate(noOverflow), (value) => assert.equal(value, true));

  await browser.setViewport({ width: 375, height: 844 });
  await eventually(() => browser.evaluate(noOverflow), (value) => assert.equal(value, true));
});

test("the retired preview routes are noindex meta-refresh stubs pointing at the live preview", async ({ app, request }) => {
  for (const path of ["/preview/", "/palette/"] as const) {
    const response = await request.get(`${app.baseUrl}${path}`);
    const html = await response.text();

    assert.equal(response.status, 200);
    assert.ok(html.includes('content="noindex"'));
    assert.ok(html.includes("url=/sf2-themes/#preview"));
    assert.ok(html.includes('<link rel="canonical" href="https://douglasjarquin.github.io/sf2-themes/#preview"'));
  }
});

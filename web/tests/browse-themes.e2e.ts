import assert from "node:assert/strict";
import { test } from "@e2e-dev/web";
import {
  by,
  click,
  expectAttr,
  expectContainsText,
  expectCount,
  expectFocused,
  expectHidden,
  expectInViewport,
  expectText,
  expectURLContains,
  expectValue,
  expectVisible,
} from "./support";

const PRIMARY = 'nav[aria-label="Primary"] a';
const PALETTE = '[role="dialog"][aria-label="Theme palette"]';
const PALETTE_TRIGGER = 'button[aria-label="Open theme palette"]';
const PALETTE_ITEMS = by("[data-palette-item]", undefined, { visible: true });
const APPLY_CMD = by("[data-step] [data-step-cmd]", undefined, { index: 1 });

test("the header exposes brand, anchors, fighter select, modes, and the palette trigger", async ({ app, browser }) => {
  await app.open();

  await expectText(browser, ".site-brand", "sf2-themes");
  await expectAttr(browser, by(PRIMARY, "install"), "href", "/sf2-themes/#install");
  await expectAttr(browser, by(PRIMARY, "ports"), "href", "/sf2-themes/#ports");
  await expectAttr(browser, by(PRIMARY, /github/), "href", "https://github.com/douglasjarquin/sf2-themes");
  await expectValue(browser, "[data-site-select]", "ryu");
  await expectCount(browser, "[data-site-select] option", 18);
  await expectAttr(browser, '[data-site-mode="dark"]', "aria-pressed", "true");
  await expectAttr(browser, PALETTE_TRIGGER, "aria-expanded", "false");
});

test("theme selection rewrites the preview and install steps", async ({ app, browser }) => {
  await app.open();

  await browser.locator("[data-site-select]").selectOption({ value: "ken" });
  await expectText(browser, "#preview [data-t='displayName']", "Ken");
  await expectText(browser, "#preview [data-t='fileId']", "sf2-ken");
  await expectText(browser, APPLY_CMD, "sf2 apply wezterm --theme ken");
  await expectURLContains(browser, "theme=ken");
});

test("theme and mode persist through localStorage and deep links", async ({ app, browser }) => {
  await app.open("./?theme=guile&mode=light");

  await expectAttr(browser, "html", "data-theme", "guile");
  await expectAttr(browser, "html", "data-mode", "light");
  await expectValue(browser, "[data-site-select]", "guile");
  await expectText(browser, "#preview [data-t='displayName']", "Guile Light");

  await browser.locator("[data-site-select]").selectOption({ value: "ken" });
  await expectAttr(browser, "html", "data-theme", "ken");
  await app.open();
  await expectAttr(browser, "html", "data-theme", "ken");
  await expectAttr(browser, "html", "data-mode", "light");
});

test("arrow keys step fighters and t toggles the mode", async ({ app, browser }) => {
  await app.open("./?theme=ryu&mode=dark");

  await browser.keyboard.press("ArrowRight");
  await expectAttr(browser, "html", "data-theme", "sagat");
  await browser.keyboard.press("ArrowLeft");
  await expectAttr(browser, "html", "data-theme", "ryu");

  await browser.keyboard.press("t");
  await expectAttr(browser, "html", "data-mode", "light");
});

test("the command palette filters, applies selections, and restores focus", async ({ app, browser }) => {
  await app.open();

  await browser.keyboard.press("Control+k");
  await expectVisible(browser, PALETTE);
  await expectFocused(browser, "[data-palette-input]");
  await expectCount(browser, PALETTE_ITEMS, 37);

  await browser.locator("[data-palette-input]").fill("boxer");
  await expectCount(browser, PALETTE_ITEMS, 2);
  await browser.keyboard.press("Enter");
  await expectHidden(browser, PALETTE);
  await expectAttr(browser, "html", "data-theme", "balrog");
  await expectURLContains(browser, "theme=balrog");
});

test("the palette filters by mode words and shows an empty state", async ({ app, browser }) => {
  await app.open();

  await click(browser, PALETTE_TRIGGER);
  await browser.locator("[data-palette-input]").fill("claw light");
  await expectCount(browser, PALETTE_ITEMS, 1);
  await expectContainsText(browser, PALETTE_ITEMS, "Vega Light");

  await browser.locator("[data-palette-input]").fill("dan hibiki");
  await expectVisible(browser, "[data-palette-empty]");
  await expectCount(browser, PALETTE_ITEMS, 0);

  await browser.keyboard.press("Escape");
  await expectHidden(browser, PALETTE);
  await expectFocused(browser, PALETTE_TRIGGER);
});

test("the skip link reaches main content and the footer links externally", async ({ app, browser }) => {
  await app.open();

  const skip = by("a", "Skip to main content");
  await browser.keyboard.press("Tab");
  await expectFocused(browser, skip);
  await browser.keyboard.press("Enter");
  await expectInViewport(browser, "#main-content");

  await expectContainsText(browser, "footer", "Not affiliated with or endorsed by Capcom");
  await expectAttr(browser, by("footer a", /github/i), "href", "https://github.com/douglasjarquin/sf2-themes");
});

test("the retired theme routes are noindex meta-refresh stubs pointing home", async ({ app, request }) => {
  for (const [path, target] of [
    ["/themes/", "/sf2-themes/#preview"],
    ["/themes/ryu/", "/sf2-themes/?theme=ryu"],
  ] as const) {
    const response = await request.get(`${app.baseUrl}${path}`);
    const html = await response.text();

    assert.equal(response.status, 200);
    assert.ok(html.includes('content="noindex"'));
    assert.ok(html.includes(`url=${target}`));
    assert.ok(html.includes(`<link rel="canonical" href="https://douglasjarquin.github.io${target}"`));
  }
});

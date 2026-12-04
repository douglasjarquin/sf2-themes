import assert from "node:assert/strict";
import { test } from "@e2e-dev/web";
import {
  by,
  click,
  eventually,
  expectAttr,
  expectContainsText,
  expectCount,
  expectLacksText,
  expectText,
  expectVisible,
} from "./support";

const INSTALL_COMMAND =
  "curl -fsSL https://github.com/douglasjarquin/sf2-themes/releases/latest/download/install.sh | sh";
const H1 = by("h1", "Fight for your terminal.");
const APPLY_CMD = by("[data-step] [data-step-cmd]", undefined, { index: 1 });

const copied = (browser: import("@e2e-dev/web").Browser) =>
  browser.evaluate(() => (window as typeof window & { __copied?: string }).__copied ?? null);

test("home renders the hero, live preview, install steps, and ports", async ({ app, browser }) => {
  await app.open();

  await expectVisible(browser, H1);
  await expectContainsText(browser, ".meta", "36 themes · 8 apps plus Slack");
  await expectContainsText(browser, ".meta", "one binary for macOS and Linux");
  await expectContainsText(browser, ".meta", "free and open source (MIT)");
  await expectLacksText(browser, ".meta", /python|\buv\b/i);

  await expectText(browser, "#preview [data-t='fileId']", "sf2-ryu");
  await expectCount(browser, "[data-pane]", 7);
  await expectCount(browser, "[data-tab]", 7);

  await expectCount(browser, "[data-step]", 2);
  await expectText(browser, "[data-step-cmd]", INSTALL_COMMAND);
  await expectLacksText(browser, "#install", /python|\buv\b|uvx/i);
  await expectCount(browser, "[data-port-id]", 8);
  await expectCount(browser, ".port-row", 8);
  await expectText(browser, '[data-port-id="herdr-app"]', "herdr-app");
  await expectContainsText(browser, by(".port-row", /herdr-app/), "~/.config/herdr-app/themes/");
  await expectContainsText(browser, ".lede", "Herdr (terminal and desktop app)");
});

test("port selection rewrites the install steps", async ({ app, browser }) => {
  await app.open();

  await click(browser, '[data-port-id="nvim"]');
  await expectAttr(browser, '[data-port-id="nvim"]', "aria-pressed", "true");
  await expectAttr(browser, '[data-port-id="wezterm"]', "aria-pressed", "false");
  await expectText(browser, APPLY_CMD, "sf2 apply nvim --theme ryu");
  await expectContainsText(browser, "[data-port-note-out]", "The loader applies your pick every time Neovim starts.");
});

test("the herdr-app port rewrites the install steps for the Herdr desktop app", async ({ app, browser }) => {
  await app.open();

  await click(browser, '[data-port-id="herdr-app"]');
  await expectAttr(browser, '[data-port-id="herdr-app"]', "aria-pressed", "true");
  await expectAttr(browser, '[data-port-id="herdr"]', "aria-pressed", "false");
  await expectText(browser, APPLY_CMD, "sf2 apply herdr-app --theme ryu");
  await expectText(browser, by("[data-step] [data-step-label]", undefined, { index: 1 }), "Apply Ryu to Herdr desktop app. K.O.");
  await expectContainsText(browser, "[data-port-note-out]", "Settings apply live.");
});

test("step copy buttons send the install and apply payloads", async ({ app, browser }) => {
  await browser.addInitScript(() => {
    Object.defineProperty(navigator, "clipboard", {
      configurable: true,
      value: {
        writeText: async (value: string) => {
          (window as typeof window & { __copied?: string }).__copied = value;
        },
      },
    });
  });
  await app.open();

  await click(browser, "[data-step-copy]");
  await expectText(browser, "[data-step-copy]", "copied");
  await eventually(() => copied(browser), (value) => assert.equal(value, INSTALL_COMMAND));

  await click(browser, "[data-step] [data-step-copy]", 1);
  await eventually(() => copied(browser), (value) => assert.equal(value, "sf2 apply wezterm --theme ryu"));

  await click(browser, '[data-port-id="nvim"]');
  await click(browser, "[data-step] [data-step-copy]", 1);
  await eventually(() => copied(browser), (value) => assert.equal(value, "sf2 apply nvim --theme ryu"));
});

test("copy buttons are hidden when the clipboard API is unavailable", async ({ app, browser }) => {
  await browser.addInitScript(() => {
    Object.defineProperty(navigator, "clipboard", { configurable: true, value: undefined });
  });
  await app.open();

  await expectCount(browser, "[data-step-copy]", 2);
  await expectCount(browser, by("[data-step-copy]", undefined, { visible: true }), 0);
});

test("the home page remains useful without client JavaScript", async ({ app, browser }) => {
  await browser.route("**/*", async (route) => {
    const upstream = await route.fetch();
    const headers: Record<string, string> = { ...upstream.headers };
    delete headers["content-encoding"];
    delete headers["content-length"];
    headers["content-security-policy"] = "script-src 'none'";
    await route.fulfill({ status: upstream.status, headers, body: await upstream.body() });
  });
  await app.open("./?theme=ken");

  await expectAttr(browser, "html", "data-theme", "ryu");
  await expectVisible(browser, H1);
  await expectText(browser, "[data-step-cmd]", INSTALL_COMMAND);
  await expectAttr(browser, ".step__cmd code", "class", "language-sh");
  await expectContainsText(browser, ".meta", "free and open source (MIT)");
  await expectAttr(browser, by("footer a", /docs/), "href", "https://github.com/douglasjarquin/sf2-themes/tree/main/docs/sf2-themes");
  await expectCount(browser, ".port-row", 8);
  await expectVisible(browser, '[data-pane="shell"]');
});

test("the retired install route is a noindex meta-refresh stub pointing at install instructions", async ({ app, request }) => {
  const response = await request.get(`${app.baseUrl}/install/`);
  const html = await response.text();

  assert.equal(response.status, 200);
  assert.ok(html.includes('content="noindex"'));
  assert.ok(html.includes("url=/sf2-themes/#install"));
  assert.ok(html.includes('<link rel="canonical" href="https://douglasjarquin.github.io/sf2-themes/#install"'));
});

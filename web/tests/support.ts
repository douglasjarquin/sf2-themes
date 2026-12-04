import assert from "node:assert/strict";
import type { Browser } from "@e2e-dev/web";

const TIMEOUT = 5000;

export type Target = string | { css: string; name?: string | RegExp; index?: number; visible?: boolean };

export const by = (css: string, name?: string | RegExp, options: { index?: number; visible?: boolean } = {}) => ({
  css,
  ...(name === undefined ? {} : { name }),
  ...options,
});

const serialize = (target: Target) => {
  const value = typeof target === "string" ? { css: target } : target;
  const pattern =
    value.name instanceof RegExp
      ? { source: value.name.source, flags: value.name.flags }
      : value.name === undefined
        ? null
        : { text: value.name };
  return { css: value.css, pattern, index: value.index ?? 0, visible: value.visible ?? false };
};

function inspect([{ css, pattern, index, visible }, kind, arg]: [
  { css: string; pattern: { source: string; flags: string } | { text: string } | null; index: number; visible: boolean },
  string,
  string | null,
]): string | number | boolean | null {
  const normalize = (value: string) => value.replace(/\s+/g, " ").trim();
  const accessibleName = (el: Element) => {
    const label = el.getAttribute("aria-label");
    if (label !== null) return normalize(label);
    const copy = el.cloneNode(true) as Element;
    copy.querySelectorAll("[aria-hidden='true']").forEach((hidden) => hidden.remove());
    return normalize(copy.textContent ?? "");
  };
  const shown = (el: Element) => {
    const box = el.getBoundingClientRect();
    return el.checkVisibility({ visibilityProperty: true }) && box.width > 0 && box.height > 0;
  };
  let found = [...document.querySelectorAll(css)];
  if (pattern) {
    found = found.filter((el) => {
      const value = accessibleName(el);
      return "text" in pattern
        ? value.toLowerCase().includes(pattern.text.toLowerCase())
        : new RegExp(pattern.source, pattern.flags).test(value);
    });
  }
  if (visible) found = found.filter(shown);
  const el = found[index];
  switch (kind) {
    case "count":
      return found.length;
    case "text":
      return el ? normalize(el.textContent ?? "") : null;
    case "attr":
      return el ? el.getAttribute(arg ?? "") : null;
    case "value":
      return el ? (el as HTMLInputElement).value : null;
    case "css":
      return el ? getComputedStyle(el).getPropertyValue(arg ?? "") : null;
    case "visible":
      return Boolean(el) && shown(el);
    case "focused":
      return Boolean(el) && el === document.activeElement;
    case "inViewport": {
      if (!el) return false;
      const box = el.getBoundingClientRect();
      return box.bottom > 0 && box.right > 0 && box.top < innerHeight && box.left < innerWidth;
    }
  }
  throw new Error(`unknown read ${kind}`);
}

export const read = (browser: Browser, target: Target, kind: string, arg: string | null = null) =>
  browser.evaluate(inspect, [serialize(target), kind, arg]);

export async function eventually<T>(readValue: () => Promise<T>, check: (value: T) => void) {
  const deadline = Date.now() + TIMEOUT;
  for (;;) {
    try {
      check(await readValue());
      return;
    } catch (error) {
      if (Date.now() > deadline) throw error;
    }
    await new Promise((resolve) => setTimeout(resolve, 50));
  }
}

const expectRead = (browser: Browser, target: Target, kind: string, arg: string | null, check: (value: unknown) => void) =>
  eventually(() => read(browser, target, kind, arg), check);

export const expectText = (browser: Browser, target: Target, want: string) =>
  expectRead(browser, target, "text", null, (value) => assert.equal(value, want));
export const expectContainsText = (browser: Browser, target: Target, want: string | RegExp) =>
  expectRead(browser, target, "text", null, (value) =>
    want instanceof RegExp
      ? assert.match(String(value ?? ""), want)
      : assert.ok(typeof value === "string" && value.includes(want), `${JSON.stringify(value)} lacks ${JSON.stringify(want)}`),
  );
export const expectLacksText = (browser: Browser, target: Target, unwanted: RegExp) =>
  expectRead(browser, target, "text", null, (value) => {
    assert.notEqual(value, null, "element not found");
    assert.doesNotMatch(String(value), unwanted);
  });
export const expectAttr = (browser: Browser, target: Target, name: string, want: string | null) =>
  expectRead(browser, target, "attr", name, (value) => assert.equal(value, want));
export const expectValue = (browser: Browser, target: Target, want: string) =>
  expectRead(browser, target, "value", null, (value) => assert.equal(value, want));
export const expectCSS = (browser: Browser, target: Target, property: string, want: string) =>
  expectRead(browser, target, "css", property, (value) => assert.equal(value, want));
export const expectCount = (browser: Browser, target: Target, want: number) =>
  expectRead(browser, target, "count", null, (value) => assert.equal(value, want));
export const expectVisible = (browser: Browser, target: Target) =>
  expectRead(browser, target, "visible", null, (value) => assert.equal(value, true));
export const expectHidden = (browser: Browser, target: Target) =>
  expectRead(browser, target, "visible", null, (value) => assert.equal(value, false));
export const expectFocused = (browser: Browser, target: Target) =>
  expectRead(browser, target, "focused", null, (value) => assert.equal(value, true));
export const expectInViewport = (browser: Browser, target: Target) =>
  expectRead(browser, target, "inViewport", null, (value) => assert.equal(value, true));

export async function click(browser: Browser, selector: string, index = 0) {
  await expectVisible(browser, by(selector, undefined, { index }));
  await browser.locator(selector).nth(index).click();
}

export const expectURLContains = async (browser: Browser, want: string) =>
  eventually(() => browser.url(), (value) => assert.ok(value.includes(want), `${value} lacks ${want}`));

export const noOverflow = () => document.documentElement.scrollWidth <= document.documentElement.clientWidth + 1;

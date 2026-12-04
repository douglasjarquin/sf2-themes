import assert from "node:assert/strict";
import { test } from "@e2e-dev/web";
import { expect } from "e2e";
import { by, expectAttr, expectContainsText, expectCount } from "./support";

const origin = "https://douglasjarquin.github.io";
const title = "Street Fighter II terminal themes | sf2-themes";
const description =
  "Street Fighter II color themes for WezTerm, Herdr (terminal and desktop app), Neovim, Codex, Starship, Lazygit, and Claude Code.";

test("the static package serves its foundation document", async ({ app, browser }) => {
  await app.open();
  await expect(browser).toHaveTitle(title);
});

test("the home page carries a self-canonical, description, and JSON-LD", async ({ app, browser }) => {
  await app.open();

  await expectAttr(browser, 'meta[name="description"]', "content", description);
  await expectAttr(browser, 'link[rel="canonical"]', "href", `${origin}/sf2-themes/`);
  await expectAttr(browser, 'meta[property="og:title"]', "content", title);
  await expectAttr(browser, 'meta[property="og:description"]', "content", description);
  await expectAttr(browser, 'meta[property="og:url"]', "content", `${origin}/sf2-themes/`);
  await expectAttr(browser, 'meta[name="twitter:card"]', "content", "summary");
  await expectAttr(browser, 'meta[name="twitter:description"]', "content", description);

  const jsonLdText = await browser.locator('script[type="application/ld+json"]').textContent();
  const jsonLd = JSON.parse(jsonLdText ?? "");
  assert.deepEqual(jsonLd["@graph"].map((node: { "@type": string }) => node["@type"]), ["WebSite", "SoftwareApplication"]);
  assert.doesNotMatch(JSON.stringify(jsonLd), /aggregateRating|"offers"|ratingValue/);
  const software = jsonLd["@graph"].find((node: { "@type": string }) => node["@type"] === "SoftwareApplication");
  for (const node of jsonLd["@graph"]) assert.equal(node.description, description);
  assert.equal(software.operatingSystem, "Linux, macOS");
  assert.equal(software.downloadUrl, "https://github.com/douglasjarquin/sf2-themes/releases/latest");
  assert.equal(software.codeRepository, "https://github.com/douglasjarquin/sf2-themes");
});

test("the raw home HTML links the favicons under the project base", async ({ app, request }) => {
  const html = await (await request.get(`${app.baseUrl}/`)).text();
  assert.ok(html.includes('<link rel="icon" href="/sf2-themes/favicon.ico" sizes="16x16 32x32 48x48">'));
  assert.ok(html.includes('<link rel="icon" href="/sf2-themes/favicon.svg" type="image/svg+xml">'));
  assert.ok(html.includes('<link rel="apple-touch-icon" href="/sf2-themes/apple-touch-icon.png">'));

  const notFound = await (await request.get(`${app.baseUrl}/404.html`)).text();
  assert.ok(notFound.includes('<link rel="icon" href="/sf2-themes/favicon.ico" sizes="16x16 32x32 48x48">'), "the 404 page links the favicon");

  for (const [path, types] of [
    ["/favicon.ico", ["image/x-icon", "image/vnd.microsoft.icon"]],
    ["/favicon.svg", ["image/svg+xml"]],
    ["/apple-touch-icon.png", ["image/png"]],
  ] as const) {
    const response = await request.get(`${app.baseUrl}${path}`);
    assert.equal(response.status, 200, `${path} resolves`);
    const type = response.headers["content-type"]?.split(";")[0].trim();
    assert.ok((types as readonly string[]).includes(type ?? ""), `${path} is served as ${type}, want one of ${types.join(", ")}`);
  }
});

test("the raw home HTML links docs, license, llms.txt, and the sitemap", async ({ app, request }) => {
  const response = await request.get(`${app.baseUrl}/`);
  const html = await response.text();

  assert.equal(response.status, 200);
  assert.ok(html.includes('<link rel="alternate" type="text/plain" title="llms.txt" href="/sf2-themes/llms.txt">'));
  assert.ok(html.includes(`<link rel="sitemap" type="application/xml" href="${origin}/sf2-themes/sitemap.xml">`));
  assert.ok(html.includes('<link rel="license" href="https://github.com/douglasjarquin/sf2-themes/blob/main/LICENSE">'));
  assert.ok(html.includes('href="https://github.com/douglasjarquin/sf2-themes/tree/main/docs/sf2-themes"'));
  assert.ok(html.includes('<a href="/sf2-themes/llms.txt">llms.txt</a>'));
  assert.match(html, /free and open source \(MIT\)/);
  assert.match(html, /<code class="language-sh"[\s>]/);

  for (const path of ["/llms.txt", "/sitemap.xml"]) {
    assert.equal((await request.get(`${app.baseUrl}${path}`)).status, 200, `${path} resolves`);
  }
});

test("the footer links docs, license, and llms.txt", async ({ app, browser }) => {
  await app.open();
  await expectAttr(browser, by("footer a", /docs/), "href", "https://github.com/douglasjarquin/sf2-themes/tree/main/docs/sf2-themes");
  await expectAttr(browser, by("footer a", /mit license/), "href", "https://github.com/douglasjarquin/sf2-themes/blob/main/LICENSE");
  await expectAttr(browser, by("footer a", "llms.txt"), "href", "/sf2-themes/llms.txt");
});

test("robots.txt allows the project path and names the sitemap", async ({ app, request }) => {
  const response = await request.get(`${app.baseUrl}/robots.txt`);
  assert.equal(response.status, 200);
  assert.equal(
    await response.text(),
    "User-agent: *\nAllow: /sf2-themes/\n\nSitemap: https://douglasjarquin.github.io/sf2-themes/sitemap.xml\n",
  );
});

test("llms.txt summarizes the CLI, catalog, live site, and repository", async ({ app, request }) => {
  const response = await request.get(`${app.baseUrl}/llms.txt`);
  const body = await response.text();

  assert.equal(response.status, 200);
  assert.ok(body.includes("sf2-themes is a single-binary CLI named `sf2-themes`"));
  assert.ok(body.includes("curl -fsSL https://github.com/douglasjarquin/sf2-themes/releases/latest/download/install.sh | sh"));
  assert.ok(!body.includes("uvx"));
  assert.ok(body.includes("36-theme TOML catalog"));
  assert.ok(body.includes("Live site: https://douglasjarquin.github.io/sf2-themes/"));
  assert.ok(body.includes("Repository: https://github.com/douglasjarquin/sf2-themes"));
  assert.ok(!body.includes("game"));
  assert.ok(body.includes("## Pricing\n\nFree and open source under the MIT License."));
  assert.ok(body.includes("## Docs\n"));
  assert.ok(body.includes("```sh\nsf2 apps\nsf2 apply wezterm --theme ryu\n"));
});

test("sitemap.xml lists only the home route", async ({ app, request }) => {
  const response = await request.get(`${app.baseUrl}/sitemap.xml`);
  const body = await response.text();
  const locations = [...body.matchAll(/<loc>([^<]+)<\/loc>/g)].map((match) => match[1]);

  assert.equal(response.status, 200);
  assert.deepEqual(locations, ["https://douglasjarquin.github.io/sf2-themes/"]);
});

test("index.html duplicates canonicalise to the trailing-slash home URL", async ({ app, browser }) => {
  await app.open("index.html");
  await expectAttr(browser, 'link[rel="canonical"]', "href", `${origin}/sf2-themes/`);
  await expectAttr(browser, 'meta[property="og:url"]', "content", `${origin}/sf2-themes/`);
});

test("the project 404 page is branded, linked, and noindexed", async ({ app, browser, request }) => {
  const missing = await request.get(`${app.baseUrl}/this-path-is-not-a-route/`);
  assert.equal(missing.status, 404);

  await app.open("404.html");
  await expect(browser).toHaveTitle("Page not found | sf2-themes");
  await expectAttr(browser, 'meta[name="robots"]', "content", "noindex");
  await expectCount(browser, 'script[type="application/ld+json"]', 0);
  await expectCount(browser, 'link[rel="canonical"]', 0);
  await expectCount(browser, 'meta[property="og:url"]', 0);
  await expectContainsText(browser, '[data-testid="project-404"]', "This URL is not a page in sf2-themes.");
  await expectContainsText(browser, "h1", "Round over.");

  const recovery = 'nav[aria-label="Known routes"] a';
  await expectAttr(browser, by(recovery, /home/), "href", "/sf2-themes/");
  await expectAttr(browser, by(recovery, /install/), "href", "/sf2-themes/#install");
  await expectAttr(browser, by(recovery, /ports/), "href", "/sf2-themes/#ports");
  await expectAttr(browser, by(recovery, /github repository/), "href", "https://github.com/douglasjarquin/sf2-themes");
});

test("the removed game route is absent from the static package", async ({ app, request }) => {
  assert.equal((await request.get(`${app.baseUrl}/game/`)).status, 404);
});

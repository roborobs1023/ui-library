import { test, expect, chromium } from "@playwright/test";
import assert from "node:assert/strict";
import { execFileSync, spawn } from "node:child_process";
import { mkdtempSync, readFileSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const repoRoot = resolve(dirname(fileURLToPath(import.meta.url)), "../..");
const htmxSource = readFileSync(resolve(repoRoot, "tests/browser/fixture/htmx.min.js"));
const axeSource = readFileSync(resolve(repoRoot, "tests/browser/node_modules/axe-core/axe.min.js"), "utf8");
const WCAG_TAGS = ["wcag2a", "wcag2aa", "wcag21a", "wcag21aa", "wcag22aa"];
const demoHTMXURL = "https://cdn.jsdelivr.net/npm/htmx.org@4.0.0/dist/htmx.min.js";
const demoAlpineURL = "https://cdn.jsdelivr.net/npm/alpinejs@3.17.5/dist/cdn.min.js";

let browser;
let fixture;
let demo;
let baseURL;
let demoURL;
let tempDir;

async function startServer(name, pkg, args, pattern) {
  const binaryName = process.platform === "win32" ? `${name}.exe` : name;
  const binary = join(tempDir, binaryName);
  execFileSync("go", ["build", "-buildvcs=false", "-o", binary, pkg], {
    cwd: repoRoot,
    stdio: "inherit",
  });

  const child = spawn(binary, args, { cwd: repoRoot, stdio: ["ignore", "pipe", "pipe"] });
  const url = await new Promise((resolveURL, reject) => {
    let output = "";
    const timer = setTimeout(
      () => reject(new Error(`${name} server did not start:\n${output}`)),
      20_000,
    );
    const onData = (chunk) => {
      output += chunk.toString();
      const match = output.match(pattern);
      if (!match) return;
      clearTimeout(timer);
      resolveURL(match[1]);
    };
    child.stdout.on("data", onData);
    child.stderr.on("data", onData);
    child.once("error", (error) => {
      clearTimeout(timer);
      reject(error);
    });
    child.once("exit", (code) => {
      clearTimeout(timer);
      reject(new Error(`${name} server exited early with code ${code}:\n${output}`));
    });
  });
  return { child, url };
}

async function stopServer(server) {
  const child = server?.child;
  if (!child || child.exitCode !== null || child.signalCode !== null) return;
  await new Promise((resolveExit) => {
    child.once("exit", resolveExit);
    child.kill();
  });
}

test.beforeAll(async () => {
  tempDir = mkdtempSync(join(tmpdir(), "ui-library-browser-"));
  fixture = await startServer(
    "fixture",
    "./tests/browser/fixture",
    [],
    /LISTENING (http:\/\/[^\s]+)/,
  );
  baseURL = fixture.url;
  demo = await startServer(
    "demo",
    "./cmd/demo",
    ["-addr", "127.0.0.1:0"],
    /listening on (http:\/\/[^\s]+)/,
  );
  demoURL = demo.url;

  const launchOptions = { headless: true };
  if (process.env.PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH) {
    launchOptions.executablePath = process.env.PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH;
  }
  browser = await chromium.launch(launchOptions);
});

test.afterAll(async () => {
  await browser?.close();
  await stopServer(fixture);
  await stopServer(demo);
  if (tempDir) {
    rmSync(tempDir, { recursive: true, force: true });
  }
});

async function fixturePage({
  path = "/",
  viewport = { width: 1280, height: 1200 },
  colorScheme,
  htmx = true,
} = {}) {
  const context = await browser.newContext({
    viewport,
    ...(colorScheme ? { colorScheme } : {}),
  });
  const external = [];
  await context.route("**/*", (route) => {
    const url = route.request().url();
    if (!htmx && url === `${baseURL}/htmx.min.js`) {
      return route.fulfill({ status: 200, contentType: "text/javascript; charset=utf-8", body: "" });
    }
    if (url.startsWith(baseURL)) return route.continue();
    external.push(url);
    return route.abort();
  });
  const page = await context.newPage();
  const errors = [];
  page.on("pageerror", (error) => errors.push(String(error)));
  await page.goto(`${baseURL}${path}`, { waitUntil: "load" });
  assert.deepEqual(external, [], "the fixture page loads no external urls");
  return { context, page, errors };
}

async function demoPage({
  path = "/blocks",
  viewport = { width: 1280, height: 1200 },
  colorScheme,
  reducedMotion,
} = {}) {
  const context = await browser.newContext({
    viewport,
    ...(colorScheme ? { colorScheme } : {}),
    ...(reducedMotion ? { reducedMotion } : {}),
  });
  const external = [];
  await context.route("**/*", (route) => {
    const url = route.request().url();
    if (url.startsWith(demoURL)) return route.continue();
    if (url === demoHTMXURL) {
      return route.fulfill({
        status: 200,
        contentType: "text/javascript; charset=utf-8",
        body: htmxSource,
      });
    }
    if (url === demoAlpineURL) {
      return route.fulfill({
        status: 200,
        contentType: "text/javascript; charset=utf-8",
        body: "",
      });
    }
    external.push(url);
    return route.abort();
  });
  const page = await context.newPage();
  const errors = [];
  page.on("pageerror", (error) => errors.push(String(error)));
  await page.goto(`${demoURL}${path}`, { waitUntil: "load" });
  assert.deepEqual(external, [], "the demo page loads no unexpected external urls");
  return { context, page, errors };
}

async function swapWithEnter(page, buttonId, regionId, path) {
  const button = page.locator(`#${buttonId}`);
  await button.focus();
  assert.equal(await isFocused(button), true, `${buttonId} takes focus`);
  const response = page.waitForResponse(
    (res) => res.url().includes(path) && res.status() === 200,
  );
  await page.keyboard.press("Enter");
  await response;
  await page.locator(`#${regionId} [data-swap-version="2"]`).waitFor();
  assert.equal(await isFocused(button), true, `${buttonId} keeps focus after the swap`);
}

function isFocused(locator) {
  return locator.evaluate((el) => document.activeElement === el);
}

function assertInsideViewport(box, viewport, label) {
  assert.ok(box, `${label} has a layout box`);
  const tolerance = 1;
  const detail = `box=${JSON.stringify(box)} viewport=${JSON.stringify(viewport)}`;
  assert.ok(box.x >= -tolerance, `${label} starts inside the viewport horizontally (${detail})`);
  assert.ok(box.y >= -tolerance, `${label} starts inside the viewport vertically (${detail})`);
  assert.ok(
    box.x + box.width <= viewport.width + tolerance,
    `${label} ends inside the viewport horizontally (${detail})`,
  );
  assert.ok(
    box.y + box.height <= viewport.height + tolerance,
    `${label} ends inside the viewport vertically (${detail})`,
  );
}

async function assertMenuBelowTrigger(trigger, popover, label) {
  const triggerBox = await trigger.boundingBox();
  const popoverBox = await popover.boundingBox();
  assert.ok(triggerBox, `${label} trigger has a layout box`);
  assertInsideViewport(popoverBox, trigger.page().viewportSize(), label);
  assert.ok(
    popoverBox.y >= triggerBox.y + triggerBox.height - 1,
    `${label} opens below the trigger`,
  );
  assert.ok(
    Math.abs(popoverBox.x + popoverBox.width - (triggerBox.x + triggerBox.width)) <= 24,
    `${label} aligns to the trigger end edge`,
  );
}

test("DataTable htmx swap keeps menu placement and focus working", async () => {
  const { context, page, errors } = await fixturePage();
  try {
    const region = page.locator("#table-region");
    await region.locator('[data-swap-version="1"]').waitFor();
    assert.match(await region.innerText(), /Ada Lovelace v1/);

    await swapWithEnter(page, "swap-table-btn", "table-region", "/table?v=2");

    const table = region.locator('[data-swap-version="2"]');
    const tableText = await table.innerText();
    assert.match(tableText, /Ada Lovelace v2/);
    assert.doesNotMatch(tableText, /v1/);

    const trigger = table.locator('button[aria-label="Row actions"]:visible').first();
    const popoverId = await trigger.getAttribute("aria-controls");
    assert.ok(popoverId, "row action trigger controls a popover");
    const popover = page.locator(`#${popoverId}`);

    await trigger.focus();
    await page.keyboard.press("Enter");
    await page.waitForFunction(
      (id) => document.getElementById(id)?.matches(":popover-open"),
      popoverId,
    );
    assert.equal(await isFocused(trigger), true, "the row action trigger keeps focus");

    await assertMenuBelowTrigger(trigger, popover, "row action menu");

    await page.keyboard.press("Escape");
    await page.waitForFunction(
      (id) => !document.getElementById(id)?.matches(":popover-open"),
      popoverId,
    );
    assert.equal(await isFocused(trigger), true, "Escape returns focus to the row action trigger");
    assert.deepEqual(errors, []);
  } finally {
    await context.close();
  }
});

test("DataTable sorting swaps only the table without a page reload", async () => {
  const { context, page, errors } = await fixturePage();
  try {
    const region = page.locator("#table-region");
    await region.locator('[data-swap-version="1"]').waitFor();
    await page.evaluate(() => {
      window.__fixtureMarker = "kept";
    });
    assert.equal(
      await region.locator("thead th").filter({ hasText: /^Name/ }).first().getAttribute("aria-sort"),
      "none",
      "sortable headings start with aria-sort=none",
    );

    const nameSort = () =>
      region.locator("a.ui-block-table-sort").filter({ hasText: /^Name/ }).first();
    const sortId = await nameSort().getAttribute("id");
    assert.match(sortId, /^ui-block-table-[a-z0-9]+-sort-name$/);
    const ascendingRequest = page.waitForRequest(
      (req) => req.url().includes("sort=name") && req.url().includes("dir=asc"),
    );
    await nameSort().focus();
    await page.keyboard.press("Enter");
    const ascending = await ascendingRequest;
    assert.equal(ascending.headers()["hx-request"], "true", "sorting uses an htmx request");
    await region.locator('[data-swap-version="1"][data-sort="name"][data-dir="asc"]').waitFor();
    await page.waitForURL(/[?&]sort=name/);
    assert.equal(await page.evaluate(() => window.__fixtureMarker), "kept", "the page did not reload");
    assert.match(
      await region.locator('thead th[aria-sort="ascending"]').innerText(),
      /Name/,
      "the sorted heading announces ascending order",
    );
    assert.match(
      await region.locator("tbody tr").first().innerText(),
      /Ada Lovelace v1/,
      "ascending sort puts Ada first",
    );
    assert.equal(await nameSort().getAttribute("id"), sortId);
    assert.equal(await isFocused(nameSort()), true, "the sort link keeps focus after the swap");

    const descendingRequest = page.waitForRequest(
      (req) => req.url().includes("sort=name") && req.url().includes("dir=desc"),
    );
    await page.keyboard.press("Enter");
    await descendingRequest;
    await region.locator('[data-swap-version="1"][data-sort="name"][data-dir="desc"]').waitFor();
    assert.equal(await page.evaluate(() => window.__fixtureMarker), "kept", "the page still did not reload");
    assert.match(
      await region.locator('thead th[aria-sort="descending"]').innerText(),
      /Name/,
      "the sorted heading announces descending order",
    );
    assert.match(
      await region.locator("tbody tr").first().innerText(),
      /Grace Hopper v1/,
      "descending sort puts Grace first",
    );
    assert.equal(await isFocused(nameSort()), true, "the sort link keeps focus after the second swap");
    assert.deepEqual(errors, []);
  } finally {
    await context.close();
  }
});

test("DataTable paging, page size, search, and column menu swap only the table", async () => {
  const { context, page, errors } = await fixturePage({ path: "/?v=2" });
  try {
    const region = page.locator("#table-region");
    await region.locator('[data-swap-version="2"]').waitFor();
    assert.match(await region.locator(".ui-block-table-pageinfo").innerText(), /Page 1 of 3/);
    await page.evaluate(() => {
      window.__fixtureMarker = "kept";
    });

    const nextLink = () =>
      region.locator("a.ui-button").filter({ hasText: /Go to next page/ });
    const nextId = await nextLink().getAttribute("id");
    assert.match(nextId, /^ui-block-table-[a-z0-9]+-page-next$/);
    await nextLink().focus();
    const pageRequest = page.waitForRequest(
      (req) => req.url().includes("page=2") && req.headers()["hx-request"] === "true",
    );
    await page.keyboard.press("Enter");
    await pageRequest;
    await page.waitForURL(/[?&]page=2/);
    await page.waitForFunction(
      () => document.querySelector("#table-region .ui-block-table-pageinfo")?.textContent === "Page 2 of 3",
    );
    assert.equal(await page.evaluate(() => window.__fixtureMarker), "kept");
    assert.match(await region.locator("tbody tr").first().innerText(), /Katherine Johnson v2/);
    assert.equal(await nextLink().getAttribute("id"), nextId);
    assert.equal(await isFocused(nextLink()), true, "the next page link keeps focus after the swap");

    const perPage = region.locator('select[name="per_page"]');
    const perPageId = await perPage.getAttribute("id");
    assert.match(perPageId, /^ui-block-table-[a-z0-9]+-per-page$/);
    await perPage.selectOption("5");
    const applyButton = () => region.locator('form.ui-block-table-pagesize button[type="submit"]');
    const applyId = await applyButton().getAttribute("id");
    await applyButton().focus();
    const pageSizeRequest = page.waitForRequest(
      (req) => req.url().includes("per_page=5") && req.headers()["hx-request"] === "true",
    );
    await page.keyboard.press("Enter");
    await pageSizeRequest;
    await page.waitForURL(/[?&]per_page=5/);
    await page.waitForFunction(
      () => document.querySelectorAll("#table-region tbody tr").length === 5,
    );
    assert.equal(new URL(page.url()).searchParams.has("page"), false, "rows per page resets the page");
    assert.equal(await page.evaluate(() => window.__fixtureMarker), "kept");
    assert.match(await region.locator(".ui-block-table-pageinfo").innerText(), /Page 1 of 1/);
    assert.equal(await region.locator('select[name="per_page"]').getAttribute("id"), perPageId);
    assert.equal(await applyButton().getAttribute("id"), applyId);
    assert.equal(await isFocused(applyButton()), true);

    const searchInput = () => region.locator('input[type="search"][name="q"]');
    const searchId = await searchInput().getAttribute("id");
    assert.match(searchId, /^ui-block-table-[a-z0-9]+-search$/);
    await searchInput().fill("grace");
    await searchInput().focus();
    const searchRequest = page.waitForRequest(
      (req) => req.url().includes("q=grace") && req.headers()["hx-request"] === "true",
    );
    await page.keyboard.press("Enter");
    await searchRequest;
    await page.waitForURL(/[?&]q=grace/);
    await page.waitForFunction(
      () =>
        document.querySelectorAll("#table-region tbody tr").length === 1 &&
        document.querySelector("#table-region tbody").textContent.includes("Grace Hopper v2"),
    );
    assert.equal(await page.evaluate(() => window.__fixtureMarker), "kept");
    assert.equal(await searchInput().getAttribute("id"), searchId);
    assert.equal(await isFocused(searchInput()), true);

    const columnsTrigger = region.locator('button[aria-label="Toggle columns"]:visible').first();
    const columnsTriggerId = await columnsTrigger.getAttribute("id");
    assert.match(columnsTriggerId, /^ui-block-table-[a-z0-9]+-columns-toggle$/);
    const popoverId = await columnsTrigger.getAttribute("aria-controls");
    await columnsTrigger.focus();
    await page.keyboard.press("Enter");
    await page.waitForFunction(
      (id) => document.getElementById(id)?.matches(":popover-open"),
      popoverId,
    );
    const hideRole = page.locator(`#${popoverId} a[aria-label="Hide Role"]`);
    await hideRole.focus();
    const hideRequest = page.waitForRequest(
      (req) => req.url().includes("hide=role") && req.headers()["hx-request"] === "true",
    );
    await page.keyboard.press("Enter");
    await hideRequest;
    await page.waitForURL(/[?&]hide=role/);
    await page.waitForFunction(
      () =>
        document.querySelector("#table-region thead")?.textContent.includes("Status") &&
        !document.querySelector("#table-region thead")?.textContent.includes("Role"),
    );
    assert.equal(await page.evaluate(() => window.__fixtureMarker), "kept");
    assert.equal(page.url().includes("q=grace"), true, "column visibility keeps the search");
    assert.equal(page.url().includes("per_page=5"), true, "column visibility keeps the page size");
    const nextColumnsTrigger = region.locator('button[aria-label="Toggle columns"]:visible').first();
    assert.equal(await nextColumnsTrigger.getAttribute("id"), columnsTriggerId);
    assert.equal(
      await isFocused(nextColumnsTrigger),
      true,
      "the columns button gets focus after hiding a column",
    );
    assert.deepEqual(errors, []);
  } finally {
    await context.close();
  }
});

test("DataTable controls work as normal links and forms without htmx", async () => {
  const { context, page, errors } = await fixturePage({ path: "/?v=2", htmx: false });
  try {
    const region = page.locator("#table-region");
    await region.locator('[data-swap-version="2"]').waitFor();
    assert.equal(await page.evaluate(() => typeof window.htmx), "undefined", "htmx is not loaded");

    const nameSort = region.locator("a.ui-block-table-sort").filter({ hasText: /^Name/ }).first();
    await Promise.all([page.waitForNavigation(), nameSort.click()]);
    await page.waitForURL(/[?&]sort=name/);
    assert.match(await region.locator('thead th[aria-sort="ascending"]').innerText(), /Name/);

    const perPage = region.locator('select[name="per_page"]');
    const applyButton = region.locator('form.ui-block-table-pagesize button[type="submit"]');
    await perPage.selectOption("5");
    await Promise.all([page.waitForNavigation(), applyButton.click()]);
    await page.waitForURL(/[?&]per_page=5/);
    assert.equal(new URL(page.url()).searchParams.has("page"), false, "rows per page resets the page");
    assert.equal(await region.locator("tbody tr").count(), 5);

    const search = region.locator('input[type="search"][name="q"]');
    await search.fill("grace");
    await Promise.all([page.waitForNavigation(), search.press("Enter")]);
    await page.waitForURL(/[?&]q=grace/);
    assert.match(await region.locator("tbody tr").first().innerText(), /Grace Hopper v2/);
    assert.deepEqual(errors, []);
  } finally {
    await context.close();
  }
});

test("DataTable forms with an empty BaseURL swap only the table", async () => {
  const { context, page, errors } = await fixturePage({ path: "/empty-base" });
  try {
    const region = page.locator("#table-region");
    await region.locator('[data-swap-version="2"]').waitFor();
    assert.match(await region.locator(".ui-block-table-pageinfo").innerText(), /Page 1 of 3/);
    const table = () => region.locator(".ui-block-table");
    const tableId = await table().getAttribute("id");
    assert.match(tableId, /^ui-block-table-[a-z0-9]+$/);

    const searchForm = region.locator("form.ui-block-table-search");
    const pageSizeForm = region.locator("form.ui-block-table-pagesize");
    for (const form of [searchForm, pageSizeForm]) {
      assert.equal(await form.getAttribute("action"), "");
      assert.equal(await form.getAttribute("hx-get"), "?");
      assert.equal(await form.getAttribute("hx-push-url"), "true");
    }
    await page.evaluate(() => {
      window.__emptyBaseMarker = "kept";
    });

    const perPage = region.locator('select[name="per_page"]');
    const applyButton = region.locator('form.ui-block-table-pagesize button[type="submit"]');
    await perPage.selectOption("5");
    await applyButton.focus();
    const pageSizeRequest = page.waitForRequest(
      (req) => req.url().includes("per_page=5") && req.headers()["hx-request"] === "true",
    );
    await page.keyboard.press("Enter");
    await pageSizeRequest;
    await page.waitForURL(/\/empty-base\?.*per_page=5/);
    await page.waitForFunction(
      () => document.querySelectorAll("#table-region tbody tr").length === 5,
    );
    assert.equal(new URL(page.url()).pathname, "/empty-base");
    assert.equal(new URL(page.url()).searchParams.get("per_page"), "5");
    assert.equal(new URL(page.url()).searchParams.has("page"), false, "rows per page resets the page");
    assert.equal(await page.evaluate(() => window.__emptyBaseMarker), "kept", "rows per page swapped only the table");
    assert.equal(await table().getAttribute("id"), tableId);
    assert.equal(await applyButton.getAttribute("id"), tableId + "-apply");
    assert.equal(await isFocused(applyButton), true, "Apply keeps focus after the swap");

    const search = () => region.locator('input[type="search"][name="q"]');
    await search().fill("grace");
    await search().focus();
    const searchRequest = page.waitForRequest(
      (req) => req.url().includes("q=grace") && req.headers()["hx-request"] === "true",
    );
    await page.keyboard.press("Enter");
    await searchRequest;
    await page.waitForURL(/\/empty-base\?.*q=grace/);
    await page.waitForFunction(
      () =>
        document.querySelectorAll("#table-region tbody tr").length === 1 &&
        document.querySelector("#table-region tbody")?.textContent.includes("Grace Hopper v2"),
    );
    assert.equal(new URL(page.url()).pathname, "/empty-base");
    assert.equal(new URL(page.url()).searchParams.get("q"), "grace");
    assert.equal(new URL(page.url()).searchParams.get("per_page"), "5");
    assert.equal(new URL(page.url()).searchParams.has("page"), false, "search resets the page");
    assert.equal(await page.evaluate(() => window.__emptyBaseMarker), "kept", "search swapped only the table");
    assert.equal(await table().getAttribute("id"), tableId);
    assert.equal(await isFocused(search()), true, "the search input keeps focus after the swap");
    assert.deepEqual(errors, []);
  } finally {
    await context.close();
  }
});

test("blocks demo tables swap with htmx, keep scroll position, and restore history", async () => {
  const { context, page, errors } = await demoPage();
  try {
    const dashboard = page.locator("#ui-block-dashboard-table");
    const standalone = page.locator("#blocks-table-demo");
    await dashboard.waitFor();
    await standalone.waitFor();
    await page.evaluate(() => {
      window.__demoMarker = "kept";
    });

    const dashboardSort = dashboard
      .locator("a.ui-block-table-sort")
      .filter({ hasText: /^Header/ })
      .first();
    await dashboardSort.scrollIntoViewIfNeeded();
    await dashboardSort.focus();
    const dashboardScroll = await page.evaluate(() => window.scrollY);
    const dashboardRequest = page.waitForRequest(
      (req) =>
        req.url().includes("sort=header") &&
        req.url().includes("dir=asc") &&
        req.headers()["hx-request"] === "true",
    );
    await page.keyboard.press("Enter");
    await dashboardRequest;
    await page.waitForURL(/[?&]sort=header/);
    await page.waitForFunction(
      () =>
        document.querySelector('#ui-block-dashboard-table thead th[aria-sort="ascending"]')
          ?.textContent.includes("Header"),
    );
    assert.equal(await page.evaluate(() => window.__demoMarker), "kept", "the demo did not reload");
    assert.doesNotMatch(
      await dashboard.locator("tbody tr").first().innerText(),
      /Cover page/,
      "the dashboard table sorted by header",
    );
    assert.ok(
      Math.abs((await page.evaluate(() => window.scrollY)) - dashboardScroll) <= 2,
      "sorting the dashboard table keeps the scroll position",
    );

    const standaloneSort = standalone
      .locator("a.ui-block-table-sort")
      .filter({ hasText: /^Name/ })
      .first();
    await standaloneSort.scrollIntoViewIfNeeded();
    await standaloneSort.focus();
    const standaloneScroll = await page.evaluate(() => window.scrollY);
    const standaloneRequest = page.waitForRequest(
      (req) =>
        req.url().includes("t_sort=name") &&
        req.url().includes("t_dir=asc") &&
        req.headers()["hx-request"] === "true",
    );
    await page.keyboard.press("Enter");
    await standaloneRequest;
    await page.waitForURL(/[?&]t_sort=name/);
    await page.waitForFunction(
      () =>
        document.querySelector('#blocks-table-demo thead th[aria-sort="ascending"]')
          ?.textContent.includes("Name"),
    );
    assert.equal(await page.evaluate(() => window.__demoMarker), "kept", "the demo still did not reload");
    assert.match(await standalone.locator("tbody tr").nth(1).innerText(), /Alan Turing/);
    assert.ok(
      Math.abs((await page.evaluate(() => window.scrollY)) - standaloneScroll) <= 2,
      "sorting the standalone table keeps the scroll position",
    );

    await page.goBack();
    await page.waitForFunction(
      () => !location.search.includes("t_sort=name") && location.search.includes("sort=header"),
    );
    await page.waitForFunction(
      () => document.querySelector("#blocks-table-demo tbody tr:nth-child(2)")?.textContent.includes("Grace Hopper"),
    );
    assert.equal(await page.evaluate(() => window.__demoMarker), "kept", "back uses htmx history");
    assert.deepEqual(errors, []);
  } finally {
    await context.close();
  }
});

test("sidebar rail htmx swap keeps rail state and focus working", async () => {
  const { context, page, errors } = await fixturePage();
  try {
    const region = page.locator("#rail-region");
    await region.locator('[data-swap-version="1"]').waitFor();

    const railChecked = () =>
      region
        .locator(".ui-block-sidebar-rail-input")
        .evaluateAll((inputs) => inputs.map((input) => input.checked));
    assert.deepEqual(await railChecked(), [false, false]);

    const railInput = region.locator(".ui-block-sidebar-rail-input:visible").first();
    await railInput.focus();
    await page.keyboard.press("Space");
    await page.waitForFunction(
      (selector) => document.querySelector(selector)?.checked === true,
      "#rail-region .ui-block-sidebar-rail-input",
    );
    assert.equal(
      await page.evaluate(() => localStorage.getItem("ui-sidebar-rail-collapsed")),
      "true",
    );
    assert.equal(await isFocused(railInput), true, "the rail toggle keeps focus");

    await swapWithEnter(page, "swap-rail-btn", "rail-region", "/rail?v=2");

    assert.deepEqual(await railChecked(), [true, true], "the swapped rail restores collapsed state");
    assert.equal(
      await page.evaluate(() => localStorage.getItem("ui-sidebar-rail-collapsed")),
      "true",
    );

    const nextRailInput = region.locator(".ui-block-sidebar-rail-input:visible").first();
    await nextRailInput.focus();
    await page.keyboard.press("Space");
    await page.waitForFunction(
      (selector) => document.querySelector(selector)?.checked === false,
      "#rail-region .ui-block-sidebar-rail-input",
    );
    assert.equal(
      await page.evaluate(() => localStorage.getItem("ui-sidebar-rail-collapsed")),
      "false",
      "the swapped rail toggle updates storage",
    );
    assert.equal(await isFocused(nextRailInput), true, "the swapped rail toggle takes focus");
    assert.deepEqual(errors, []);
  } finally {
    await context.close();
  }
});

test("DataTable column menu works after an htmx swap", async () => {
  const { context, page, errors } = await fixturePage();
  try {
    const region = page.locator("#table-region");
    await region.locator('[data-swap-version="1"]').waitFor();
    const beforeId = await region
      .locator('button[aria-label="Toggle columns"]:visible')
      .first()
      .getAttribute("aria-controls");

    await swapWithEnter(page, "swap-table-btn", "table-region", "/table?v=2");

    const trigger = region
      .locator('[data-swap-version="2"] button[aria-label="Toggle columns"]:visible')
      .first();
    const popoverId = await trigger.getAttribute("aria-controls");
    assert.ok(popoverId, "column menu trigger controls a popover");
    assert.notEqual(popoverId, beforeId, "the swapped table has a new column menu");
    const popover = page.locator(`#${popoverId}`);

    await trigger.focus();
    await page.keyboard.press("Enter");
    await page.waitForFunction(
      (id) => document.getElementById(id)?.matches(":popover-open"),
      popoverId,
    );
    await popover.locator('a[aria-label="Hide Name"]').waitFor();
    assert.equal(await isFocused(trigger), true, "the column menu trigger keeps focus");

    await assertMenuBelowTrigger(trigger, popover, "column menu");

    await page.keyboard.press("Escape");
    await page.waitForFunction(
      (id) => !document.getElementById(id)?.matches(":popover-open"),
      popoverId,
    );
    assert.equal(await isFocused(trigger), true, "Escape returns focus to the column menu trigger");
    assert.deepEqual(errors, []);
  } finally {
    await context.close();
  }
});

test("sidebar popover follows an htmx swap that moves its trigger", async () => {
  const { context, page, errors } = await fixturePage();
  try {
    const region = page.locator("#popover-region");
    await region.locator('[data-swap-version="1"]').waitFor();
    const trigger = region.locator('button[aria-label="Page actions"]:visible').first();
    const popoverId = await trigger.getAttribute("aria-controls");
    assert.ok(popoverId, "page actions trigger controls a popover");
    const popover = page.locator(`#${popoverId}`);

    await trigger.focus();
    await page.keyboard.press("Enter");
    await page.waitForFunction(
      (id) => document.getElementById(id)?.matches(":popover-open"),
      popoverId,
    );
    const before = await trigger.boundingBox();
    assert.ok(before, "page actions trigger has a layout box");

    const response = page.waitForResponse(
      (res) => res.url().includes("/table?v=2") && res.status() === 200,
    );
    // A script click lets the table swap finish without moving focus away from
    // the open popover, so the test checks both repositioning and focus.
    await page.evaluate(() => document.getElementById("swap-table-btn").click());
    await response;
    await page.locator('#table-region [data-swap-version="2"]').waitFor();

    const after = await trigger.boundingBox();
    assert.ok(after && after.y > before.y + 40, "the table swap moves the sidebar trigger down");
    await page.waitForFunction(
      (id) => {
        const popover = document.getElementById(id);
        if (!popover?.matches(":popover-open")) return false;
        const trigger = document.querySelector(`#popover-region [commandfor="${id}"]`);
        if (!trigger) return false;
        const p = popover.getBoundingClientRect();
        const t = trigger.getBoundingClientRect();
        return (
          Math.abs(p.top - (t.bottom + 8)) <= 4 || Math.abs(t.top - (p.bottom + 8)) <= 4
        );
      },
      popoverId,
      { timeout: 3_000 },
    );
    assert.equal(await isFocused(trigger), true, "focus stays on the popover trigger after the swap");
    assertInsideViewport(
      await popover.boundingBox(),
      page.viewportSize(),
      "repositioned page actions popover",
    );
    assert.deepEqual(errors, []);
  } finally {
    await context.close();
  }
});

test("sidebar dropdown htmx swap keeps placement and focus working", async () => {
  const { context, page, errors } = await fixturePage();
  try {
    const region = page.locator("#dropdown-region");
    await region.locator('[data-swap-version="1"]').waitFor();
    const beforeId = await region
      .locator(".ui-block-sidebar-dropdown-trigger:visible")
      .first()
      .getAttribute("aria-controls");
    assert.ok(beforeId, "dropdown trigger controls a popover");

    await swapWithEnter(page, "swap-dropdown-btn", "dropdown-region", "/dropdown?v=2");

    const trigger = region.locator(".ui-block-sidebar-dropdown-trigger:visible").first();
    const popoverId = await trigger.getAttribute("aria-controls");
    assert.ok(popoverId, "swapped dropdown trigger controls a popover");
    assert.notEqual(popoverId, beforeId, "the swapped sidebar has a new dropdown id");
    const popover = page.locator(`#${popoverId}`);

    await trigger.focus();
    await page.keyboard.press("Enter");
    await page.waitForFunction(
      (id) => {
        const el = document.getElementById(id);
        return el?.matches(":popover-open") && el.style.position === "fixed";
      },
      popoverId,
    );
    assert.equal(await trigger.getAttribute("aria-expanded"), "true");
    assert.equal(await isFocused(trigger), true, "the dropdown trigger keeps focus");

    const viewport = page.viewportSize();
    const triggerBox = await trigger.boundingBox();
    const popoverBox = await popover.boundingBox();
    assertInsideViewport(popoverBox, viewport, "sidebar dropdown");
    assert.ok(triggerBox, "sidebar dropdown trigger has a layout box");
    const rightSide = Math.abs(popoverBox.x - (triggerBox.x + triggerBox.width + 8)) <= 4;
    const leftSide = Math.abs(popoverBox.x + popoverBox.width - (triggerBox.x - 8)) <= 4;
    assert.ok(rightSide || leftSide, "sidebar dropdown opens beside the trigger");
    assert.ok(
      Math.abs(popoverBox.y - triggerBox.y) <= 4,
      "sidebar dropdown aligns to the trigger top",
    );

    await page.keyboard.press("Escape");
    await page.waitForFunction(
      (id) => {
        if (document.getElementById(id)?.matches(":popover-open")) return false;
        const trigger = document.querySelector(`#dropdown-region [commandfor="${id}"]`);
        return trigger?.getAttribute("aria-expanded") === "false";
      },
      popoverId,
    );
    assert.equal(await isFocused(trigger), true, "Escape returns focus to the dropdown trigger");
    assert.deepEqual(errors, []);
  } finally {
    await context.close();
  }
});

test("sidebar popover htmx swap keeps placement and focus working", async () => {
  const { context, page, errors } = await fixturePage();
  try {
    const region = page.locator("#popover-region");
    await region.locator('[data-swap-version="1"]').waitFor();

    await swapWithEnter(page, "swap-popover-btn", "popover-region", "/popover?v=2");

    const trigger = region.locator('[data-swap-version="2"] button[aria-label="Page actions"]:visible').first();
    const popoverId = await trigger.getAttribute("aria-controls");
    assert.ok(popoverId, "page actions trigger controls a popover");
    const popover = page.locator(`#${popoverId}`);

    await trigger.focus();
    await page.keyboard.press("Enter");
    await page.waitForFunction(
      (id) => {
        const el = document.getElementById(id);
        return el?.matches(":popover-open") && el.style.position === "fixed";
      },
      popoverId,
    );
    assert.equal(await isFocused(trigger), true, "the page actions trigger keeps focus");

    const viewport = page.viewportSize();
    const triggerBox = await trigger.boundingBox();
    const popoverBox = await popover.boundingBox();
    assertInsideViewport(popoverBox, viewport, "page actions popover");
    assert.ok(triggerBox, "page actions trigger has a layout box");
    const below = Math.abs(popoverBox.y - (triggerBox.y + triggerBox.height + 8)) <= 4;
    const above = Math.abs(popoverBox.y + popoverBox.height - (triggerBox.y - 8)) <= 4;
    assert.ok(below || above, "page actions popover opens next to the trigger");
    assert.ok(
      Math.abs(popoverBox.x + popoverBox.width - (triggerBox.x + triggerBox.width)) <= 24,
      "page actions popover aligns to the trigger end edge",
    );

    await page.keyboard.press("Escape");
    await page.waitForFunction(
      (id) => !document.getElementById(id)?.matches(":popover-open"),
      popoverId,
    );
    assert.equal(await isFocused(trigger), true, "Escape returns focus to the page actions trigger");
    assert.deepEqual(errors, []);
  } finally {
    await context.close();
  }
});

test("sidebar dialog stays usable after an htmx swap", async () => {
  const { context, page, errors } = await fixturePage();
  try {
    const region = page.locator("#dialog-region");
    await region.locator('[data-swap-version="1"]').waitFor();

    await swapWithEnter(page, "swap-dialog-btn", "dialog-region", "/dialog?v=2");

    const trigger = region.locator('[data-swap-version="2"] button:has-text("Open settings")');
    const dialogId = await trigger.getAttribute("commandfor");
    assert.ok(dialogId, "swapped dialog trigger targets a dialog");
    await trigger.focus();
    await page.keyboard.press("Enter");
    await page.waitForFunction((id) => document.getElementById(id)?.open === true, dialogId);

    const dialog = page.locator(`#${dialogId}`);
    assertInsideViewport(await dialog.boundingBox(), page.viewportSize(), "settings dialog");

    await page.keyboard.press("Escape");
    await page.waitForFunction((id) => document.getElementById(id)?.open === false, dialogId);
    assert.equal(await isFocused(trigger), true, "closing the dialog returns focus to its trigger");
    assert.deepEqual(errors, []);
  } finally {
    await context.close();
  }
});

test("file tree sidebar stays usable after an htmx swap", async () => {
  const { context, page, errors } = await fixturePage();
  try {
    const region = page.locator("#filetree-region");
    await region.locator('[data-swap-version="1"]').waitFor();

    await swapWithEnter(page, "swap-filetree-btn", "filetree-region", "/filetree?v=2");

    const wrapper = region.locator('[data-swap-version="2"]');
    const aside = wrapper.locator("aside.ui-block-shell-sidebar");
    const folder = aside
      .locator("summary.ui-block-sidebar-tree-summary")
      .filter({ has: page.locator("span.ui-block-sidebar-label", { hasText: /^app$/ }) })
      .first();
    assert.equal(await folder.evaluate((el) => el.parentElement.open), false);
    await folder.focus();
    await page.keyboard.press("Enter");
    await page.waitForFunction(
      () => {
        const summaries = document.querySelectorAll(
          '#filetree-region [data-swap-version="2"] aside summary.ui-block-sidebar-tree-summary',
        );
        const target = [...summaries].find((el) => el.textContent.trim() === "app");
        return target?.parentElement.open === true;
      },
    );
    assert.equal(await isFocused(folder), true, "the folder summary keeps focus");
    await aside.scrollIntoViewIfNeeded();
    assertInsideViewport(await aside.boundingBox(), page.viewportSize(), "file tree sidebar");

    await page.keyboard.press("Enter");
    await page.waitForFunction(
      () => {
        const summaries = document.querySelectorAll(
          '#filetree-region [data-swap-version="2"] aside summary.ui-block-sidebar-tree-summary',
        );
        const target = [...summaries].find((el) => el.textContent.trim() === "app");
        return target?.parentElement.open === false;
      },
    );
    assert.deepEqual(errors, []);
  } finally {
    await context.close();
  }
});

test("calendar sidebar stays usable after an htmx swap", async () => {
  const { context, page, errors } = await fixturePage();
  try {
    const region = page.locator("#calendar-region");
    await region.locator('[data-swap-version="1"]').waitFor();

    await swapWithEnter(page, "swap-calendar-btn", "calendar-region", "/calendar?v=2");

    const wrapper = region.locator('[data-swap-version="2"]');
    const aside = wrapper.locator("aside.ui-block-shell-sidebar");
    const date = aside.locator('input[type="date"]');
    assert.equal(await date.inputValue(), "2026-12-18");
    await date.fill("2026-12-24");
    assert.equal(await date.inputValue(), "2026-12-24");
    assert.equal(await isFocused(date), true, "the date input keeps focus");

    const favorites = aside
      .locator("summary.ui-block-sidebar-group-label")
      .filter({ has: page.locator("span.ui-block-sidebar-label", { hasText: /^Favorites$/ }) })
      .first();
    assert.equal(await favorites.evaluate((el) => el.parentElement.open), false);
    await favorites.focus();
    await page.keyboard.press("Enter");
    await page.waitForFunction(
      () => {
        const summaries = document.querySelectorAll(
          '#calendar-region [data-swap-version="2"] aside summary.ui-block-sidebar-group-label',
        );
        const target = [...summaries].find((el) => el.textContent.trim() === "Favorites");
        return target?.parentElement.open === true;
      },
    );
    assert.equal(await isFocused(favorites), true, "the calendar group summary keeps focus");
    await aside.scrollIntoViewIfNeeded();
    assertInsideViewport(await aside.boundingBox(), page.viewportSize(), "calendar sidebar");
    assert.deepEqual(errors, []);
  } finally {
    await context.close();
  }
});

test("tabs stay usable after an htmx swap", async () => {
  const { context, page, errors } = await fixturePage();
  try {
    const region = page.locator("#tabs-region");
    await region.locator('[data-swap-version="1"]').waitFor();

    await swapWithEnter(page, "swap-tabs-btn", "tabs-region", "/tabs?v=2");

    const wrapper = region.locator('[data-swap-version="2"]');
    const radios = wrapper.locator("input.ui-tab-input");
    const panels = wrapper.locator(".ui-tab-panel");
    assert.equal(await radios.count(), 3);
    assert.equal(await radios.nth(0).isChecked(), true);
    assert.equal(await panels.nth(0).isVisible(), true);
    assert.equal(await panels.nth(1).isVisible(), false);

    await radios.nth(0).focus();
    await page.keyboard.press("ArrowRight");
    await page.waitForFunction(
      () =>
        [...document.querySelectorAll('#tabs-region [data-swap-version="2"] input.ui-tab-input')].map(
          (input) => input.checked,
        ).join(",") === "false,true,false",
    );
    assert.equal(await isFocused(radios.nth(1)), true, "arrow keys keep focus on the tab radio");
    assert.equal(await panels.nth(0).isVisible(), false);
    assert.equal(await panels.nth(1).isVisible(), true);
    assert.match(await panels.nth(1).innerText(), /Details v2/);
    assert.deepEqual(errors, []);
  } finally {
    await context.close();
  }
});

test("theme toggle keeps working after an htmx swap", async () => {
  const { context, page, errors } = await fixturePage({ colorScheme: "light" });
  try {
    const region = page.locator("#theme-region");
    const firstToggle = region.locator('input[data-ui-theme]');
    await firstToggle.waitFor();
    assert.equal(await firstToggle.isChecked(), false);
    await firstToggle.focus();
    await page.keyboard.press("Space");
    await page.waitForFunction(() => document.documentElement.classList.contains("ui-dark"));
    assert.match(await page.evaluate(() => document.cookie), /ui-theme=dark/);
    assert.equal(await isFocused(firstToggle), true, "the theme switch keeps focus");

    await swapWithEnter(page, "swap-theme-btn", "theme-region", "/theme?v=2");

    const swappedToggle = region.locator('[data-swap-version="2"] input[data-ui-theme]');
    assert.equal(await swappedToggle.isChecked(), true, "the swapped switch shows the current theme");
    assert.equal(await page.evaluate(() => document.documentElement.classList.contains("ui-dark")), true);
    await swappedToggle.focus();
    await page.keyboard.press("Space");
    await page.waitForFunction(() => document.documentElement.classList.contains("ui-light"));
    await page.waitForFunction(() => document.cookie.includes("ui-theme=light"));
    assert.equal(await page.evaluate(() => document.documentElement.classList.contains("ui-dark")), false);
    assert.equal(await isFocused(swappedToggle), true, "the swapped theme switch keeps focus");
    assert.deepEqual(errors, []);
  } finally {
    await context.close();
  }
});

test("narrow layout stacks table rows and opens the mobile drawer after a swap", async () => {
  const { context, page, errors } = await fixturePage({
    viewport: { width: 390, height: 844 },
  });
  try {
    const tableRegion = page.locator("#table-region");
    await tableRegion.locator('[data-swap-version="1"]').waitFor();
    const firstRow = tableRegion.locator("tbody tr").first();
    assert.equal(await firstRow.evaluate((el) => getComputedStyle(el).display), "grid");
    assert.equal(
      await firstRow.locator("td").first().evaluate((el) => getComputedStyle(el, "::before").content),
      '"Name"',
    );
    assert.equal(
      await tableRegion.locator("thead").evaluate((el) => getComputedStyle(el).position),
      "absolute",
    );

    await swapWithEnter(page, "swap-shell-btn", "shell-region", "/shell?v=2");

    const shell = page.locator('#shell-region [data-swap-version="2"]');
    const trigger = shell.locator('button[aria-label="Open navigation"]');
    assert.equal(await trigger.isVisible(), true, "the mobile navigation trigger is visible");
    const drawerId = await trigger.getAttribute("commandfor");
    await trigger.focus();
    await page.keyboard.press("Enter");
    await page.waitForFunction(
      (id) => {
        const drawer = document.getElementById(id);
        if (!drawer?.open) return false;
        const rect = drawer.getBoundingClientRect();
        return rect.left >= -1 && rect.right <= window.innerWidth + 1;
      },
      drawerId,
    );

    const drawer = page.locator(`#${drawerId}`);
    const box = await drawer.boundingBox();
    assertInsideViewport(box, page.viewportSize(), "mobile navigation drawer");
    assert.ok(box.x <= 1, "the mobile drawer starts at the left edge");
    assert.ok(Math.abs(box.height - 844) <= 1, "the mobile drawer fills the viewport height");

    await page.keyboard.press("Escape");
    await page.waitForFunction((id) => document.getElementById(id)?.open === false, drawerId);
    assert.equal(await isFocused(trigger), true, "closing the mobile drawer returns focus to its trigger");
    assert.deepEqual(errors, []);
  } finally {
    await context.close();
  }
});

test("Popover and DropdownMenu work and keep keyboard focus after an htmx swap", async () => {
  const { context, page, errors } = await fixturePage({ path: "/primitives" });
  try {
    const region = page.locator("#primitives-region");
    await region.locator('[data-swap-version="1"]').waitFor();
    assert.match(await region.locator("nav.ui-breadcrumb").innerText(), /Primitives/);
    assert.match(await region.locator("nav.ui-pagination").innerText(), /Previous/);
    assert.match(await region.locator("kbd.ui-kbd").innerText(), /K/);
    assert.ok(
      await region.locator(".ui-skeleton:not(.ui-skeleton-circle)").boundingBox(),
      "the skeleton has a layout box",
    );
    const circleSkeleton = await region.locator("#fixture-skeleton-circle").boundingBox();
    assert.ok(circleSkeleton, "the circle skeleton has a layout box");
    assert.ok(
      Math.abs(circleSkeleton.width - circleSkeleton.height) <= 1,
      "the circle skeleton has equal width and height",
    );

    await swapWithEnter(page, "swap-primitives-btn", "primitives-region", "/primitives-swap?v=2");

    const popoverTrigger = region.locator('[data-swap-version="2"] button').filter({ hasText: /^Share$/ });
    const popoverId = await popoverTrigger.getAttribute("aria-controls");
    assert.equal(popoverId, "fixture-popover");
    assert.equal(await popoverTrigger.getAttribute("aria-expanded"), "false");
    await popoverTrigger.focus();
    await page.keyboard.press("Enter");
    await page.waitForFunction(
      (id) => {
        const el = document.getElementById(id);
        const trigger = document.querySelector(`[commandfor="${id}"][command="toggle-popover"]`);
        return (
          el?.matches(":popover-open") &&
          el.style.position === "fixed" &&
          trigger?.getAttribute("aria-expanded") === "true"
        );
      },
      popoverId,
    );
    assert.equal(await popoverTrigger.getAttribute("aria-expanded"), "true");
    assert.equal(await isFocused(popoverTrigger), true, "the popover trigger keeps focus");
    const popover = page.locator(`#${popoverId}`);
    const popoverBox = await popover.boundingBox();
    const popoverTriggerBox = await popoverTrigger.boundingBox();
    assertInsideViewport(popoverBox, page.viewportSize(), "popover");
    assert.ok(
      popoverBox.y >= popoverTriggerBox.y + popoverTriggerBox.height - 1,
      "the popover opens below its trigger",
    );

    await page.keyboard.press("Escape");
    await page.waitForFunction(
      (id) => {
        if (document.getElementById(id)?.matches(":popover-open")) return false;
        const trigger = document.querySelector(`[commandfor="${id}"][command="toggle-popover"]`);
        return trigger?.getAttribute("aria-expanded") === "false" && document.activeElement === trigger;
      },
      popoverId,
    );
    assert.equal(await isFocused(popoverTrigger), true, "Escape returns focus to the popover trigger");
    await page.keyboard.press("Enter");
    await page.waitForFunction(
      (id) => document.getElementById(id)?.matches(":popover-open"),
      popoverId,
    );

    const closeButton = popover.locator("button", { hasText: "Close popover" });
    await closeButton.focus();
    await page.keyboard.press("Enter");
    await page.waitForFunction(
      (id) => {
        if (document.getElementById(id)?.matches(":popover-open")) return false;
        const trigger = document.querySelector(`[commandfor="${id}"][command="toggle-popover"]`);
        return trigger?.getAttribute("aria-expanded") === "false" && document.activeElement === trigger;
      },
      popoverId,
    );
    assert.equal(await popoverTrigger.getAttribute("aria-expanded"), "false");
    assert.equal(await isFocused(popoverTrigger), true, "closing the popover returns focus to its trigger");

    const menuTrigger = region.locator('[data-swap-version="2"] button').filter({ hasText: "Row actions" });
    const menuId = await menuTrigger.getAttribute("aria-controls");
    assert.equal(menuId, "fixture-menu");
    await menuTrigger.focus();
    await page.keyboard.press("Enter");
    await page.waitForFunction(
      (id) => {
        const el = document.getElementById(id);
        const trigger = document.querySelector(`[commandfor="${id}"][command="toggle-popover"]`);
        return (
          el?.matches(":popover-open") &&
          el.style.position === "fixed" &&
          trigger?.getAttribute("aria-expanded") === "true"
        );
      },
      menuId,
    );
    assert.equal(await menuTrigger.getAttribute("aria-expanded"), "true");
    assert.equal(await isFocused(menuTrigger), true, "the menu trigger keeps focus when the menu opens");
    const menu = page.locator(`#${menuId}`);
    assertInsideViewport(await menu.boundingBox(), page.viewportSize(), "dropdown menu");

    await page.keyboard.press("ArrowDown");
    const editItem = menu.locator('[role="menuitem"]').filter({ hasText: "Edit profile" });
    assert.equal(await isFocused(editItem), true, "ArrowDown focuses the first menu item");
    await page.keyboard.press("ArrowDown");
    const duplicateItem = menu.locator('[role="menuitem"]').filter({ hasText: "Duplicate" });
    assert.equal(await isFocused(duplicateItem), true, "ArrowDown moves to the next menu item");
    await page.keyboard.press("ArrowDown");
    const deleteItem = menu.locator('[role="menuitem"]').filter({ hasText: "Delete" });
    assert.equal(await isFocused(deleteItem), true, "keyboard navigation skips disabled items");

    await page.keyboard.press("Escape");
    await page.waitForFunction(
      (id) => {
        if (document.getElementById(id)?.matches(":popover-open")) return false;
        const trigger = document.querySelector(`[commandfor="${id}"][command="toggle-popover"]`);
        return trigger?.getAttribute("aria-expanded") === "false" && document.activeElement === trigger;
      },
      menuId,
    );
    assert.equal(await isFocused(menuTrigger), true, "Escape returns focus to the menu trigger");
    assert.equal(await menuTrigger.getAttribute("aria-expanded"), "false");

    await page.keyboard.press("Enter");
    await page.waitForFunction(
      (id) => document.getElementById(id)?.matches(":popover-open"),
      menuId,
    );
    await page.keyboard.press("ArrowUp");
    assert.equal(
      await isFocused(menu.locator('[role="menuitem"]').filter({ hasText: "Delete" })),
      true,
      "ArrowUp on the trigger focuses the last enabled menu item",
    );
    await page.keyboard.press("Home");
    assert.equal(
      await isFocused(menu.locator('[role="menuitem"]').filter({ hasText: "Edit profile" })),
      true,
      "Home focuses the first menu item",
    );
    await page.keyboard.press("ArrowDown");
    await page.keyboard.press("ArrowDown");
    await page.keyboard.press("Enter");
    await page.waitForFunction(
      (id) => {
        if (document.getElementById(id)?.matches(":popover-open")) return false;
        const trigger = document.querySelector(`[commandfor="${id}"][command="toggle-popover"]`);
        return trigger?.getAttribute("aria-expanded") === "false" && document.activeElement === trigger;
      },
      menuId,
    );
    assert.equal(await isFocused(menuTrigger), true, "choosing a menu item returns focus to the trigger");
    assert.equal(await menuTrigger.getAttribute("aria-expanded"), "false");
    assert.deepEqual(errors, []);
  } finally {
    await context.close();
  }
});

test("DropdownMenu checkbox, radio and submenu items work after an htmx swap", async () => {
  const { context, page, errors } = await fixturePage({ path: "/primitives" });
  try {
    const region = page.locator("#primitives-region");
    await region.locator('[data-swap-version="1"]').waitFor();
    await swapWithEnter(page, "swap-primitives-btn", "primitives-region", "/primitives-swap?v=2");

    const trigger = region.locator('button[commandfor="fixture-menu-advanced"]');
    const menu = page.locator("#fixture-menu-advanced");
    const submenu = page.locator("#fixture-menu-advanced-sub-3");
    const item = (scope, label) => scope.locator('[role="menuitem"], [role="menuitemcheckbox"], [role="menuitemradio"]').filter({ hasText: label });

    await trigger.focus();
    await page.keyboard.press("Enter");
    await page.waitForFunction(
      () =>
        document.getElementById("fixture-menu-advanced")?.matches(":popover-open") &&
        document.getElementById("fixture-menu-advanced")?.style.position === "fixed" &&
        document.querySelector('#primitives-region button[commandfor="fixture-menu-advanced"]')?.getAttribute("aria-expanded") === "true",
    );
    assert.equal(await trigger.getAttribute("aria-expanded"), "true");
    assertInsideViewport(await menu.boundingBox(), page.viewportSize(), "advanced dropdown menu");

    await page.keyboard.press("ArrowDown");
    const grid = item(menu, "Show grid");
    assert.equal(await grid.getAttribute("role"), "menuitemcheckbox");
    assert.equal(await grid.getAttribute("aria-checked"), "true");
    assert.equal(await isFocused(grid), true, "ArrowDown focuses the first checkable item");
    const list = item(menu, "Show list");
    assert.equal(await list.getAttribute("aria-checked"), "false");
    await page.keyboard.press("ArrowDown");
    assert.equal(await isFocused(list), true, "ArrowDown moves to the next checkbox item");

    const share = item(menu, "Share");
    assert.equal(await share.getAttribute("role"), "menuitem");
    assert.equal(await share.getAttribute("aria-haspopup"), "menu");
    assert.equal(await share.getAttribute("aria-expanded"), "false");
    await page.keyboard.press("ArrowDown");
    assert.equal(await isFocused(share), true, "ArrowDown focuses the submenu trigger");

    await page.keyboard.press("ArrowRight");
    await page.waitForFunction(
      () => {
        const submenu = document.getElementById("fixture-menu-advanced-sub-3");
        return (
          submenu?.matches(":popover-open") &&
          submenu.previousElementSibling?.getAttribute("aria-expanded") === "true" &&
          document.activeElement?.textContent?.includes("Copy link")
        );
      },
    );
    assert.equal(await share.getAttribute("aria-expanded"), "true");
    assert.equal(await menu.evaluate((el) => el.matches(":popover-open")), true, "the parent menu stays open");
    assertInsideViewport(await submenu.boundingBox(), page.viewportSize(), "dropdown submenu");
    const submenuBox = await submenu.boundingBox();
    const shareBox = await share.boundingBox();
    assert.ok(
      submenuBox.x >= shareBox.x + shareBox.width - 1 || submenuBox.x + submenuBox.width <= shareBox.x + 1,
      "the submenu opens beside the submenu trigger",
    );

    await page.keyboard.press("ArrowDown");
    assert.equal(await isFocused(item(submenu, "Email link")), true, "ArrowDown moves inside the submenu");
    await page.keyboard.press("ArrowLeft");
    await page.waitForFunction(
      () =>
        !document.getElementById("fixture-menu-advanced-sub-3")?.matches(":popover-open") &&
        document.activeElement?.getAttribute("aria-haspopup") === "menu" &&
        document.activeElement?.getAttribute("aria-expanded") === "false",
    );
    assert.equal(await isFocused(share), true, "ArrowLeft closes the submenu and returns focus");
    assert.equal(await menu.evaluate((el) => el.matches(":popover-open")), true, "the parent menu stays open");
    assert.equal(await share.getAttribute("aria-expanded"), "false");

    await page.keyboard.press("Enter");
    await page.waitForFunction(
      () => {
        const submenu = document.getElementById("fixture-menu-advanced-sub-3");
        return (
          submenu?.matches(":popover-open") &&
          submenu.previousElementSibling?.getAttribute("aria-expanded") === "true" &&
          document.activeElement?.textContent?.includes("Copy link")
        );
      },
    );
    await page.keyboard.press("Escape");
    await page.waitForFunction(
      () =>
        !document.getElementById("fixture-menu-advanced-sub-3")?.matches(":popover-open") &&
        document.activeElement?.getAttribute("aria-haspopup") === "menu" &&
        document.activeElement?.getAttribute("aria-expanded") === "false",
    );
    assert.equal(await isFocused(share), true, "Escape closes the submenu and returns focus");
    assert.equal(await share.getAttribute("aria-expanded"), "false");
    assert.equal(await menu.evaluate((el) => el.matches(":popover-open")), true, "Escape in the submenu keeps the parent open");

    await page.keyboard.press("ArrowDown");
    const sortBy = item(menu, "Sort by");
    assert.equal(await isFocused(sortBy), true, "ArrowDown from the submenu trigger moves to the radio group");
    assert.equal(await sortBy.getAttribute("role"), "menuitemradio");
    assert.equal(await sortBy.getAttribute("aria-checked"), "true");
    const name = item(menu, "Name");
    assert.equal(await name.getAttribute("aria-checked"), "false");
    await page.keyboard.press("ArrowDown");
    assert.equal(await isFocused(name), true, "ArrowDown moves to the next radio item");

    await page.keyboard.press("Escape");
    await page.waitForFunction(
      () =>
        !document.getElementById("fixture-menu-advanced")?.matches(":popover-open") &&
        document.activeElement?.getAttribute("commandfor") === "fixture-menu-advanced" &&
        document.activeElement?.getAttribute("aria-expanded") === "false",
    );
    assert.equal(await isFocused(trigger), true, "Escape closes the menu and returns focus to its trigger");
    assert.equal(await trigger.getAttribute("aria-expanded"), "false");

    await page.keyboard.press("Enter");
    await page.waitForFunction(() => document.getElementById("fixture-menu-advanced")?.matches(":popover-open"));
    await page.keyboard.press("ArrowDown");
    await page.keyboard.press("Space");
    await page.waitForFunction(
      () =>
        !document.getElementById("fixture-menu-advanced")?.matches(":popover-open") &&
        document.activeElement?.getAttribute("commandfor") === "fixture-menu-advanced",
    );
    assert.equal(await isFocused(trigger), true, "choosing a checkbox item closes the menu");
    assert.deepEqual(errors, []);
  } finally {
    await context.close();
  }
});

test("Collapsible, Combobox, ScrollArea and Resizable work after an htmx swap", async () => {
  const { context, page, errors } = await fixturePage({ path: "/primitives" });
  try {
    const region = page.locator("#primitives-region");
    await region.locator('[data-swap-version="1"]').waitFor();

    await swapWithEnter(page, "swap-primitives-btn", "primitives-region", "/primitives-swap?v=2");
    await region.locator('[data-swap-version="2"]').waitFor();

    const details = region.locator("#fixture-collapsible");
    assert.equal(await details.getAttribute("open"), null, "Collapsible starts closed");
    const summary = details.locator("summary");
    await summary.focus();
    await page.keyboard.press("Enter");
    await page.waitForFunction(() => document.getElementById("fixture-collapsible")?.open === true);
    assert.match(await details.innerText(), /Collapsible body v2/);
    assert.equal(await details.locator(".ui-collapsible-content").isVisible(), true);
    await page.keyboard.press("Enter");
    await page.waitForFunction(() => document.getElementById("fixture-collapsible")?.open === false);

    const comboTrigger = region.locator("#fixture-combobox-trigger");
    await comboTrigger.focus();
    await page.keyboard.press("Enter");
    await page.waitForFunction(
      () =>
        document.getElementById("fixture-combobox-panel")?.matches(":popover-open") &&
        document.activeElement?.id === "fixture-combobox-search",
    );
    assert.equal(await comboTrigger.getAttribute("aria-expanded"), "true");
    assert.equal(await region.locator("#fixture-combobox-search").getAttribute("aria-expanded"), "true");
    const comboPanel = page.locator("#fixture-combobox-panel");
    const comboTriggerBox = await comboTrigger.boundingBox();
    const comboPanelBox = await comboPanel.boundingBox();
    assertInsideViewport(comboPanelBox, page.viewportSize(), "combobox panel");
    assert.ok(
      comboPanelBox.y >= comboTriggerBox.y + comboTriggerBox.height - 1,
      "the combobox panel opens below its trigger",
    );

    await page.keyboard.type("tem");
    await page.waitForFunction(() => {
      const options = [...document.querySelectorAll("#fixture-combobox-panel [role='option']")];
      const visible = options.filter((option) => !option.hidden);
      return visible.length === 1 && visible[0].dataset.value === "templ";
    });
    await page.keyboard.press("Enter");
    await page.waitForFunction(() => {
      if (document.getElementById("fixture-combobox-panel")?.matches(":popover-open")) return false;
      const trigger = document.getElementById("fixture-combobox-trigger");
      return trigger?.getAttribute("aria-expanded") === "false" && document.activeElement === trigger;
    });
    assert.equal(await comboTrigger.locator(".ui-combobox-trigger-label").innerText(), "templ");
    assert.equal(await region.locator("#fixture-combobox input.ui-combobox-value").inputValue(), "templ");
    const comboOptions = comboPanel.locator('[role="option"]');
    assert.equal(await comboOptions.filter({ hasText: "templ" }).getAttribute("aria-selected"), "true");
    assert.equal(await comboOptions.filter({ hasText: "Go" }).getAttribute("aria-selected"), "false");

    await page.keyboard.press("ArrowDown");
    await page.waitForFunction(
      () =>
        document.getElementById("fixture-combobox-panel")?.matches(":popover-open") &&
        document.activeElement?.id === "fixture-combobox-search",
    );
    assert.equal(await region.locator("#fixture-combobox-search").inputValue(), "");
    await page.keyboard.type("zzz");
    await page.waitForFunction(() => {
      const empty = document.querySelector("#fixture-combobox-panel .ui-combobox-empty");
      return empty && !empty.hidden;
    });
    assert.equal(await comboPanel.locator(".ui-combobox-empty").isVisible(), true);
    await page.keyboard.press("Escape");
    await page.waitForFunction(() => {
      if (document.getElementById("fixture-combobox-panel")?.matches(":popover-open")) return false;
      const trigger = document.getElementById("fixture-combobox-trigger");
      return trigger?.getAttribute("aria-expanded") === "false" && document.activeElement === trigger;
    });
    assert.equal(
      await comboTrigger.locator(".ui-combobox-trigger-label").innerText(),
      "templ",
      "Escape keeps the selected option",
    );
    assert.equal(await comboTrigger.getAttribute("aria-expanded"), "false");

    await comboTrigger.click();
    await page.waitForFunction(
      () =>
        document.getElementById("fixture-combobox-panel")?.matches(":popover-open") &&
        document.activeElement?.id === "fixture-combobox-search",
    );
    await comboPanel.locator('[role="option"][data-value="go"]').click();
    await page.waitForFunction(() => {
      if (document.getElementById("fixture-combobox-panel")?.matches(":popover-open")) return false;
      const trigger = document.getElementById("fixture-combobox-trigger");
      return trigger?.getAttribute("aria-expanded") === "false" && document.activeElement === trigger;
    });
    assert.equal(await comboTrigger.locator(".ui-combobox-trigger-label").innerText(), "Go");
    assert.equal(await region.locator("#fixture-combobox input.ui-combobox-value").inputValue(), "go");

    const scroll = region.locator("#fixture-scroll");
    await scroll.scrollIntoViewIfNeeded();
    const scrollMetrics = await scroll.evaluate((el) => ({
      clientHeight: el.clientHeight,
      scrollHeight: el.scrollHeight,
      tabIndex: el.tabIndex,
      role: el.getAttribute("role"),
      label: el.getAttribute("aria-label"),
    }));
    assert.ok(scrollMetrics.scrollHeight > scrollMetrics.clientHeight, "the scroll area overflows");
    assert.equal(scrollMetrics.tabIndex, 0);
    assert.equal(scrollMetrics.role, "region");
    assert.equal(scrollMetrics.label, "Fixture scroll area");
    await scroll.focus();
    await page.keyboard.press("PageDown");
    await page.waitForFunction(() => document.getElementById("fixture-scroll")?.scrollTop > 0);

    const resizable = region.locator("#fixture-resizable");
    const panels = resizable.locator(".ui-resizable-panel");
    const handle = resizable.locator(".ui-resizable-handle");
    assert.equal(await panels.count(), 2);
    assert.equal(await handle.count(), 1);
    assert.equal(await handle.getAttribute("role"), "separator");
    assert.equal(await handle.getAttribute("aria-orientation"), "horizontal");
    assert.equal(await handle.getAttribute("aria-valuenow"), "50");
    await resizable.scrollIntoViewIfNeeded();
    const beforeFirst = await panels.nth(0).boundingBox();
    const handleBox = await handle.boundingBox();
    assert.ok(beforeFirst && handleBox, "the resizable panels and handle have layout boxes");
    const handleX = handleBox.x + handleBox.width / 2;
    const handleY = handleBox.y + handleBox.height / 2;
    await page.mouse.move(handleX, handleY);
    await page.mouse.down();
    await page.mouse.move(handleX + 50, handleY, { steps: 5 });
    await page.mouse.up();
    const afterFirst = await panels.nth(0).boundingBox();
    assert.ok(afterFirst.width > beforeFirst.width + 20, "dragging the handle widens the first panel");
    const draggedValue = Number(await handle.getAttribute("aria-valuenow"));
    assert.ok(draggedValue > 50, "dragging updates aria-valuenow");
    assert.equal(await isFocused(handle), true, "the handle takes focus when dragged");

    await page.keyboard.press("ArrowLeft");
    await page.waitForFunction(
      (previous) =>
        Number(document.querySelector("#fixture-resizable .ui-resizable-handle")?.getAttribute("aria-valuenow")) <
        previous,
      draggedValue,
    );
    await page.keyboard.press("Home");
    await page.waitForFunction(
      () => document.querySelector("#fixture-resizable .ui-resizable-handle")?.getAttribute("aria-valuenow") === "20",
    );
    const homeWidth = (await panels.nth(0).boundingBox()).width;
    await page.keyboard.press("End");
    await page.waitForFunction(
      () => document.querySelector("#fixture-resizable .ui-resizable-handle")?.getAttribute("aria-valuenow") === "80",
    );
    const endWidth = (await panels.nth(0).boundingBox()).width;
    assert.ok(endWidth > homeWidth + 20, "End widens the first panel to its limit");
    await region.locator("#fixture-calendar [data-ui-calendar-next]").click();
    await page.waitForFunction(
      () => document.querySelector("#fixture-calendar .ui-calendar-title")?.textContent === "January 2027",
    );
    assert.deepEqual(errors, []);
  } finally {
    await context.close();
  }
});

test("Calendar, DatePicker and ContextMenu work with pointer and keyboard", async () => {
  const { context, page, errors } = await fixturePage({ path: "/primitives" });
  try {
    const region = page.locator("#primitives-region");
    const calendar = region.locator("#fixture-calendar");
    await calendar.scrollIntoViewIfNeeded();
    assert.equal(await calendar.locator(".ui-calendar-title").innerText(), "December 2026");
    assert.equal(
      await calendar.locator('[data-ui-calendar-day="2026-12-18"]').getAttribute("aria-pressed"),
      "true",
      "the selected day starts pressed",
    );

    await calendar.locator("[data-ui-calendar-next]").click();
    await page.waitForFunction(
      () => document.querySelector("#fixture-calendar .ui-calendar-title")?.textContent === "January 2027",
    );
    assert.equal(
      await calendar.locator('[data-ui-calendar-day="2027-01-18"]').getAttribute("aria-pressed"),
      "false",
      "the selection stays with its date after month navigation",
    );
    await calendar.locator("[data-ui-calendar-prev]").click();
    await page.waitForFunction(
      () => document.querySelector("#fixture-calendar .ui-calendar-title")?.textContent === "December 2026",
    );

    await calendar.locator('[data-ui-calendar-day="2026-12-18"]').focus();
    await page.keyboard.press("ArrowRight");
    assert.equal(
      await isFocused(calendar.locator('[data-ui-calendar-day="2026-12-19"]')),
      true,
      "ArrowRight moves to the next day",
    );
    await page.keyboard.press("ArrowDown");
    assert.equal(
      await isFocused(calendar.locator('[data-ui-calendar-day="2026-12-26"]')),
      true,
      "ArrowDown moves to the next week",
    );
    await page.keyboard.press("Home");
    assert.equal(
      await isFocused(calendar.locator('[data-ui-calendar-day="2026-12-20"]')),
      true,
      "Home moves to the first day of the week",
    );
    await page.keyboard.press("End");
    assert.equal(
      await isFocused(calendar.locator('[data-ui-calendar-day="2026-12-26"]')),
      true,
      "End moves to the last day of the week",
    );
    await page.keyboard.press("PageDown");
    await page.waitForFunction(
      () => document.querySelector("#fixture-calendar .ui-calendar-title")?.textContent === "January 2027",
    );
    assert.equal(
      await isFocused(calendar.locator('[data-ui-calendar-day="2027-01-26"]')),
      true,
      "PageDown moves to the same day in the next month",
    );
    await page.keyboard.press("PageUp");
    await page.waitForFunction(
      () => document.querySelector("#fixture-calendar .ui-calendar-title")?.textContent === "December 2026",
    );
    assert.equal(
      await isFocused(calendar.locator('[data-ui-calendar-day="2026-12-26"]')),
      true,
      "PageUp moves back to the previous month",
    );
    await calendar.locator('[data-ui-calendar-day="2026-12-24"]').click();
    assert.equal(
      await calendar.locator('[data-ui-calendar-day="2026-12-24"]').getAttribute("aria-pressed"),
      "true",
      "clicking a day selects it",
    );
    assert.equal(
      await calendar.locator('[data-ui-calendar-day="2026-12-18"]').getAttribute("aria-pressed"),
      "false",
      "clicking a day clears the previous selection",
    );
    assert.equal(await calendar.locator(".ui-calendar-value").inputValue(), "2026-12-24");
    const datePicker = region.locator(".ui-datepicker");
    const dateTrigger = datePicker.locator("#fixture-datepicker-trigger");
    const datePanel = page.locator("#fixture-datepicker-panel");
    await datePicker.scrollIntoViewIfNeeded();
    assert.equal(await dateTrigger.locator(".ui-datepicker-trigger-label").innerText(), "December 18, 2026");
    assert.equal(await datePicker.locator(".ui-datepicker-value").inputValue(), "2026-12-18");
    await page.evaluate(() => {
      window.__datePickerEvents = [];
      const root = document.getElementById("fixture-datepicker-trigger").closest(".ui-datepicker");
      root.addEventListener("ui:datepicker:change", (event) => {
        window.__datePickerEvents.push("picker:" + event.detail.value);
      });
      root.querySelector(".ui-datepicker-value").addEventListener("change", () => {
        window.__datePickerEvents.push("input-change");
      });
    });
    await dateTrigger.focus();
    await page.keyboard.press("Enter");
    await page.waitForFunction(
      () =>
        document.getElementById("fixture-datepicker-panel")?.matches(":popover-open") &&
        document.activeElement?.dataset?.uiCalendarDay === "2026-12-18",
    );
    assert.equal(await dateTrigger.getAttribute("aria-expanded"), "true");
    assertInsideViewport(await datePanel.boundingBox(), page.viewportSize(), "date picker panel");
    await datePanel.locator("[data-ui-calendar-next]").click();
    await page.waitForFunction(
      () =>
        document.querySelector("#fixture-datepicker-calendar .ui-calendar-title")?.textContent === "January 2027",
    );
    await datePanel.locator("[data-ui-calendar-prev]").click();
    await page.waitForFunction(
      () =>
        document.querySelector("#fixture-datepicker-calendar .ui-calendar-title")?.textContent === "December 2026",
    );
    await datePanel.locator('[data-ui-calendar-day="2026-12-24"]').click();
    await page.waitForFunction(() => {
      if (document.getElementById("fixture-datepicker-panel")?.matches(":popover-open")) return false;
      const trigger = document.getElementById("fixture-datepicker-trigger");
      return trigger?.getAttribute("aria-expanded") === "false" && document.activeElement === trigger;
    });
    assert.equal(await dateTrigger.locator(".ui-datepicker-trigger-label").innerText(), "December 24, 2026");
    assert.equal(await datePicker.locator(".ui-datepicker-value").inputValue(), "2026-12-24");
    await page.waitForFunction(() =>
      window.__datePickerEvents?.includes("input-change") && window.__datePickerEvents?.includes("picker:2026-12-24"),
    );
    assert.equal(
      await datePanel.locator('[data-ui-calendar-day="2026-12-24"]').getAttribute("aria-pressed"),
      "true",
      "the chosen day stays selected",
    );
    await page.keyboard.press("Enter");
    await page.waitForFunction(
      () =>
        document.getElementById("fixture-datepicker-panel")?.matches(":popover-open") &&
        document.activeElement?.dataset?.uiCalendarDay === "2026-12-24",
    );
    await page.keyboard.press("ArrowRight");
    assert.equal(
      await isFocused(datePanel.locator('[data-ui-calendar-day="2026-12-25"]')),
      true,
      "ArrowRight moves within the date picker",
    );
    await page.keyboard.press("Enter");
    await page.waitForFunction(() => {
      if (document.getElementById("fixture-datepicker-panel")?.matches(":popover-open")) return false;
      const trigger = document.getElementById("fixture-datepicker-trigger");
      return trigger?.getAttribute("aria-expanded") === "false" && document.activeElement === trigger;
    });
    assert.equal(await dateTrigger.locator(".ui-datepicker-trigger-label").innerText(), "December 25, 2026");
    assert.equal(await datePicker.locator(".ui-datepicker-value").inputValue(), "2026-12-25");
    await page.keyboard.press("Enter");
    await page.waitForFunction(() => document.getElementById("fixture-datepicker-panel")?.matches(":popover-open"));
    await page.keyboard.press("Escape");
    await page.waitForFunction(
      () =>
        !document.getElementById("fixture-datepicker-panel")?.matches(":popover-open") &&
        document.activeElement === document.getElementById("fixture-datepicker-trigger"),
    );
    assert.equal(await dateTrigger.locator(".ui-datepicker-trigger-label").innerText(), "December 25, 2026");
    assert.equal(await datePicker.locator(".ui-datepicker-value").inputValue(), "2026-12-25");

    const area = region.locator(".ui-context-menu").filter({ hasText: /^Right-click area/ });
    const menu = region.locator('[role="menu"][aria-label="Fixture actions"]');
    const enabledItems = menu.locator('[role="menuitem"]:not([aria-disabled="true"])');
    const duplicate = enabledItems.filter({ hasText: "Duplicate" });
    const archive = enabledItems.filter({ hasText: "Archive" });
    const remove = enabledItems.filter({ hasText: "Delete" });
    await area.scrollIntoViewIfNeeded();
    const areaBox = await area.boundingBox();
    const clickX = areaBox.x + areaBox.width / 2;
    const clickY = areaBox.y + areaBox.height / 2;
    await page.mouse.click(clickX, clickY, { button: "right" });
    await page.waitForFunction(
      () =>
        document
          .querySelector('#primitives-region [role="menu"][aria-label="Fixture actions"]')
          ?.matches(":popover-open") &&
        document.activeElement?.matches('[role="menuitem"]') &&
        document.activeElement?.textContent?.includes("Duplicate"),
    );
    const viewport = page.viewportSize();
    const menuBox = await menu.boundingBox();
    assertInsideViewport(menuBox, viewport, "context menu");
    const expectedX = Math.max(8, Math.min(clickX, viewport.width - 8 - menuBox.width));
    const expectedY = Math.max(8, Math.min(clickY, viewport.height - 8 - menuBox.height));
    assert.ok(
      Math.abs(menuBox.x - expectedX) <= 1 && Math.abs(menuBox.y - expectedY) <= 1,
      `context menu opens at the pointer: box=${JSON.stringify(menuBox)} expected=(${expectedX}, ${expectedY})`,
    );
    await page.keyboard.press("ArrowDown");
    assert.equal(await isFocused(archive), true, "ArrowDown moves to the next enabled context menu item");
    await page.keyboard.press("End");
    assert.equal(await isFocused(remove), true, "End moves to the last context menu item");
    await page.keyboard.press("Home");
    assert.equal(await isFocused(duplicate), true, "Home moves to the first context menu item");
    await page.keyboard.press("Escape");
    await page.waitForFunction(
      () =>
        !document
          .querySelector('#primitives-region [role="menu"][aria-label="Fixture actions"]')
          ?.matches(":popover-open") && document.activeElement?.classList.contains("ui-context-menu"),
    );
    assert.equal(await isFocused(area), true, "Escape returns focus to the context menu area");
    await area.focus();
    await page.keyboard.press("Shift+F10");
    await page.waitForFunction(
      () =>
        document
          .querySelector('#primitives-region [role="menu"][aria-label="Fixture actions"]')
          ?.matches(":popover-open") &&
        document.activeElement?.matches('[role="menuitem"]') &&
        document.activeElement?.textContent?.includes("Duplicate"),
    );
    assertInsideViewport(await menu.boundingBox(), viewport, "keyboard context menu");
    await archive.click();
    await page.waitForFunction(
      () =>
        !document
          .querySelector('#primitives-region [role="menu"][aria-label="Fixture actions"]')
          ?.matches(":popover-open") && document.activeElement?.classList.contains("ui-context-menu"),
    );
    assert.equal(await isFocused(area), true, "choosing a context menu item returns focus to the area");

    await page.keyboard.press("Shift+F10");
    await page.waitForFunction(
      () =>
        document
          .querySelector('#primitives-region [role="menu"][aria-label="Fixture actions"]')
          ?.matches(":popover-open") &&
        document.activeElement?.matches('[role="menuitem"]') &&
        document.activeElement?.textContent?.includes("Duplicate"),
    );
    await page.keyboard.press("Tab");
    await page.waitForFunction(
      () =>
        !document
          .querySelector('#primitives-region [role="menu"][aria-label="Fixture actions"]')
          ?.matches(":popover-open") && !document.activeElement?.closest(".ui-context-menu-panel"),
    );
    assert.equal(await isFocused(area), false, "Tab moves focus out of the context menu area");

    await area.focus();
    await page.keyboard.press("Shift+F10");
    await page.waitForFunction(
      () =>
        document
          .querySelector('#primitives-region [role="menu"][aria-label="Fixture actions"]')
          ?.matches(":popover-open") &&
        document.activeElement?.matches('[role="menuitem"]') &&
        document.activeElement?.textContent?.includes("Duplicate"),
    );
    await archive.click({ modifiers: ["Control"] });
    await page.waitForFunction(
      () =>
        !document
          .querySelector('#primitives-region [role="menu"][aria-label="Fixture actions"]')
          ?.matches(":popover-open") && document.activeElement?.classList.contains("ui-context-menu"),
    );
    assert.equal(await isFocused(area), true, "a modified item click closes the menu and returns focus");

    const secondaryArea = region
      .locator(".ui-context-menu")
      .filter({ hasText: "Second right-click area" });
    assert.equal(await secondaryArea.getAttribute("tabindex"), "-1");
    assert.equal(await secondaryArea.evaluate((el) => el.tabIndex), -1, "Attrs tabindex overrides the default");
    await area.focus();
    await page.keyboard.press("Shift+F10");
    await page.waitForFunction(() =>
      document
        .querySelector('#primitives-region [role="menu"][aria-label="Fixture actions"]')
        ?.matches(":popover-open"),
    );
    await secondaryArea.focus();
    await page.keyboard.press("Shift+F10");
    await page.waitForFunction(() => {
      const first = document.querySelector(
        '#primitives-region [role="menu"][aria-label="Fixture actions"]',
      );
      const second = document.querySelector(
        '#primitives-region [role="menu"][aria-label="Fixture secondary actions"]',
      );
      return (
        !first?.matches(":popover-open") &&
        second?.matches(":popover-open") &&
        document.activeElement?.matches('[role="menuitem"]') &&
        document.activeElement?.textContent?.includes("Pin")
      );
    });
    await page.keyboard.press("Escape");
    await page.waitForFunction(() => {
      const second = document.querySelector(
        '#primitives-region [role="menu"][aria-label="Fixture secondary actions"]',
      );
      return (
        !second?.matches(":popover-open") &&
        document.activeElement?.textContent?.includes("Second right-click area")
      );
    });
    assert.equal(await isFocused(secondaryArea), true, "Escape returns focus to the overridden area");
    assert.deepEqual(errors, []);
  } finally {
    await context.close();
  }
});

test("Chart primitive draws interactive area, line and bar charts with Chart.js", async () => {
  const { context, page, errors } = await demoPage({
    path: "/blocks",
    viewport: { width: 1280, height: 1400 },
  });
  try {
    const ids = ["chart-area-demo", "chart-line-demo", "chart-bar-demo"];
    await page.waitForFunction((chartIds) => {
      return chartIds.every((id) => {
        const canvas = document.querySelector(`#${id} canvas`);
        return Boolean(canvas && window.Chart?.getChart(canvas));
      });
    }, ids);

    const configs = await page.evaluate((chartIds) => {
      return chartIds.map((id) => {
        const canvas = document.querySelector(`#${id} canvas`);
        const chart = window.Chart.getChart(canvas);
        return {
          id,
          type: chart.config.type,
          labels: chart.data.labels,
          datasets: chart.data.datasets.map((dataset) => ({
            label: dataset.label,
            data: dataset.data,
            backgroundColor: dataset.backgroundColor,
            borderColor: dataset.borderColor,
            pointBackgroundColor: dataset.pointBackgroundColor,
            segments:
              typeof dataset.segment?.borderColor === "function"
                ? [0, 1, 2, 3, 4].map((index) =>
                    dataset.segment.borderColor({ p0DataIndex: index, p1DataIndex: index + 1 }),
                  )
                : null,
          })),
          legend: chart.options.plugins.legend.display,
          mode: chart.options.interaction.mode,
          intersect: chart.options.interaction.intersect,
        };
      });
    }, ids);
    assert.deepEqual(configs.map((chart) => chart.type), ["line", "line", "bar"]);
    assert.deepEqual(configs[0].labels, ["January", "February", "March", "April", "May", "June"]);
    assert.deepEqual(configs[0].datasets.map(({ label, data }) => ({ label, data })), [
      { label: "Desktop", data: [186, 305, 237, 73, 209, 214] },
      { label: "Mobile", data: [80, 200, 120, 190, 130, 140] },
    ]);
    assert.match(configs[0].datasets[0].borderColor, /^rgba\(/);
    assert.equal(configs[0].datasets[0].pointBackgroundColor.length, 6, "Area points get one color each");
    assert.deepEqual(
      configs[0].datasets[0].segments,
      configs[0].datasets[0].pointBackgroundColor.slice(0, 5),
      "Area line segments take the color of their starting point",
    );
    assert.equal(new Set(configs[0].datasets[0].segments).size, 4, "Area line segments use the point colors");
    assert.equal(configs[0].datasets[1].segments, null, "Series without per-point colors keep the plain line");
    assert.deepEqual(configs[2].datasets.map(({ label, data }) => ({ label, data })), [
      { label: "New", data: [320, 410, 380, 520] },
      { label: "Returning", data: [210, 260, 300, 340] },
    ]);
    assert.equal(configs[2].datasets[0].backgroundColor.length, 4, "Bar items get one color each");
    assert.equal(new Set(configs[2].datasets[0].backgroundColor).size, 4, "Bar item colors resolve from tokens");
    assert.match(configs[2].datasets[1].backgroundColor, /^rgba\(/);
    assert.notEqual(configs[2].datasets[0].backgroundColor[0], configs[2].datasets[1].backgroundColor);
    for (const chart of configs) {
      assert.equal(chart.legend, true, "Chart.js shows its legend for multiple series");
      assert.equal(chart.mode, "index");
      assert.equal(chart.intersect, false);
    }
    const dashboardChart = await page.evaluate(() => {
      const canvas = document.querySelector(".ui-block-dashboard .ui-block-chart canvas");
      return {
        count: document.querySelectorAll(".ui-block-dashboard .ui-block-chart canvas").length,
        ready: Boolean(canvas && window.Chart?.getChart(canvas)),
      };
    });
    assert.deepEqual(dashboardChart, { count: 1, ready: true }, "Dashboard draws its chart with Chart.js");

    await page.waitForFunction(() =>
      ["chart-stacked-demo", "chart-negative-demo", "chart-percent-demo"].every((id) =>
        Boolean(window.Chart?.getChart(document.querySelector(`#${id} canvas`))),
      ),
    );
    const chartStates = await page.evaluate(() => {
      const draw = (pattern) => {
        const target = document.createElement("canvas");
        target.width = 20;
        target.height = 20;
        const ctx = target.getContext("2d");
        ctx.fillStyle = pattern;
        ctx.fillRect(0, 0, 20, 20);
        return Array.from(ctx.getImageData(0, 0, 20, 20).data).join(",");
      };
      const compact = (value) =>
        new Intl.NumberFormat(undefined, { notation: "compact", maximumFractionDigits: 1 }).format(value);
      const number = (value) =>
        new Intl.NumberFormat(undefined, { maximumFractionDigits: 2 }).format(value);
      const bar = window.Chart.getChart(document.querySelector("#chart-bar-demo canvas"));
      const stacked = window.Chart.getChart(document.querySelector("#chart-stacked-demo canvas"));
      const first = stacked.data.datasets[0];
      const second = stacked.data.datasets[1];
      const loading = document.querySelector("#chart-loading-demo");
      const empty = document.querySelector("#chart-empty-demo");
      const stackedTable = document.getElementById(
        document.querySelector("#chart-stacked-demo canvas").getAttribute("aria-describedby"),
      );
      const line = window.Chart.getChart(document.querySelector("#chart-line-demo canvas"));
      const areaChart = window.Chart.getChart(document.querySelector("#chart-area-demo canvas"));
      const percent = window.Chart.getChart(document.querySelector("#chart-percent-demo canvas"));
      const negative = window.Chart.getChart(document.querySelector("#chart-negative-demo canvas"));
      return {
        barTick: bar.options.scales.y.ticks.callback(320),
        barTickSuffix: bar.options.scales.y.ticks.callback(1234.5) === `${number(1234.5)} users`,
        stackedType: stacked.config.type,
        stackedIndexAxis: stacked.options.indexAxis,
        stackedX: stacked.options.scales.x.stacked,
        stackedY: stacked.options.scales.y.stacked,
        stackedLegend: stacked.options.plugins.legend.position,
        stackedLegendShown: stacked.options.plugins.legend.display,
        stackedCompact: stacked.options.scales.x.ticks.callback(1200),
        stackedCompactExpected: `$${compact(1200)}`,
        stackedNumber: stacked.options.scales.x.ticks.callback(1234.5),
        stackedNumberExpected: `$${compact(1234.5)}`,
        stackedHoverPattern:
          first.hoverBackgroundColor.every((style) => style instanceof CanvasPattern) &&
          first.hoverBackgroundColor[0] !== first.backgroundColor[0],
        stackedCaption: stackedTable?.querySelector("caption")?.textContent,
        stackedDescribedBy: stackedTable?.tagName,
        stackedDescribedRows: stackedTable?.querySelectorAll("tbody tr").length,
        lineLegend: line.options.plugins.legend.position,
        linePatterns: line.data.datasets[1].pointBackgroundColor.every(
          (color) => color instanceof CanvasPattern,
        ),
        linePatternRadius: line.data.datasets[1].pointRadius,
        linePlainPoints: typeof line.data.datasets[0].pointBackgroundColor === "string",
        areaFillPattern: areaChart.data.datasets[1].backgroundColor instanceof CanvasPattern,
        areaPlainFill: typeof areaChart.data.datasets[0].backgroundColor === "string",
        areaPatternRadius: areaChart.data.datasets[1].pointRadius,
        percentTick: percent.options.scales.y.ticks.callback(50),
        percentTickExpected: `${number(50)}%`,
        percentLegend: percent.options.plugins.legend.position,
        negativeValues: negative.data.datasets[0].data,
        negativeMin: negative.scales.y.min,
        negativeMax: negative.scales.y.max,
        negativeLabel: negative.options.plugins.tooltip.callbacks.label({
          dataset: { label: "Profit" },
          parsed: { y: -800 },
        }),
        negativeLabelExpected: ` Profit: $${compact(-800)}`,
        negativeTotal: negative.options.plugins.tooltip.callbacks.footer([
          { parsed: { y: -800 } },
          { parsed: { y: 300 } },
        ]),
        negativeTotalExpected: `Total: $${compact(-500)}`,
        negativeTable: [...document.querySelectorAll("#chart-negative-demo tbody tr")].map((row) =>
          [...row.querySelectorAll("td")].map((cell) => cell.textContent.trim()),
        ),
        patternStyles: [first.backgroundColor, second.backgroundColor].every(
          (styles) =>
            Array.isArray(styles) &&
            styles.length === 3 &&
            styles.every((style) => style instanceof CanvasPattern),
        ),
        perPointPatterns: first.backgroundColor[0] !== first.backgroundColor[1],
        stripesMatch: first.backgroundColor[0] === second.backgroundColor[1],
        dotsMatch: first.backgroundColor[1] === second.backgroundColor[0],
        stripesDifferFromDots: draw(first.backgroundColor[0]) !== draw(first.backgroundColor[1]),
        loadingRole: loading.querySelector(".ui-block-chart-loading")?.getAttribute("role"),
        loadingText: loading.querySelector(".ui-block-chart-loading-text")?.textContent,
        loadingCanvas: loading.querySelector("canvas") !== null,
        emptyText: empty.querySelector(".ui-block-chart-empty")?.textContent,
        emptyCanvas: empty.querySelector("canvas") !== null,
      };
    });
    assert.equal(chartStates.barTick, "320 users");
    assert.equal(chartStates.barTickSuffix, true);
    assert.equal(chartStates.stackedType, "bar");
    assert.equal(chartStates.stackedIndexAxis, "y");
    assert.equal(chartStates.stackedX, true);
    assert.equal(chartStates.stackedY, true);
    assert.equal(chartStates.stackedLegend, "top");
    assert.equal(chartStates.stackedLegendShown, true);
    assert.equal(chartStates.stackedCompact, chartStates.stackedCompactExpected);
    assert.equal(chartStates.stackedNumber, chartStates.stackedNumberExpected);
    assert.equal(chartStates.stackedHoverPattern, true, "Patterned bars get a patterned hover fill");
    assert.equal(chartStates.stackedDescribedBy, "TABLE", "The canvas points to its hidden table");
    assert.equal(chartStates.stackedDescribedRows, 3, "The described table holds every data row");
    assert.match(
      chartStates.stackedCaption,
      /Patterns: Online: January stripes, February dots, March stripes/,
      "The hidden table caption names the patterns",
    );
    assert.equal(chartStates.lineLegend, "right");
    assert.equal(chartStates.linePatterns, true, "Line points use patterns");
    assert.equal(chartStates.linePatternRadius, 5);
    assert.equal(chartStates.linePlainPoints, true);
    assert.equal(chartStates.areaFillPattern, true, "Area fills use patterns");
    assert.equal(chartStates.areaPlainFill, true);
    assert.equal(chartStates.areaPatternRadius, 5);
    assert.equal(chartStates.percentTick, chartStates.percentTickExpected);
    assert.equal(chartStates.percentLegend, "left");
    assert.deepEqual(chartStates.negativeValues, [1200, -800, 1500]);
    assert.ok(
      chartStates.negativeMin < 0 && chartStates.negativeMax > 0,
      "Negative values draw below zero",
    );
    assert.equal(chartStates.negativeLabel, chartStates.negativeLabelExpected);
    assert.equal(chartStates.negativeTotal, chartStates.negativeTotalExpected);
    assert.deepEqual(chartStates.negativeTable[1], ["February", "-800", "300"]);
    assert.equal(chartStates.patternStyles, true, "Bar fills use canvas patterns");
    assert.equal(chartStates.perPointPatterns, true, "Per-point patterns differ on one series");
    assert.equal(chartStates.stripesMatch, true, "Matching stripe points share one pattern");
    assert.equal(chartStates.dotsMatch, true, "Matching dot points share one pattern");
    assert.equal(chartStates.stripesDifferFromDots, true, "Stripes and dots paint differently");
    assert.equal(chartStates.loadingRole, "status");
    assert.equal(chartStates.loadingText, "Loading chart…");
    assert.equal(chartStates.loadingCanvas, false);
    assert.equal(chartStates.emptyText, "No sales for this period.");
    assert.equal(chartStates.emptyCanvas, false);

    const area = page.locator("#chart-area-demo");
    await area.scrollIntoViewIfNeeded();
    const canvas = area.locator("canvas");
    assert.equal(await canvas.getAttribute("role"), "img");
    assert.match(await canvas.getAttribute("aria-label"), /Area chart/);
    const point = await page.evaluate(() => {
      const canvas = document.querySelector("#chart-area-demo canvas");
      const chart = window.Chart.getChart(canvas);
      const rect = canvas.getBoundingClientRect();
      const x = chart.scales.x.getPixelForValue(2);
      const y = (chart.chartArea.top + chart.chartArea.bottom) / 2;
      return {
        x: rect.left + x * (rect.width / chart.width),
        y: rect.top + y * (rect.height / chart.height),
      };
    });
    await page.mouse.move(point.x, point.y);
    await page.waitForFunction(() => {
      const chart = window.Chart.getChart(document.querySelector("#chart-area-demo canvas"));
      return chart?.tooltip?.getActiveElements().length === 2;
    });
    const tooltip = await page.evaluate(() => {
      const chart = window.Chart.getChart(document.querySelector("#chart-area-demo canvas"));
      const points = chart.tooltip.dataPoints ?? [];
      return {
        title: points[0]?.label,
        labels: points.map((item) => item.dataset.label),
        values: points.map((item) => item.parsed.y),
        total: chart.options.plugins.tooltip.callbacks.footer(points),
      };
    });
    assert.equal(tooltip.title, "March");
    assert.deepEqual(tooltip.labels, ["Desktop", "Mobile"]);
    assert.deepEqual(tooltip.values, [237, 120]);
    assert.match(tooltip.total, /357/);

    const loadButton = page.locator("#chart-load-demo-btn");
    await loadButton.scrollIntoViewIfNeeded();
    await loadButton.click();
    await page.waitForFunction(() => {
      const canvas = document.querySelector("#chart-loading-demo canvas");
      return Boolean(canvas && window.Chart?.getChart(canvas));
    });
    const loadedChart = await page.evaluate(() => {
      const figure = document.querySelector("#chart-loading-demo");
      const chart = window.Chart.getChart(figure.querySelector("canvas"));
      return {
        title: figure.querySelector(".ui-block-chart-title")?.textContent,
        loading: figure.querySelector(".ui-block-chart-loading") !== null,
        datasets: chart.data.datasets.map((dataset) => dataset.label),
      };
    });
    assert.equal(loadedChart.title, "Loaded chart");
    assert.equal(loadedChart.loading, false);
    assert.deepEqual(loadedChart.datasets, ["New", "Returning"]);

    const lightColor = await page.evaluate(() => {
      const chart = window.Chart.getChart(document.querySelector("#chart-area-demo canvas"));
      return chart.options.plugins.legend.labels.color;
    });
    const themeSwitch = page.locator("input[data-ui-theme]").first();
    await themeSwitch.focus();
    await page.keyboard.press("Space");
    await page.waitForFunction(() => document.documentElement.classList.contains("ui-dark"));
    await page.waitForFunction((color) => {
      const chart = window.Chart.getChart(document.querySelector("#chart-area-demo canvas"));
      return chart && chart.options.plugins.legend.labels.color !== color;
    }, lightColor);
    assert.deepEqual(errors, []);
  } finally {
    await context.close();
  }
});

test("Chart data table is visible when JavaScript is off", async () => {
  const context = await browser.newContext({
    javaScriptEnabled: false,
    viewport: { width: 1280, height: 1200 },
  });
  const page = await context.newPage();
  try {
    await page.goto(`${baseURL}/charts`, { waitUntil: "load" });
    const chart = page.locator("#chart-neg-area");
    await expect(chart.locator(".ui-block-chart-canvas")).toBeHidden();
    const table = chart.locator(".ui-block-chart-table");
    await expect(table).toBeVisible();
    await expect(table.locator("caption")).toHaveText("Negative chart-neg-area");
    await expect(table.locator("tbody tr").nth(1).locator("td")).toHaveText(["Feb", "-4", "3"]);
    const box = await table.boundingBox();
    assert.ok(box && box.width > 100 && box.height > 50, "The data table takes up space on the page");
    await expect(chart.locator("canvas")).toHaveText("Chart requires JavaScript.");
  } finally {
    await context.close();
  }
});

test("Chart error state shows a message and retries through htmx", async () => {
  const { context, page, errors } = await fixturePage({ path: "/charts" });
  try {
    const chart = page.locator("#chart-error-swap-demo");
    await expect(chart.locator(".ui-block-chart-loading")).toBeVisible();
    await page.locator("#chart-error-load-btn").click();
    const alert = chart.locator(".ui-block-chart-error");
    await expect(alert).toBeVisible();
    await expect(alert).toContainText("Could not load chart data.");
    await expect(chart.locator("canvas")).toHaveCount(0);
    await expect(chart.locator(".ui-block-chart-table")).toHaveCount(0);
    await expect(alert.locator("#chart-retry-btn")).toHaveText("Try again");
    await alert.locator("#chart-retry-btn").click();
    await page.waitForFunction(() => {
      const canvas = document.querySelector("#chart-error-swap-demo canvas");
      return Boolean(canvas && window.Chart?.getChart(canvas));
    });
    const recovered = await page.evaluate(() => {
      const figure = document.querySelector("#chart-error-swap-demo");
      const chart = window.Chart.getChart(figure.querySelector("canvas"));
      return {
        title: figure.querySelector(".ui-block-chart-title")?.textContent,
        values: chart.data.datasets.map((dataset) => dataset.data),
      };
    });
    assert.equal(recovered.title, "Recovered chart");
    assert.equal(await chart.locator(".ui-block-chart-error").count(), 0);
    assert.deepEqual(recovered.values, [[3, 5]]);
    assert.deepEqual(errors, []);
  } finally {
    await context.close();
  }
});

test("Chart negative values draw below the zero baseline in every variant", async () => {
  const cases = [
    { id: "chart-neg-area", type: "line", stacked: true, horizontal: false },
    { id: "chart-neg-line", type: "line", stacked: false, horizontal: false },
    { id: "chart-neg-line-stacked", type: "line", stacked: true, horizontal: false },
    { id: "chart-neg-bar", type: "bar", stacked: false, horizontal: false },
    { id: "chart-neg-bar-stacked", type: "bar", stacked: true, horizontal: false },
    { id: "chart-neg-bar-horizontal", type: "bar", stacked: false, horizontal: true },
    { id: "chart-neg-bar-horizontal-stacked", type: "bar", stacked: true, horizontal: true },
  ];
  const { context, page, errors } = await fixturePage({
    path: "/charts",
    viewport: { width: 1280, height: 1400 },
  });
  try {
    await page.waitForFunction((ids) => {
      return ids.every((id) => {
        const canvas = document.querySelector(`#${id} canvas`);
        return Boolean(canvas && window.Chart?.getChart(canvas));
      });
    }, cases.map((item) => item.id));

    const charts = await page.evaluate(
      (items) => {
        const number = (value) =>
          new Intl.NumberFormat(undefined, { maximumFractionDigits: 2 }).format(value);
        return items.map((item) => {
          const figure = document.querySelector(`#${item.id}`);
          const chart = window.Chart.getChart(figure.querySelector("canvas"));
          const horizontal = item.horizontal;
          const valueScale = horizontal ? chart.scales.x : chart.scales.y;
          const zero = valueScale.getPixelForValue(0);
          const minPixel = valueScale.getPixelForValue(valueScale.min);
          const maxPixel = valueScale.getPixelForValue(valueScale.max);
          const point = chart
            .getDatasetMeta(0)
            .data[1]
            .getProps(["x", "y", "base"], true);
          const callbacks = chart.options.plugins.tooltip.callbacks;
          const parsed = (value) => (horizontal ? { x: value } : { y: value });
          const rows = [...figure.querySelectorAll("table tbody tr")].map((row) =>
            [...row.querySelectorAll("td")].map((cell) => cell.textContent.trim()),
          );
          return {
            id: item.id,
            type: chart.config.type,
            indexAxis: chart.config.type === "bar" ? chart.options.indexAxis : null,
            stacked: chart.options.scales[horizontal ? "x" : "y"].stacked,
            values: chart.data.datasets.map((dataset) => dataset.data),
            min: valueScale.min,
            max: valueScale.max,
            zeroInside: zero > Math.min(minPixel, maxPixel) && zero < Math.max(minPixel, maxPixel),
            negativeSide: horizontal ? point.x < zero : point.y > zero,
            barBaseAtZero:
              chart.config.type === "bar" ? Math.abs(point.base - zero) <= 0.5 : null,
            label: callbacks.label({ dataset: { label: "A" }, parsed: parsed(-4) }),
            labelExpected: ` A: ${number(-4)}`,
            total: callbacks.footer([{ parsed: parsed(-4) }, { parsed: parsed(3) }]),
            totalExpected: `Total: ${number(-1)}`,
            rows,
          };
        });
      },
      cases,
    );

    for (let i = 0; i < cases.length; i++) {
      const expected = cases[i];
      const chart = charts[i];
      assert.equal(chart.type, expected.type, `${expected.id} type`);
      if (expected.type === "bar") {
        assert.equal(chart.indexAxis, expected.horizontal ? "y" : "x", `${expected.id} axis`);
      }
      assert.equal(chart.stacked, expected.stacked, `${expected.id} stacked`);
      assert.deepEqual(chart.values, [[6, -4, 5], [2, 3, -1]], `${expected.id} keeps negative data`);
      assert.ok(chart.min < 0 && chart.max > 0, `${expected.id} includes zero in its value range`);
      assert.equal(chart.zeroInside, true, `${expected.id} puts the zero baseline inside the plot`);
      assert.equal(chart.negativeSide, true, `${expected.id} draws the negative value away from zero`);
      if (expected.type === "bar") {
        assert.equal(chart.barBaseAtZero, true, `${expected.id} starts bars at the zero baseline`);
      }
      assert.equal(chart.label, chart.labelExpected, `${expected.id} tooltip label is signed`);
      assert.equal(chart.total, chart.totalExpected, `${expected.id} tooltip total is signed`);
      assert.deepEqual(chart.rows[1], ["Feb", "-4", "3"], `${expected.id} hidden table keeps signs`);
    }
    assert.deepEqual(errors, []);
  } finally {
    await context.close();
  }
});

test("Navbar mobile menu opens the drawer with links, actions, dropdown and theme toggle", async () => {
  const { context, page, errors } = await demoPage({
    path: "/blocks",
    viewport: { width: 390, height: 844 },
  });
  try {
    assert.match(await page.locator("#navbar-simple-demo").getAttribute("class"), /ui-block-navbar-simple/);
    assert.match(await page.locator("#navbar-centered-demo").getAttribute("class"), /ui-block-navbar-centered/);
    assert.match(await page.locator("#navbar-action-bar-demo").getAttribute("class"), /ui-block-navbar-action-bar/);

    const navbar = page.locator("#navbar-simple-demo");
    await navbar.scrollIntoViewIfNeeded();
    const breadcrumb = navbar.locator(".ui-block-navbar-breadcrumb nav.ui-breadcrumb");
    assert.equal(await breadcrumb.isVisible(), true, "the breadcrumb trail stays visible below the bar");
    assert.match(await breadcrumb.innerText(), /Home/);
    assert.match(await breadcrumb.innerText(), /Navbar/);
    assert.equal(await navbar.locator(".ui-block-navbar-links").isVisible(), false, "links stay in the mobile drawer");
    assert.equal(await navbar.locator(".ui-block-navbar-actions").isVisible(), false, "bar actions stay in the mobile drawer");
    const trigger = navbar.locator(".ui-block-navbar-trigger button");
    assert.equal(await trigger.isVisible(), true, "the Menu button is visible at a narrow width");
    assert.match(await trigger.innerText(), /Menu/);
    const drawerId = await trigger.getAttribute("commandfor");
    assert.match(drawerId, /^navbar-menu-\d+$/);
    assert.equal(await trigger.getAttribute("aria-controls"), drawerId);
    assert.equal(await trigger.getAttribute("aria-haspopup"), "dialog");

    await trigger.focus();
    await page.keyboard.press("Enter");
    await page.waitForFunction(
      (id) => {
        const drawer = document.getElementById(id);
        if (!drawer?.open) return false;
        const rect = drawer.getBoundingClientRect();
        return rect.left >= -1 && rect.right <= window.innerWidth + 1;
      },
      drawerId,
    );
    const drawer = page.locator(`#${drawerId}`);
    assertInsideViewport(await drawer.boundingBox(), page.viewportSize(), "navbar mobile drawer");
    assert.equal(await drawer.locator("nav.ui-block-navbar-mobile-nav").isVisible(), true);
    assert.match(await drawer.innerText(), /Product/);
    assert.match(await drawer.innerText(), /Get started/);
    const themeSwitch = drawer.locator('input[data-ui-theme]');
    assert.equal(await themeSwitch.count(), 1);
    assert.equal(await themeSwitch.isChecked(), false);
    await themeSwitch.focus();
    await page.keyboard.press("Space");
    await page.waitForFunction(() => document.documentElement.classList.contains("ui-dark"));
    assert.match(await page.evaluate(() => document.cookie), /ui-theme=dark/);
    assert.equal(await themeSwitch.isChecked(), true);

    const mobileMenuTrigger = drawer.locator(".ui-block-navbar-mobile-actions > .ui-dropdown-anchor button");
    assert.equal(await mobileMenuTrigger.isVisible(), true, "the account menu button shows in the drawer");
    assert.match(await mobileMenuTrigger.innerText(), /Account/);
    const mobileMenuId = await mobileMenuTrigger.getAttribute("commandfor");
    assert.match(mobileMenuId, /^navbar-actions-\d+$/);
    assert.equal(await mobileMenuTrigger.getAttribute("aria-controls"), mobileMenuId);
    assert.equal(await mobileMenuTrigger.getAttribute("aria-haspopup"), "menu");
    assert.equal(await mobileMenuTrigger.getAttribute("aria-expanded"), "false");
    await mobileMenuTrigger.focus();
    await page.keyboard.press("Enter");
    await page.waitForFunction(
      (id) => {
        const menu = document.getElementById(id);
        const trigger = document.querySelector(`[commandfor="${id}"][command="toggle-popover"]`);
        return menu?.matches(":popover-open") && trigger?.getAttribute("aria-expanded") === "true";
      },
      mobileMenuId,
    );
    const mobileMenu = page.locator(`#${mobileMenuId}`);
    assert.match(await mobileMenu.innerText(), /Profile/);
    assert.match(await mobileMenu.innerText(), /Sign out/);
    assertInsideViewport(await mobileMenu.boundingBox(), page.viewportSize(), "navbar mobile menu");
    await page.keyboard.press("ArrowDown");
    const mobileProfileItem = mobileMenu.locator('[role="menuitem"]').filter({ hasText: "Profile" });
    assert.equal(await isFocused(mobileProfileItem), true, "ArrowDown focuses the first menu item inside the drawer");
    await page.keyboard.press("Escape");
    await page.waitForFunction(
      (id) => {
        if (document.getElementById(id)?.matches(":popover-open")) return false;
        const trigger = document.querySelector(`[commandfor="${id}"][command="toggle-popover"]`);
        return trigger?.getAttribute("aria-expanded") === "false" && document.activeElement === trigger;
      },
      mobileMenuId,
    );
    assert.equal(await mobileMenuTrigger.getAttribute("aria-expanded"), "false");
    assert.equal(await isFocused(mobileMenuTrigger), true, "Escape returns focus to the mobile menu button");
    assert.equal(await drawer.evaluate((el) => el.open), true, "the first Escape closes only the menu");

    await page.keyboard.press("Escape");
    await page.waitForFunction((id) => document.getElementById(id)?.open === false, drawerId);
    assert.equal(await isFocused(trigger), true, "Escape returns focus to the Menu button");

    await page.setViewportSize({ width: 1280, height: 1200 });
    await navbar.scrollIntoViewIfNeeded();
    assert.equal(await navbar.locator(".ui-block-navbar-links").isVisible(), true, "links show in the bar at a wide width");
    assert.equal(await navbar.locator(".ui-block-navbar-trigger button").isVisible(), false, "the Menu button hides at a wide width");
    assert.equal(await navbar.locator(".ui-block-navbar-breadcrumb").isVisible(), true, "the breadcrumb trail stays visible at a wide width");
    const desktopMenuTrigger = navbar.locator(".ui-block-navbar-actions > .ui-dropdown-anchor button");
    assert.equal(await desktopMenuTrigger.isVisible(), true, "the account menu button shows in the bar at a wide width");
    const desktopMenuId = await desktopMenuTrigger.getAttribute("commandfor");
    assert.match(desktopMenuId, /^navbar-actions-\d+$/);
    assert.notEqual(desktopMenuId, mobileMenuId, "desktop and mobile menus use distinct ids");
    assert.equal(await desktopMenuTrigger.getAttribute("aria-expanded"), "false");
    await desktopMenuTrigger.focus();
    await page.keyboard.press("Enter");
    await page.waitForFunction(
      (id) => {
        const menu = document.getElementById(id);
        const trigger = document.querySelector(`[commandfor="${id}"][command="toggle-popover"]`);
        return menu?.matches(":popover-open") && trigger?.getAttribute("aria-expanded") === "true";
      },
      desktopMenuId,
    );
    const desktopMenu = page.locator(`#${desktopMenuId}`);
    assert.match(await desktopMenu.innerText(), /Profile/);
    await assertMenuBelowTrigger(desktopMenuTrigger, desktopMenu, "navbar desktop menu");
    await page.keyboard.press("Escape");
    await page.waitForFunction(
      (id) => {
        if (document.getElementById(id)?.matches(":popover-open")) return false;
        const trigger = document.querySelector(`[commandfor="${id}"][command="toggle-popover"]`);
        return trigger?.getAttribute("aria-expanded") === "false" && document.activeElement === trigger;
      },
      desktopMenuId,
    );
    assert.equal(await desktopMenuTrigger.getAttribute("aria-expanded"), "false");
    assert.equal(await isFocused(desktopMenuTrigger), true, "Escape returns focus to the desktop menu button");
    assert.deepEqual(errors, []);
  } finally {
    await context.close();
  }
});

test("Resource List Page filters, selects with the bulk bar, and opens a detail drawer", async () => {
  const { context, page, errors } = await demoPage();
  try {
    const resource = page.locator("#resource-list-demo");
    await resource.waitFor();
    assert.match(await resource.locator("h1").innerText(), /^Resources$/);
    assert.equal(await resource.locator(".ui-block-resource-filters").count(), 1);
    assert.equal(await resource.locator(".ui-block-table-search").count(), 0);
    assert.equal(await resource.locator("tbody tr").count(), 8);
    assert.equal(await resource.locator("a", { hasText: /^Clear$/ }).count(), 0);

    const search = resource.locator('input[type="search"][name="q"]');
    const status = resource.locator('select[name="status"]');
    const type = resource.locator('select[name="type"]');
    assert.deepEqual(
      await status.locator("option").allInnerTexts(),
      ["All statuses", "Active", "Draft", "Archived"],
    );
    assert.deepEqual(
      await type.locator("option").allInnerTexts(),
      ["All types", "Report", "Dataset", "Document"],
    );

    await search.fill("report");
    await status.selectOption("Draft");
    await Promise.all([
      page.waitForNavigation(),
      resource.locator(".ui-block-resource-filter-actions button[type=submit]").click(),
    ]);
    await page.waitForURL(/[?&]q=report/);
    assert.equal(new URL(page.url()).searchParams.get("status"), "Draft");
    await resource.waitFor();
    assert.equal(await search.inputValue(), "report");
    assert.equal(await status.inputValue(), "Draft");
    assert.equal(await resource.locator("tbody tr").count(), 1);
    assert.match(await resource.locator("tbody tr").first().innerText(), /Pricing analysis/);
    const clear = resource.locator(".ui-block-resource-filter-actions a", { hasText: /^Clear$/ });
    assert.equal(await clear.count(), 1, "active filters show the Clear link");

    await Promise.all([page.waitForNavigation(), clear.click()]);
    await resource.waitFor();
    assert.equal(new URL(page.url()).searchParams.has("q"), false);
    assert.equal(new URL(page.url()).searchParams.has("status"), false);
    assert.equal(await resource.locator("tbody tr").count(), 8);

    const bulk = resource.locator(".ui-block-resource-bulk");
    assert.equal(await bulk.isVisible(), false, "the bulk bar starts hidden");
    const boxes = resource.locator('.ui-block-table-select input[type="checkbox"][form]');
    assert.equal(await boxes.count(), 8);
    await boxes.nth(0).check();
    await boxes.nth(2).check();
    await page.waitForFunction(
      () => !document.querySelector("#resource-list-demo .ui-block-resource-bulk")?.hidden,
    );
    assert.equal(await bulk.isVisible(), true);
    assert.match(await bulk.locator("[data-ui-resource-bulk-count]").innerText(), /^2 selected$/);
    const selectionFormID = await boxes.nth(0).getAttribute("form");
    assert.match(selectionFormID, /^ui-block-resource-table-[a-z0-9]+-selection$/);
    const archive = bulk.locator('button[name="bulk_action"][value="archive"]');
    const remove = bulk.locator('button[name="bulk_action"][value="delete"]');
    assert.equal(await archive.getAttribute("form"), selectionFormID);
    assert.equal(await remove.getAttribute("form"), selectionFormID);
    assert.equal(await archive.isEnabled(), true);
    assert.equal(await remove.isEnabled(), true);

    await bulk.locator("[data-ui-resource-clear]").click();
    await page.waitForFunction(
      () => document.querySelector("#resource-list-demo .ui-block-resource-bulk")?.hidden === true,
    );
    assert.equal(await boxes.nth(0).isChecked(), false);
    assert.equal(await boxes.nth(2).isChecked(), false);
    assert.equal(await bulk.isVisible(), false);

    const tableID = (await resource.locator(".ui-block-table").getAttribute("id")) || "";
    assert.match(tableID, /^ui-block-resource-table-[a-z0-9]+$/);
    const ownerSort = resource.locator("a.ui-block-table-sort").filter({ hasText: /^Owner/ }).first();
    await ownerSort.focus();
    const sortResponse = page.waitForResponse(
      (res) => res.url().includes("rl_sort=owner") && res.status() === 200,
    );
    await page.keyboard.press("Enter");
    await sortResponse;
    await page.waitForFunction(
      (id) =>
        document.getElementById(id)?.querySelector('thead th[aria-sort="ascending"]')?.textContent.includes("Owner"),
      tableID,
    );
    assert.equal(
      await resource.locator(".ui-block-table").getAttribute("id"),
      tableID,
      "the table id stays stable after an htmx sort swap",
    );
    assert.equal(await isFocused(ownerSort), true, "the sort link keeps focus");

    const firstName = resource.locator(".ui-block-resource-name").first();
    const name = await firstName.innerText();
    const drawerID = await firstName.getAttribute("commandfor");
    assert.match(drawerID, /^ui-block-resource-table-[a-z0-9]+-detail-/);
    assert.equal(await firstName.getAttribute("aria-controls"), drawerID);
    await firstName.focus();
    await page.keyboard.press("Enter");
    await page.waitForFunction(
      (id) => {
        const drawer = document.getElementById(id);
        if (!drawer?.open) return false;
        const rect = drawer.getBoundingClientRect();
        return rect.left >= -1 && rect.right <= window.innerWidth + 1;
      },
      drawerID,
    );
    const drawer = page.locator(`#${drawerID}`);
    const drawerBox = await drawer.boundingBox();
    assertInsideViewport(drawerBox, page.viewportSize(), "resource detail drawer");
    assert.ok(
      drawerBox.x > page.viewportSize().width / 2,
      "the detail drawer opens on the right side",
    );
    assert.match(await drawer.innerText(), new RegExp(name));
    assert.match(await drawer.innerText(), /Status/);
    assert.match(await drawer.innerText(), /Owner/);
    assert.match(await drawer.innerText(), /Updated/);
    assert.match(await drawer.innerText(), /Format|Rows|Region/);

    await page.keyboard.press("Escape");
    await page.waitForFunction((id) => document.getElementById(id)?.open === false, drawerID);
    assert.equal(await isFocused(firstName), true, "Escape returns focus to the resource name");
    assert.deepEqual(errors, []);
  } finally {
    await context.close();
  }
});

test("sidebar popover stays inside the viewport in dark mode", async () => {
  const { context, page, errors } = await fixturePage({ colorScheme: "dark" });
  try {
    assert.equal(
      await page.evaluate(() => matchMedia("(prefers-color-scheme: dark)").matches),
      true,
    );
    const region = page.locator("#popover-region");
    await region.locator('[data-swap-version="1"]').waitFor();

    await swapWithEnter(page, "swap-popover-btn", "popover-region", "/popover?v=2");

    const trigger = region
      .locator('[data-swap-version="2"] button[aria-label="Page actions"]:visible')
      .first();
    const popoverId = await trigger.getAttribute("aria-controls");
    assert.ok(popoverId, "page actions trigger controls a popover");
    const popover = page.locator(`#${popoverId}`);

    await trigger.focus();
    await page.keyboard.press("Enter");
    await page.waitForFunction(
      (id) => {
        const el = document.getElementById(id);
        return el?.matches(":popover-open") && el.style.position === "fixed";
      },
      popoverId,
    );
    assert.equal(await isFocused(trigger), true, "the dark mode popover trigger keeps focus");

    const viewport = page.viewportSize();
    const triggerBox = await trigger.boundingBox();
    const popoverBox = await popover.boundingBox();
    assertInsideViewport(popoverBox, viewport, "dark mode page actions popover");
    assert.ok(triggerBox, "page actions trigger has a layout box");
    const below = Math.abs(popoverBox.y - (triggerBox.y + triggerBox.height + 8)) <= 4;
    const above = Math.abs(popoverBox.y + popoverBox.height - (triggerBox.y - 8)) <= 4;
    assert.ok(below || above, "the dark mode popover opens next to its trigger");
    assert.ok(
      Math.abs(popoverBox.x + popoverBox.width - (triggerBox.x + triggerBox.width)) <= 24,
      "the dark mode popover aligns to the trigger end edge",
    );
    assert.deepEqual(errors, []);
  } finally {
    await context.close();
  }
});

async function runAxe(page) {
  if (!(await page.evaluate(() => typeof window.axe !== "undefined"))) {
    await page.addScriptTag({ content: axeSource });
  }
  return page.evaluate(async (tags) => {
    const result = await window.axe.run(document, {
      runOnly: { type: "tag", values: tags },
    });
    return result.violations.map((violation) => ({
      id: violation.id,
      impact: violation.impact,
      help: violation.help,
      nodes: violation.nodes.map((node) => ({
        target: node.target.join(" "),
        summary: node.failureSummary,
      })),
    }));
  }, WCAG_TAGS);
}

test("Dashboard columns, row actions, selection form and task drawer work", async () => {
  const { context, page, errors } = await demoPage({ path: "/blocks", colorScheme: "light" });
  try {
    const section = page.locator("#blocks-dashboard");
    await section.locator(".ui-block-table").waitFor();

    const addSection = section.locator("button", { hasText: "Add Section" });
    assert.equal(await addSection.innerText(), "Add Section");
    assert.equal(await addSection.isVisible(), true, "the Add Section button is visible");

    const selectionForm = section.locator("#ui-block-dashboard-table-selection");
    assert.equal(await selectionForm.getAttribute("method"), "post");
    assert.equal(await selectionForm.getAttribute("action"), "/blocks");
    assert.equal(await selectionForm.locator('button[type="submit"]').innerText(), "Save selection");
    const rowBoxes = section.locator('.ui-block-table-select input[type="checkbox"][form="ui-block-dashboard-table-selection"]');
    assert.equal(await rowBoxes.count(), 10, "every row checkbox joins the selection form");

    const taskButton = section.locator("button.ui-block-dashboard-task").first();
    const title = await taskButton.innerText();
    const drawerID = await taskButton.getAttribute("commandfor");
    assert.match(drawerID, /^ui-block-dashboard-table-detail-/);
    assert.equal(await taskButton.getAttribute("aria-controls"), drawerID);
    await taskButton.focus();
    await page.keyboard.press("Enter");
    await page.waitForFunction(
      (id) => {
        const drawer = document.getElementById(id);
        if (!drawer?.open) return false;
        const rect = drawer.getBoundingClientRect();
        return rect.left >= -1 && rect.right <= window.innerWidth + 1;
      },
      drawerID,
    );
    const drawer = page.locator(`#${drawerID}`);
    const drawerBox = await drawer.boundingBox();
    assertInsideViewport(drawerBox, page.viewportSize(), "dashboard task drawer");
    assert.ok(drawerBox.x > page.viewportSize().width / 2, "the task drawer opens on the right side");
    const drawerText = await drawer.innerText();
    for (const want of [title, "Type", "Status", "Target", "Limit", "Reviewer", "ID"]) {
      assert.ok(drawerText.includes(want), `the task drawer shows ${want}`);
    }
    await page.keyboard.press("Escape");
    await page.waitForFunction(
      (id) => document.getElementById(id)?.open === false && document.activeElement?.classList.contains("ui-block-dashboard-task"),
      drawerID,
    );
    assert.equal(await isFocused(taskButton), true, "Escape returns focus to the task title button");

    const rowActionsTrigger = section.locator('.ui-block-table button[aria-label="Row actions"]').first();
    const rowActionsID = await rowActionsTrigger.getAttribute("aria-controls");
    await rowActionsTrigger.focus();
    await page.keyboard.press("Enter");
    await page.waitForFunction((id) => document.getElementById(id)?.matches(":popover-open"), rowActionsID);
    const rowActions = page.locator(`#${rowActionsID}`);
    assert.equal(await rowActions.locator('a.ui-block-table-menu-item').first().getAttribute("href"), "/blocks?edit=1#blocks-dashboard");
    assert.equal(await rowActions.locator('button', { hasText: "Make a copy" }).count(), 1);
    assert.equal(await rowActions.locator('button', { hasText: "Delete" }).count(), 1);
    await page.keyboard.press("Escape");
    await page.waitForFunction(
      (id) => !document.getElementById(id)?.matches(":popover-open") && document.activeElement?.getAttribute("aria-controls") === id,
      rowActionsID,
    );
    assert.equal(await isFocused(rowActionsTrigger), true, "Escape returns focus to the row actions trigger");

    const columnsToggle = section.locator('button[aria-label="Toggle columns"]');
    await columnsToggle.focus();
    await page.keyboard.press("Enter");
    const columnsID = await columnsToggle.getAttribute("aria-controls");
    await page.waitForFunction((id) => document.getElementById(id)?.matches(":popover-open"), columnsID);
    const hideStatus = page.locator(`#${columnsID} a[aria-label="Hide Status"]`);
    const hideResponse = page.waitForResponse(
      (res) => res.url().includes("hide=status") && res.status() === 200,
    );
    const tableID = await section.locator(".ui-block-table").getAttribute("id");
    await hideStatus.click();
    await hideResponse;
    await page.waitForFunction(
      (id) => {
        const table = document.getElementById(id);
        const toggle = document.querySelector('#blocks-dashboard button[aria-label="Toggle columns"]');
        return (
          table &&
          !table.querySelector("thead")?.textContent.includes("Status") &&
          document.activeElement === toggle
        );
      },
      tableID,
    );
    assert.notEqual(await columnsToggle.getAttribute("aria-expanded"), "true");
    assert.equal(await isFocused(columnsToggle), true, "the columns toggle regains focus after the swap");
    assert.match(page.url(), /hide=status/);
    assert.equal(await section.locator("button.ui-block-dashboard-task").count(), 10, "task rows keep their drawer buttons");
    assert.deepEqual(errors, []);
  } finally {
    await context.close();
  }
});

test("DropdownMenu demo on the blocks page shows checkbox, radio and submenu items", async () => {
  const { context, page, errors } = await demoPage({ path: "/blocks", colorScheme: "light" });
  try {
    const section = page.locator("#blocks-dropdown");
    const trigger = section.locator('button[commandfor="demo-view-menu"]');
    const menu = page.locator("#demo-view-menu");
    const item = (scope, label) => scope.locator('[role="menuitem"], [role="menuitemcheckbox"], [role="menuitemradio"]').filter({ hasText: label });

    await trigger.scrollIntoViewIfNeeded();
    await trigger.focus();
    await page.keyboard.press("Enter");
    await page.waitForFunction(
      () =>
        document.getElementById("demo-view-menu")?.matches(":popover-open") &&
        document.querySelector('#blocks-dropdown button[commandfor="demo-view-menu"]')?.getAttribute("aria-expanded") === "true",
    );
    assertInsideViewport(await menu.boundingBox(), page.viewportSize(), "demo dropdown menu");

    await page.keyboard.press("ArrowDown");
    const grid = item(menu, "Show grid");
    assert.equal(await grid.getAttribute("role"), "menuitemcheckbox");
    assert.equal(await grid.getAttribute("aria-checked"), "true");
    assert.equal(await isFocused(grid), true, "ArrowDown focuses the first checkbox item");
    const list = item(menu, "Show list");
    assert.equal(await list.getAttribute("aria-checked"), "false");
    await page.keyboard.press("ArrowDown");
    assert.equal(await isFocused(list), true, "ArrowDown moves to the next checkbox item");

    await page.keyboard.press("ArrowDown");
    const sortBy = item(menu, "Sort by");
    assert.equal(await sortBy.getAttribute("role"), "menuitemradio");
    assert.equal(await sortBy.getAttribute("aria-checked"), "true");
    assert.equal(await isFocused(sortBy), true, "ArrowDown focuses the first radio group item");
    assert.equal(await item(menu, "Name").getAttribute("aria-checked"), "false");
    await page.keyboard.press("ArrowDown");
    await page.keyboard.press("ArrowDown");
    await page.keyboard.press("ArrowDown");
    const density = item(menu, "Density");
    assert.equal(await density.getAttribute("aria-checked"), "true");
    assert.equal(await isFocused(density), true, "ArrowDown moves into the second radio group");
    assert.equal(await item(menu, "Compact").getAttribute("aria-checked"), "false");
    await page.keyboard.press("ArrowDown");
    await page.keyboard.press("ArrowDown");

    const share = item(menu, "Share");
    assert.equal(await isFocused(share), true, "ArrowDown focuses the submenu trigger");
    const submenuID = await share.getAttribute("aria-controls");
    assert.ok(submenuID, "the Share trigger controls a submenu");
    const submenu = page.locator(`#${submenuID}`);
    await page.keyboard.press("ArrowRight");
    await page.waitForFunction(
      (id) => {
        const submenu = document.getElementById(id);
        return (
          submenu?.matches(":popover-open") &&
          submenu.previousElementSibling?.getAttribute("aria-expanded") === "true" &&
          document.activeElement?.textContent?.includes("Copy link")
        );
      },
      submenuID,
    );
    assertInsideViewport(await submenu.boundingBox(), page.viewportSize(), "demo dropdown submenu");
    assert.equal(await share.getAttribute("aria-expanded"), "true");

    await page.keyboard.press("ArrowDown");
    await page.keyboard.press("ArrowDown");
    const more = item(submenu, "More");
    assert.equal(await isFocused(more), true, "ArrowDown moves to the nested submenu trigger");
    const nestedID = await more.getAttribute("aria-controls");
    const nested = page.locator(`#${nestedID}`);
    await page.keyboard.press("ArrowRight");
    await page.waitForFunction(
      (id) =>
        document.getElementById(id)?.matches(":popover-open") &&
        document.activeElement?.textContent?.includes("Export CSV"),
      nestedID,
    );
    assertInsideViewport(await nested.boundingBox(), page.viewportSize(), "nested demo dropdown submenu");
    assert.equal(await menu.evaluate((el) => el.matches(":popover-open")), true, "the main menu stays open");
    assert.equal(await submenu.evaluate((el) => el.matches(":popover-open")), true, "the Share submenu stays open");

    await page.keyboard.press("ArrowLeft");
    await page.waitForFunction(
      (id) =>
        !document.getElementById(id)?.matches(":popover-open") &&
        document.activeElement?.getAttribute("aria-controls") === id,
      nestedID,
    );
    assert.equal(await isFocused(more), true, "ArrowLeft closes the nested submenu");
    await page.keyboard.press("ArrowLeft");
    await page.waitForFunction(
      (id) =>
        !document.getElementById(id)?.matches(":popover-open") &&
        document.activeElement?.getAttribute("aria-controls") === id &&
        document.activeElement?.getAttribute("aria-expanded") === "false",
      submenuID,
    );
    assert.equal(await isFocused(share), true, "ArrowLeft closes the Share submenu");
    assert.equal(await menu.evaluate((el) => el.matches(":popover-open")), true, "the main menu stays open");

    await page.keyboard.press("Escape");
    await page.waitForFunction(
      () =>
        !document.getElementById("demo-view-menu")?.matches(":popover-open") &&
        document.activeElement?.getAttribute("commandfor") === "demo-view-menu" &&
        document.activeElement?.getAttribute("aria-expanded") === "false",
    );
    assert.equal(await isFocused(trigger), true, "Escape returns focus to the View options trigger");

    await page.keyboard.press("Enter");
    await page.waitForFunction(() => document.getElementById("demo-view-menu")?.matches(":popover-open"));
    await item(menu, "Show grid").click();
    await page.waitForFunction(
      () =>
        !document.getElementById("demo-view-menu")?.matches(":popover-open") &&
        document.activeElement?.getAttribute("commandfor") === "demo-view-menu",
    );
    assert.equal(await isFocused(trigger), true, "choosing a checkbox item closes the menu and returns focus");
    assert.deepEqual(errors, []);
  } finally {
    await context.close();
  }
});

test("Blocks pass WCAG accessibility checks in light and dark themes", async () => {
  for (const colorScheme of ["light", "dark"]) {
    for (const viewport of [
      { width: 1280, height: 1200 },
      { width: 390, height: 844 },
    ]) {
      const { context, page, errors } = await demoPage({
        viewport,
        colorScheme,
        reducedMotion: "reduce",
      });
      try {
        await page.evaluate(() => document.fonts.ready);
        const violations = await runAxe(page);
        assert.deepEqual(
          violations,
          [],
          `/blocks passes axe WCAG checks in ${colorScheme} at ${viewport.width}px`,
        );
        assert.deepEqual(errors, []);
      } finally {
        await context.close();
      }
    }
  }
});

test("Primitives fixture passes WCAG accessibility checks in light and dark themes", async () => {
  for (const colorScheme of ["light", "dark"]) {
    for (const path of ["/", "/primitives"]) {
      const { context, page, errors } = await fixturePage({ path, colorScheme });
      try {
        const violations = await runAxe(page);
        assert.deepEqual(
          violations,
          [],
          `${path} passes axe WCAG checks in the ${colorScheme} theme`,
        );
        if (path === "/primitives") {
          await page.locator("#fixture-datepicker-trigger").click();
          await page.waitForFunction(() =>
            document.getElementById("fixture-datepicker-panel")?.matches(":popover-open"),
          );
          assert.deepEqual(
            await runAxe(page),
            [],
            `DatePicker panel passes axe WCAG checks in the ${colorScheme} theme`,
          );
          await page.keyboard.press("Escape");
          await page.waitForFunction(
            () => !document.getElementById("fixture-datepicker-panel")?.matches(":popover-open"),
          );
          const area = page
            .locator("#primitives-region .ui-context-menu")
            .filter({ hasText: /^Right-click area/ });
          await area.focus();
          await page.keyboard.press("Shift+F10");
          await page.waitForFunction(() =>
            document
              .querySelector('#primitives-region [role="menu"][aria-label="Fixture actions"]')
              ?.matches(":popover-open"),
          );
          assert.deepEqual(
            await runAxe(page),
            [],
            `ContextMenu panel passes axe WCAG checks in the ${colorScheme} theme`,
          );
          await page.keyboard.press("Escape");
        }
        assert.deepEqual(errors, []);
      } finally {
        await context.close();
      }
    }
  }
});

async function readFocusStyles(control) {
  return control.evaluate((el) => {
    const targets = [el];
    if (el.labels) targets.push(...el.labels);
    if (el.nextElementSibling) targets.push(el.nextElementSibling);
    let parent = el.parentElement;
    for (let depth = 0; parent && depth < 3; depth++, parent = parent.parentElement) {
      targets.push(parent);
    }
    return {
      active: document.activeElement === el,
      focusVisible: el.matches(":focus-visible"),
      styles: targets.map((node) => {
        const style = getComputedStyle(node);
        return {
          tag: node.tagName,
          cls: String(node.className || "").slice(0, 48),
          outline: `${style.outlineStyle} ${style.outlineWidth} ${style.outlineColor}`,
          shadow: style.boxShadow,
          border: style.borderColor,
          background: style.backgroundColor,
        };
      }),
    };
  });
}

async function expectFocusIndicator(page, selector, label) {
  const control = page.locator(selector).filter({ visible: true }).first();
  assert.equal(await control.count(), 1, `${label} exists and is visible`);
  await page.evaluate(() => document.activeElement?.blur?.());
  const before = await readFocusStyles(control);
  await control.focus();
  const after = await readFocusStyles(control);
  assert.equal(after.active, true, `${label} takes focus`);
  assert.equal(after.focusVisible, true, `${label} matches :focus-visible`);
  const indicators = after.styles
    .map((item, index) => {
      const prev = before.styles[index];
      const changed =
        item.outline !== prev.outline ||
        item.shadow !== prev.shadow ||
        item.border !== prev.border ||
        item.background !== prev.background;
      return changed
        ? `${item.tag}.${item.cls} outline="${item.outline}" shadow="${item.shadow}" border="${item.border}" background="${item.background}"`
        : null;
    })
    .filter(Boolean);
  assert.ok(
    indicators.length > 0,
    `${label} shows a focus indicator; before=${JSON.stringify(before)} after=${JSON.stringify(after)}`,
  );
}

test("Block controls show a visible focus indicator on keyboard focus", async () => {
  const { context, page, errors } = await demoPage({ reducedMotion: "reduce" });
  try {
    const controls = [
      ["navbar brand link", "#navbar-simple-demo .ui-block-navbar-brand"],
      ["navbar theme switch", "#navbar-simple-demo .ui-block-navbar-actions input[data-ui-theme]"],
      ["navbar action button", "#navbar-simple-demo .ui-block-navbar-actions .ui-button"],
      ["navbar breadcrumb link", "#navbar-simple-demo .ui-breadcrumb-link"],
      ["resource search field", '#resource-list-demo input[type="search"]'],
      ["resource status select", "#resource-list-demo select"],
      ["resource filter button", "#resource-list-demo .ui-block-resource-filter-actions .ui-button"],
      ["resource name button", "#resource-list-demo .ui-block-resource-name"],
      ["dashboard range link", "#blocks-dashboard .ui-block-dashboard-ranges a"],
      ["dashboard tab", "#blocks-dashboard .ui-block-dashboard-views .ui-tab-input"],
      ["dashboard sidebar link", "#blocks-dashboard .ui-block-shell-sidebar .ui-block-sidebar-link"],
      ["table columns button", '#blocks-table-demo [aria-label="Toggle columns"]'],
      ["table sort link", "#blocks-table-demo .ui-block-table-sort"],
      ["table row checkbox", '#blocks-table-demo input[type="checkbox"]'],
      ["table search field", '#blocks-table-demo .ui-block-table-search input[type="search"]'],
      ["dropdown menu trigger", '#blocks-dropdown button[commandfor="demo-view-menu"]'],
      ["login email field", '#blocks-login input[type="email"]'],
      ["login password field", '#blocks-login input[type="password"]'],
      ["login submit button", '#blocks-login button[type="submit"]'],
      ["signup email field", '#blocks-signup input[type="email"]'],
      ["sidebar brand link", "#blocks-sidebar .ui-block-sidebar-brand"],
      ["sidebar group summary", "#blocks-sidebar summary"],
      ["sidebar link", "#blocks-sidebar .ui-block-sidebar-link"],
    ];
    for (const [label, selector] of controls) {
      await expectFocusIndicator(page, selector, label);
    }
    assert.deepEqual(errors, []);
  } finally {
    await context.close();
  }
});

const screenshotSections = [
  ["navbar", "#blocks-navbar"],
  ["resource-list", "#blocks-resource"],
  ["dashboard", "#blocks-dashboard"],
  ["sidebar", "#blocks-sidebar .gallery-section:first-of-type"],
  ["login", "#blocks-login .gallery-section:first-of-type"],
  ["charts", "#blocks-chart"],
  ["data-table", "#blocks-table"],
];

const screenshotViewports = [
  ["wide", { width: 1280, height: 1200 }],
  ["narrow", { width: 390, height: 844 }],
];

test("Blocks match the light and dark screenshots at narrow and wide widths", async () => {
  test.setTimeout(180_000);
  for (const colorScheme of ["light", "dark"]) {
    for (const [widthName, viewport] of screenshotViewports) {
      const { context, page, errors } = await demoPage({
        viewport,
        colorScheme,
        reducedMotion: "reduce",
      });
      try {
        await page.evaluate(() => document.fonts.ready);
        await page.waitForFunction(() => {
          const canvases = [...document.querySelectorAll("canvas[data-ui-chartjs]")];
          return canvases.length > 0 && canvases.every((canvas) => window.Chart?.getChart(canvas));
        });
        await page.evaluate(
          () => new Promise((resolve) => requestAnimationFrame(() => requestAnimationFrame(resolve))),
        );
        for (const [name, selector] of screenshotSections) {
          await expect(page.locator(selector)).toHaveScreenshot(
            `blocks-${name}-${widthName}-${colorScheme}.png`,
            {
              animations: "disabled",
              maxDiffPixelRatio: 0.001,
            },
          );
        }
        assert.deepEqual(errors, []);
      } finally {
        await context.close();
      }
    }
  }
});

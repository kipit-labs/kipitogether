import { expect, type Page, test } from "@playwright/test";

const weekend = (page: Page) => page.getByRole("main").getByRole("link", { name: /^Belledonne weekend/ });

let errors: string[];
let away: string[];
test.beforeEach(({ page, baseURL }) => {
  errors = [];
  away = [];
  page.on("pageerror", (e) => errors.push(e.message));
  page.on("request", (r) => {
    if (!r.url().startsWith(new URL(baseURL!).origin) && !/^(blob|data):/.test(r.url())) away.push(r.url());
  });
});
test.afterEach(() => {
  expect(errors, "uncaught errors in the page").toEqual([]);
  expect(away, "requests to somewhere else").toEqual([]);
});

test("opens signed in on trips with friends, in the language asked for", async ({ page }) => {
  await page.goto("?lang=fr");
  await page.getByRole("main").getByRole("link", { name: /^Week-end en Belledonne/ }).click({ timeout: 30_000 });
  await expect(page.getByText("Démo avec un voyage inventé.")).toBeVisible();
  // Its second day is today, whenever that is.
  await expect(page.getByText("Jour 2 sur 3")).toBeVisible();
  await expect(page.getByRole("listitem").filter({ hasText: "Pique-nique au lac" })).toBeVisible();
});

test("shows how far it is while it downloads, and says when it can't start", async ({ page, browserName }) => {
  test.skip(browserName === "webkit", "Playwright can't hold a worker's request in WebKit");
  await page.route("**/server-*.bin", (route) => route.abort());
  await page.goto("?lang=en");
  await expect(page.getByText("The demo couldn't start")).toBeVisible();
  await expect(page.getByRole("progressbar")).toBeHidden();
  await page.unroute("**/server-*.bin");
  let release = () => {};
  const held = new Promise<void>((resolve) => (release = resolve));
  await page.route("**/server-*.bin", async (route) => {
    await held;
    await route.continue();
  });
  await page.goto("?lang=en");
  await expect(page.getByText("Getting the demo ready…")).toBeVisible();
  await expect(page.getByRole("progressbar")).toBeVisible();
  release();
  await expect(weekend(page)).toBeVisible({ timeout: 30_000 });
});

test("the others voted, asked and answered; the visitor answers too", async ({ page }) => {
  await page.goto("?lang=en");
  await weekend(page).click({ timeout: 30_000 });
  await page.getByRole("navigation", { name: "Main", exact: true }).getByRole("link", { name: "Overview" }).click();
  await expect(page.getByText("Waiting for Alex and Inès")).toBeVisible();
  await page.getByRole("button", { name: "Yes: Up at 5:00 tomorrow for the sunrise?" }).click();
  await expect(page.getByText("Waiting for Inès")).toBeVisible();
  await page.getByRole("link", { name: "Which weekend?" }).click();
  await expect(page.getByText("Chosen")).toBeVisible();
  await expect(page.getByText("Tom: Maybe")).toBeAttached();
});

test("the account says what the demo lacks, and an address opens after a first visit", async ({ page }) => {
  await page.goto("?lang=en");
  await expect(weekend(page)).toBeVisible({ timeout: 30_000 });
  await page.goto("settings");
  await expect(page.getByText("In this demo, the account goes with the tab")).toBeVisible({ timeout: 30_000 });
  await expect(page.getByText("Not in the demo: a passkey would stay")).toBeVisible();
  await expect(page.getByRole("button", { name: "Add a passkey" })).toBeDisabled();
});

test("the website leads to it", async ({ page }) => {
  await page.goto("/kipitogether/fr/");
  await page.getByRole("link", { name: "Essayer la démo" }).filter({ visible: true }).first().click();
  await expect(page.getByText("Démo avec un voyage inventé.")).toBeVisible({ timeout: 30_000 });
});

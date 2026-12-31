import type { Page, Route } from "@playwright/test";

import { add, expect, home, inDays, navTo, newTrip, openSettings, test } from "./fixtures";

const card = (page: Page) => page.getByRole("region", { name: "Install kipitogether" });

/** What Chrome fires when the app can be installed, faked: it records the prompt, and the user accepts. */
async function offerInstall(page: Page) {
  await page.evaluate(() => {
    const e = new Event("beforeinstallprompt", { cancelable: true });
    Object.assign(e, {
      prompt: async () => void ((window as unknown as { prompted?: boolean }).prompted = true),
      userChoice: Promise.resolve({ outcome: "accepted" }),
    });
    window.dispatchEvent(e);
  });
}

// Chrome and Android hold their install prompt for the card's button; iPhones can't be prompted, so the card says
// where Safari keeps it.
test("the home screen offers to install the app", async ({ page, account: _, phone }) => {
  await expect(home(page)).toBeVisible();
  if (phone) {
    await expect(card(page)).toContainText("In Safari, tap Share, then Add to Home Screen.");
    await expect(card(page).getByRole("button", { name: "Install" })).toBeHidden();
    return;
  }
  await expect(card(page)).toBeHidden();
  await offerInstall(page);
  await card(page).getByRole("button", { name: "Install" }).click();
  await expect(card(page)).toBeHidden();
  await expect(home(page)).toBeFocused(); // not dropped to the body with the button
  expect(await page.evaluate(() => (window as unknown as { prompted?: boolean }).prompted)).toBe(true);
});

// Hidden once is hidden for good on this device: not back on the next visit.
test("the install card stays dismissed", async ({ page, account: _, phone }) => {
  await expect(home(page)).toBeVisible();
  if (!phone) await offerInstall(page);
  await card(page).getByRole("button", { name: "Hide" }).click();
  await expect(card(page)).toBeHidden();
  await expect(home(page)).toBeFocused();
  await page.reload();
  await expect(home(page)).toBeVisible();
  if (!phone) await offerInstall(page);
  await expect(card(page)).toBeHidden();
});

/** Makes the kept shell an older release's, whose script is an empty one, with a font of its own. */
async function keepOldRelease(page: Page) {
  await page.evaluate(async () => {
    const html = { headers: { "Content-Type": "text/html" } };
    await (await caches.open("shell")).put("/", new Response('<script src="/assets/index-old.js"></script>', html));
    const assets = await caches.open("assets");
    await assets.put("/assets/index-old.js", new Response("", { headers: { "Content-Type": "text/javascript" } }));
    await assets.put("/assets/font-old.woff2", new Response("", { headers: { "Content-Type": "font/woff2" } }));
  });
}

/** The service worker controls the page: what it keeps opens the app with no signal. */
async function controlled(page: Page) {
  await page.evaluate(() => navigator.serviceWorker.ready);
  await page.reload();
  await expect.poll(() => page.evaluate(() => navigator.serviceWorker.controller !== null)).toBe(true);
  await expect(home(page)).toBeVisible();
}

// Once opened, a trip opens again with no signal: what was saved, said to be so. A change says it failed; all is back with
// the signal, and signing out leaves nothing of it on the device.
test("a trip opened once opens with no signal", async ({ page, context, account: _ }) => {
  const trip = await newTrip(page, { starts: inDays(-1), ends: inDays(1) });
  await add(page, trip, "events", { day: 2, title: "Hike to the lake", starts: "00:00" });
  await controlled(page);
  await page.getByRole("link", { name: /^Belledonne weekend/ }).click();
  const hike = page.getByRole("region", { name: "Hike to the lake" });
  await expect(hike).toContainText("Now");
  await context.setOffline(true);
  // The kept page is the server's response, its security headers with it.
  expect((await page.reload())?.headers()["content-security-policy"]).toContain("default-src 'self'");
  const saved = page.getByRole("status").getByText(/^No signal\. Showing what was saved on /);
  await expect(saved).toBeVisible();
  await expect(hike).toContainText("Now");
  await navTo(page, "To-dos");
  await page.getByRole("button", { name: "To-do", exact: true }).click();
  await page.getByLabel("What to do").fill("Buy a map");
  await page.getByRole("button", { name: "Add", exact: true }).click();
  await expect(page.getByText("Can't reach the server. Check your connection.")).toBeVisible();
  await context.setOffline(false);
  await expect(saved).toBeHidden();
  await page.getByRole("button", { name: "Add", exact: true }).click();
  await expect(page.getByRole("checkbox", { name: "Buy a map" })).toBeVisible();

  const kept = () => page.evaluate(() => Object.keys(localStorage).filter((k) => k.startsWith("kept:")).length);
  expect(await kept()).toBe(3); // the account, the trips, the trip
  await openSettings(page);
  await page.getByRole("button", { name: "Sign out", exact: true }).click();
  await expect(page.getByRole("heading", { name: "Sign in", exact: true })).toBeVisible();
  await expect.poll(kept).toBe(0);
});

// Never opened here before: it says why there is nothing.
test("with nothing saved, the app says it is offline", async ({ page, context, account: _ }) => {
  await controlled(page);
  await page.evaluate(() => localStorage.clear());
  await context.setOffline(true);
  await page.reload();
  await expect(page.getByRole("status").getByText("You're offline. kipitogether opens when the connection is back.")).toBeVisible();
  await context.setOffline(false);
  await expect(home(page)).toBeVisible();
});

// A release's index.html replaces the shell kept from the last one, and the last one's files go: no stuck version, and
// no pile of old fonts.
test("a new release replaces the kept shell", async ({ page, request, account: _ }) => {
  expect((await request.get("/sw.js")).headers()["cache-control"]).toBe("no-cache");
  await controlled(page);
  await keepOldRelease(page);
  await page.reload();
  await expect(home(page)).toBeVisible();
  const kept = () =>
    page.evaluate(async () => ({
      shell: (await (await caches.match("/", { cacheName: "shell" }))?.text())?.match(/\/assets\/index-[^"]+\.js/)?.[0],
      assets: (await (await caches.open("assets")).keys()).map((r) => new URL(r.url).pathname),
    }));
  await expect.poll(async () => (await kept()).shell).toMatch(/^\/assets\/index-(?!old)/);
  const { shell, assets } = await kept();
  expect(assets).toContain(shell);
  expect(assets).not.toContain("/assets/index-old.js");
  expect(assets).not.toContain("/assets/font-old.woff2");
});

// A cache that can't be written (the disk full) costs only the keeping: the page and its scripts still come from the
// network, never the last release's kept page.
test("a full cache doesn't hold the app back", async ({ page, context, account: _, phone }) => {
  test.skip(phone, "Playwright reaches service workers in Chromium only");
  await controlled(page);
  await keepOldRelease(page);
  await page.evaluate(() => caches.delete("assets"));
  const [worker] = context.serviceWorkers();
  await worker.evaluate(() => {
    Cache.prototype.put = () => Promise.reject(new DOMException("full", "QuotaExceededError"));
  });
  await page.reload();
  await expect(home(page)).toBeVisible();
});

// A deploy stops the server for a moment: the proxy's 502, or a page that doesn't come, gives way to the kept page.
test("a deploy's errors and waits open the kept page", async ({ page, context, account: _, phone }) => {
  test.skip(phone, "Playwright routes service workers' requests in Chromium only");
  await controlled(page);
  const isPage = (route: Route) => new URL(route.request().url()).pathname === "/";
  await context.route("**/*", (route) => (isPage(route) ? route.fulfill({ status: 502, body: "Bad gateway" }) : route.fallback()));
  await page.reload();
  await expect(home(page)).toBeVisible();
  await context.unrouteAll();
  await context.route("**/*", (route) => (isPage(route) ? undefined : route.fallback())); // never answered
  const at = Date.now();
  await page.reload();
  await expect(home(page)).toBeVisible();
  expect(Date.now() - at, "the kept page after the sw.js wait").toBeGreaterThanOrEqual(4000);
  await context.unrouteAll({ behavior: "ignoreErrors" });
});

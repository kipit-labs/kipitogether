import { fileURLToPath } from "node:url";

import type { Page } from "@playwright/test";

import { dayName } from "../src/lib/dates";
import { add, expect, inDays, newTrip, test } from "./fixtures";
import { idOf } from "./friends";

// kipitdocs's, kipitrek's and kipitspend's answers stand in: cmd/kipitogether's journeys test the server asking them. No
// service worker: it would answer the requests page.route changes.
test.use({ serviceWorkers: "block" });
test.afterEach(async ({ page }) => page.unrouteAll({ behavior: "ignoreErrors" }));

const SVG = `<svg xmlns="http://www.w3.org/2000/svg" width="40" height="30"><rect width="40" height="30" fill="#8ec5e8"/></svg>`;
const day = inDays(-3);

/** Has the other apps say what they know of page's trip. */
async function told(page: Page, me: string, video = false) {
  const photo = (id: string, likes: number, time: string) => ({ id, by: { kipitid: "sub-bo", name: "Bo" }, takenAt: `${day}T${time}:00`, shift: 0, addedAt: `${day}T20:00:00Z`, width: 4, height: 3, likes, liked: false, canDelete: false });
  const walk = { id: "w1", owner: me, name: "Lac du Merle", startedAt: `${day}T10:00:00Z`, durationS: 3600, distanceM: 14200, elevationGainM: 1050 };
  await page.route("**/api/trips/*/photos", (route) => route.fulfill({ json: { canAdd: true, canLike: true, more: false, photos: [photo("a", 1, "11:00"), photo("b", 4, "12:48"), ...(video ? [{ ...photo("v", 7, "13:20"), video: { seconds: 42, size: 120e6 } }] : [])] } }));
  await page.route(/\/photos\/\w+\/(file|thumb)$/, (route) => route.fulfill({ contentType: "image/svg+xml", body: SVG }));
  await page.route("**/api/trips/*/walks", (route) => route.fulfill({ json: [walk] }));
  await page.route("**/api/trips/*/walks/w1", (route) => route.fulfill({ json: { ...walk, track: [[[6, 45, 0, 0], [6.01, 45.02, 3600, 14200]]] } }));
  await page.route("**/api/trips/*/money", (route) =>
    route.fulfill({
      json: {
        url: "https://spend.example.com", currency: "EUR", budget: 0, spent: 41200, canAdd: true,
        members: [{ id: "m1", name: "Ana", me: true, balance: 1800 }, { id: "m2", name: "Bo", balance: -1800 }],
        categories: [{ id: "c1", name: "Food", spent: 12100 }, { id: "c2", name: "Hut", spent: 16800 }],
      },
    }),
  );
}

test("a trip that is over shows itself in cards, then makes a picture without its name or cost", async ({ page, account: _, phone }) => {
  await told(page, await idOf(page));
  const trip = await newTrip(page, { starts: inDays(-4), ends: inDays(-2) });
  await page.goto(`/trips/${trip}`);
  await page.getByRole("link", { name: "Play: Your trip in 5 cards" }).click();
  const cards = page.getByRole("dialog", { name: "The trip's recap" });
  const says = cards.getByRole("status");
  await expect(says).toContainText("Belledonne weekend");
  await expect(cards.getByRole("button", { name: "Back" })).toBeDisabled();
  await cards.getByRole("button", { name: "Next" }).click();
  await expect(says).toContainText("14.2 km");
  await expect(says).toContainText(`1,050 m up. Lac du Merle, ${dayName(day, "en")}`);
  await page.keyboard.press("ArrowRight");
  await expect(says).toContainText("The photo you liked most");
  await expect(says).toContainText("12:48");
  await page.keyboard.press("ArrowRight");
  await expect(says).toContainText("€412");
  await expect(says).toContainText("about €206 per person");
  await expect(says).toContainText("You still get back €18.");
  await expect(cards.getByRole("listitem")).toHaveText(["Hut€168", "Food€121", "Other€123"]);
  await page.reload(); // on the same card
  await expect(says).toContainText("€412");
  await cards.getByRole("button", { name: "Next" }).click();
  await expect(cards.getByRole("button", { name: "Next" })).toHaveCount(0);
  await cards.getByRole("button", { name: "Share a picture" }).click();

  const share = page.getByRole("dialog", { name: "Share a picture" });
  const picture = share.getByRole("img", { name: /^The picture/ });
  await expect(picture).toHaveAccessibleName(/^The picture: 3 days in \w+ \d{4}, 14.2 km on foot, 1,050 m up$/);
  // WebKit at phone size may have the phone's share sheet, which a test can't open.
  const save = share.getByRole("link", { name: "Save the picture" });
  const ready = save.or(share.getByRole("button", { name: "Share", exact: true, disabled: false }));
  await expect(ready).toBeVisible(); // as it opens, nothing touched yet
  await share.getByRole("checkbox", { name: "The trip's name" }).click();
  await share.getByRole("checkbox", { name: "Cost per person" }).click();
  await expect(picture).toHaveAccessibleName("The picture: Belledonne weekend, 14.2 km on foot, 1,050 m up, €206 per person");
  await share.getByRole("button", { name: "Other photo" }).click();
  await expect(ready).toBeVisible();
  if (!phone) {
    const file = page.waitForEvent("download");
    await save.click();
    expect((await file).suggestedFilename()).toBe("trip.jpg");
  }
  await share.getByRole("button", { name: "Close" }).click();
  await expect(page.getByRole("link", { name: /^Play/ })).toBeVisible();
});

test("a video liked most is played on its card, and is in no shared picture", async ({ page, account: _ }) => {
  await told(page, await idOf(page), true);
  await page.route(/\/photos\/v\/file$/, (route) => route.fulfill({ contentType: "video/mp4", path: fileURLToPath(new URL("files/clip.mp4", import.meta.url)) }));
  const trip = await newTrip(page, { starts: inDays(-4), ends: inDays(-2) });
  await page.goto(`/trips/${trip}`);
  await expect(page.getByRole("link", { name: /^Play/ })).toContainText("2 photos, 1 video");
  await page.goto(`/trips/${trip}?card=3`);
  const cards = page.getByRole("dialog", { name: "The trip's recap" });
  await expect(cards.getByRole("status")).toContainText("The video you liked most");
  await expect(cards.getByRole("status")).toContainText("You have 2 photos, 1 video together.");
  await expect(cards.getByLabel(/^Video by Bo, .*0:42$/).or(cards.getByText("This browser can't play this video"))).toBeVisible();
  await page.goto(`/trips/${trip}?card=5`);
  await cards.getByRole("button", { name: "Share a picture" }).click();
  const share = page.getByRole("dialog", { name: "Share a picture" });
  const asked: string[] = [];
  page.on("request", (r) => asked.push(r.url()));
  for (let i = 0; i < 2; i++) await share.getByRole("button", { name: "Other photo" }).click();
  await expect(share.getByRole("link", { name: "Save the picture" }).or(share.getByRole("button", { name: "Share", exact: true, disabled: false }))).toBeVisible();
  expect(asked.filter((u) => u.includes("/photos/v/"))).toEqual([]);
});

test("another trip is made from one that is over, with what was chosen", async ({ page, account: _ }) => {
  const trip = await newTrip(page, { starts: inDays(-4), ends: inDays(-2) });
  const event = { title: "Lake", day: 0, note: "", place: "", starts: "", ends: "", version: 0 };
  await add(page, trip, "events", event);
  await add(page, trip, "events", { ...event, title: "Breakfast", day: 1 });
  await add(page, trip, "todos", { text: "Book the hut", person: "", due: "", version: 0 });
  await page.goto(`/trips/${trip}`);
  await page.getByRole("button", { name: "Plan another trip" }).click();
  const sheet = page.getByRole("dialog", { name: "Plan another trip" });
  await expect(sheet.getByRole("checkbox", { name: "The people" })).toHaveCount(0); // alone
  await expect(sheet.getByRole("checkbox", { name: "The plan, day by day" })).not.toBeChecked();
  await sheet.getByRole("checkbox", { name: "Ideas you didn't do" }).click();
  await sheet.getByLabel("Name").fill("Vercors");
  await sheet.getByRole("button", { name: "Create" }).click();
  await expect(page.getByText("No dates yet").filter({ visible: true }).first()).toBeVisible();
  await expect(page).not.toHaveURL(new RegExp(trip));
  await expect(page.getByText("Book the hut")).toBeVisible();
  const made = page.url().split("/").pop();
  expect((await (await page.request.get(`/api/trips/${made}`)).json()).events).toEqual([]);
});

test("a trip still on has no recap", async ({ page, account: _ }) => {
  const trip = await newTrip(page, { starts: inDays(0), ends: inDays(2) });
  await page.goto(`/trips/${trip}?card=1`);
  await expect(page.getByText("Day 1 of 3")).toBeVisible();
  await expect(page.getByRole("link", { name: /^Play/ })).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Plan another trip" })).toHaveCount(0);
});

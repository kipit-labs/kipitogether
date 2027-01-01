import { dayName } from "../src/lib/dates";
import { expect, inDays, newTrip, test } from "./fixtures";
import { walked } from "./walks";

// No service worker: it would answer the requests page.route changes.
test.use({ serviceWorkers: "block" });
test.afterEach(async ({ page }) => page.unrouteAll({ behavior: "ignoreErrors" }));

const PNG = Buffer.from("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==", "base64");
const day = dayName(inDays(1), "en");
const photos = [
  { id: "a", name: "Ana", takenAt: `${inDays(1)}T11:00:00` },
  { id: "b", name: "Bo", takenAt: `${inDays(1)}T13:00:00` },
  { id: "c", name: "Bo", takenAt: `${inDays(1)}T08:30:00` }, // before they left
  { id: "d", name: "Ana", takenAt: "" },
];

test("a recorded hike shown to the trip has its photos where they were taken, until it is hidden", async ({ page, account: _ }) => {
  await walked(page, { photos, body: () => PNG });
  const trip = await newTrip(page, { starts: inDays(0), ends: inDays(2) });
  await page.goto(`/trips/${trip}/photos`);
  const album = page.getByRole("region", { name: day });
  await album.getByRole("button", { name: "Show my hike: Lac du Merle" }).click();
  const ask = page.getByRole("alertdialog");
  await expect(ask).toContainText("where you were at each time");
  await ask.getByRole("button", { name: "Show it" }).click();
  await album.getByRole("link", { name: "See on the hike: Lac du Merle" }).click();

  await expect(page.getByText(`${day}, 14.2 km, 2 photos`)).toBeVisible();
  const one = page.getByRole("region", { name: "The photo picked" });
  await expect(one).toContainText(`${day}, 11:00, 3.6 km from the start`);
  await expect(one.getByRole("button", { name: "Previous photo" })).toBeDisabled();
  await one.getByRole("button", { name: "Next photo" }).click();
  await expect(one).toContainText(`${day}, 13:00, 7.1 km from the start`);
  await expect(one.getByRole("button", { name: "Next photo" })).toBeDisabled();
  const map = page.getByRole("region", { name: "Map of Lac du Merle" });
  const pin = map.getByRole("button", { name: `Photo by Ana, ${day}, 11:00` });
  await expect(pin).toHaveAttribute("aria-pressed", "false");
  await pin.click();
  await expect(one).toContainText("3.6 km from the start");

  // The whole photo, and from the album back to the hike.
  await one.getByRole("link").click();
  await page.getByRole("dialog").getByRole("button", { name: "Next photo" }).click();
  await expect(page.getByRole("dialog").getByRole("link", { name: "On the hike" })).toHaveCount(0);
  await page.getByRole("dialog").getByRole("button", { name: "Close" }).click();
  await expect(one).toContainText("7.1 km from the start");
  await page.goto(`/trips/${trip}/photos?photo=b`);
  await page.getByRole("dialog").getByRole("link", { name: "On the hike" }).click();
  await expect(one).toContainText("7.1 km from the start");

  await page.getByRole("button", { name: "Stop showing it" }).click();
  await page.getByRole("alertdialog").getByRole("button", { name: "Stop showing it" }).click();
  await expect(album.getByRole("link", { name: /See on the hike/ })).toHaveCount(0);
  await expect(album.getByRole("button", { name: "Show my hike: Lac du Merle" })).toBeVisible();
});

test("a video is on the hike where it was started", async ({ page, account: _ }) => {
  await walked(page, { shown: true, photos: [...photos, { id: "v", name: "Bo", takenAt: `${inDays(1)}T12:00:00`, video: { seconds: 42, size: 120e6 } }], body: () => PNG });
  const trip = await newTrip(page, { starts: inDays(0), ends: inDays(2) });
  await page.goto(`/trips/${trip}/photos?photo=v`);
  await page.getByRole("dialog").getByRole("link", { name: "On the hike" }).click();
  await expect(page.getByText(`${day}, 14.2 km, 2 photos, 1 video`)).toBeVisible();
  const one = page.getByRole("region", { name: "The video picked" });
  await expect(one).toContainText("5.3 km from the start");
  const name = `Video by Bo, ${day}, 12:00, 0:42`;
  await expect(page.getByRole("region", { name: "Map of Lac du Merle" }).getByRole("button", { name })).toHaveAttribute("aria-pressed", "true");
  await one.getByRole("link", { name }).click();
  await expect(page.getByRole("dialog").getByRole("button", { name: "Next photo" })).toBeVisible();
});

test("a camera an hour off: all of someone's photos move, and land on the hike", async ({ page, account: _ }) => {
  await walked(page, { shown: true, photos, body: () => PNG });
  const trip = await newTrip(page, { starts: inDays(0), ends: inDays(2) });
  await page.goto(`/trips/${trip}/photos`);
  await expect(page.getByRole("button", { name: /times wrong/ })).toHaveCount(0);
  await page.getByRole("button", { name: "Bo", exact: true }).click();
  await page.getByRole("button", { name: "Are Bo's times wrong?" }).click();
  const sheet = page.getByRole("dialog", { name: "Fix the times of Bo's photos" });
  const first = sheet.getByRole("listitem").first();
  await expect(sheet.getByRole("status")).toHaveText("As the camera said");
  await expect(first).toContainText("Not during a hike");
  await sheet.getByRole("button", { name: "One hour later" }).click();
  await expect(sheet.getByRole("status")).toHaveText("1 hour later");
  await expect(first).toContainText(/8:30 → .*, 9:30/);
  await expect(first).toContainText("During Lac du Merle");
  await sheet.getByRole("button", { name: "Save" }).click();
  await expect(sheet).toBeHidden();
  await expect(page.getByRole("link", { name: `Photo by Bo, ${day}, 9:30` })).toBeVisible();
  await expect(page.getByRole("link", { name: `Photo by Bo, ${day}, 14:00` })).toBeVisible();

  // Opened again, it starts from what was set.
  await page.getByRole("button", { name: "Are Bo's times wrong?" }).click();
  await expect(sheet.getByRole("status")).toHaveText("1 hour later");
  await sheet.getByRole("button", { name: "One hour earlier" }).click();
  await expect(first).toContainText(/8:30 → .*, 8:30/);
});

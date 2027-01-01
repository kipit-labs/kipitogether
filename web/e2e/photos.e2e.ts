import type { Page } from "@playwright/test";

import { dayName } from "../src/lib/dates";
import { expect, inDays, newTrip, test } from "./fixtures";

// kipitdocs's answers stand in: cmd/kipitogether's journeys test the server asking it. No service worker: it would answer
// the requests page.route changes.
test.use({ serviceWorkers: "block" });
test.afterEach(async ({ page }) => page.unrouteAll({ behavior: "ignoreErrors" }));

const PNG = Buffer.from("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==", "base64");
const file = (name: string, mimeType = "image/png") => ({ name, mimeType, buffer: PNG });

type Made = { id: string; by?: { kipitid: string; name: string }; takenAt: string; likes: number; liked: boolean; canDelete: boolean };
const of = (id: string, name: string, takenAt: string, more: Partial<Made> = {}): Made => ({ id, by: { kipitid: `sub-${name}`, name }, takenAt, likes: 0, liked: false, canDelete: false, ...more });

/** An album kipitdocs keeps, adding what is sent unless refuse says so. */
async function album(page: Page, photos: Made[], refuse: () => boolean = () => false) {
  const full = (p: Made) => ({ ...p, addedAt: "2027-06-20T10:00:00Z", width: 4, height: 3 });
  let n = 0;
  await page.route("**/api/trips/*/photos", (route) => {
    if (route.request().method() === "GET") return route.fulfill({ json: { canAdd: true, canLike: true, photos: photos.map(full), more: false } });
    if (refuse()) return route.fulfill({ status: 503, json: { error: "later", code: "app_away", params: { app: "kipitdocs" } } });
    const made = of(`new${++n}`, "Ana", `${inDays(1)}T10:0${n}:00`, { canDelete: true });
    photos.push(made);
    return route.fulfill({ status: 201, json: full(made) });
  });
  await page.route(/\/photos\/\w+\/(file|thumb)$/, (route) => route.fulfill({ contentType: "image/png", body: PNG }));
  await page.route(/\/photos\/\w+(\/like)?$/, (route) => {
    const [, id, like] = route.request().url().match(/photos\/(\w+)(\/like)?$/)!;
    const at = photos.findIndex((p) => p.id === id);
    if (!like) photos.splice(at, 1);
    else photos[at] = { ...photos[at], liked: route.request().method() === "PUT", likes: photos[at].likes + (route.request().method() === "PUT" ? 1 : -1) };
    return route.fulfill({ status: 204 });
  });
}

const day = (n: number) => dayName(inDays(n), "en");

async function add(page: Page, files: ReturnType<typeof file>[]) {
  const chooser = page.waitForEvent("filechooser");
  await page.getByRole("button", { name: "Add photos" }).first().click();
  await (await chooser).setFiles(files);
}

test("an album by day, someone's only, liked, and one's own deleted", async ({ page, account: _, phone }) => {
  await album(page, [
    of("c", "Bo", ""),
    of("b", "Ana", `${inDays(1)}T09:05:00`, { canDelete: true, likes: 2 }),
    of("a", "Bo", `${inDays(0)}T20:15:00`),
  ]);
  const trip = await newTrip(page, { starts: inDays(0), ends: inDays(2) });
  await page.goto(`/trips/${trip}`);
  await page.getByRole("link", { name: "Photos", exact: true }).click();
  if (phone) await expect(page.getByRole("navigation", { name: "Main" }).getByRole("link")).toHaveText(["Today", "Overview", "Plan", "Photos"]);

  await expect(page.getByRole("heading", { level: 2 })).toHaveText([day(0), day(1), "No date"]);
  await page.getByRole("button", { name: "Ana", exact: true }).click();
  await expect(page.getByRole("heading", { level: 2 })).toHaveText([day(1)]);
  await page.getByRole("button", { name: "Everyone" }).click();

  await page.getByRole("link", { name: `Photo by Bo, ${day(0)}, 20:15` }).click();
  const one = page.getByRole("dialog");
  await expect(one.getByRole("heading", { name: "Bo" })).toBeVisible();
  await expect(one.getByRole("button", { name: "Delete the photo" })).toHaveCount(0);
  await expect(one.getByRole("button", { name: "Previous photo" })).toBeDisabled();
  await one.getByRole("button", { name: "Next photo" }).click();
  await expect(one.getByRole("img", { name: `Photo by Ana, ${day(1)}, 9:05` })).toBeVisible();
  await one.getByRole("button", { name: "Like, 2 so far" }).click();
  await expect(one.getByRole("button", { name: "Like, 3 so far" })).toHaveAttribute("aria-pressed", "true");
  const download = page.waitForEvent("download");
  await one.getByRole("link", { name: "Download" }).click();
  await download;

  await one.getByRole("button", { name: "Delete the photo" }).click();
  await page.getByRole("alertdialog").getByRole("button", { name: "Delete" }).click();
  await expect(one.getByRole("heading", { name: "Bo" })).toBeVisible(); // the next one
  await page.keyboard.press("ArrowLeft");
  await expect(one).toContainText("20:15");
  await page.goBack(); // as a phone's back gesture
  await expect(one).toBeHidden();
  await expect(page.getByRole("heading", { level: 2 })).toHaveText([day(0), "No date"]);
});

test("many photos at once: one that fails doesn't stop the rest, and goes again", async ({ page, account: _ }) => {
  let asked = 0;
  await album(page, [], () => ++asked === 2);
  const trip = await newTrip(page, { starts: inDays(0), ends: inDays(2) });
  await page.goto(`/trips/${trip}/photos`);
  await expect(page.getByText("No photos yet")).toBeVisible();
  await add(page, [file("1.png"), file("2.png"), file("3.HEIC", "image/heic"), file("notes.txt", "text/plain")]);
  const sheet = page.getByRole("dialog", { name: "Photos added" });
  await expect(sheet.getByRole("status")).toHaveText("2 of 4 added");
  await expect(sheet.getByRole("alert")).toContainText("2 photos didn't go through");
  await expect(sheet.getByRole("alert")).toContainText("2.png: kipitdocs isn't answering.");
  await sheet.getByRole("button", { name: "Retry" }).click();
  await expect(sheet.getByRole("status")).toHaveText("3 of 4 added");
  await expect(sheet.getByRole("alert")).toContainText("notes.txt: kipitdocs refused this file.");
  await expect(sheet.getByRole("button", { name: "Retry" })).toHaveCount(0);
  await sheet.getByRole("button", { name: "Done" }).click();
  await expect(page.getByRole("region", { name: day(1) }).getByRole("link")).toHaveCount(3);
});

test("no kipitdocs, no photos in the nav", async ({ page, account: _ }) => {
  const trip = await newTrip(page);
  const asked = page.waitForResponse("**/photos");
  await page.goto(`/trips/${trip}`);
  await asked;
  await expect(page.getByRole("heading", { name: "To-dos" }).or(page.getByText("To-dos")).first()).toBeVisible();
  await expect(page.getByRole("link", { name: "Photos", exact: true })).toHaveCount(0);
});

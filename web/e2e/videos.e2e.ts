import { readFileSync } from "node:fs";

import type { Page } from "@playwright/test";

import { dayName } from "../src/lib/dates";
import { expect, inDays, newTrip, test } from "./fixtures";

// kipitdocs's answers stand in, as in photos.e2e.ts.
test.use({ serviceWorkers: "block" });
test.afterEach(async ({ page }) => page.unrouteAll({ behavior: "ignoreErrors" }));

const MB = 2 ** 20;
const CLIP = readFileSync(new URL("files/clip.mp4", import.meta.url)); // 3 seconds in VP9: Playwright's Chromium plays no H.264
const PNG = Buffer.from("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==", "base64");

type Sent = { id: string; name: string; size: number; sent: number };

/** An album keeping videos; those on their way are in uploads. signal is whether there is any, file what a video's is. */
async function album(page: Page, { uploads = [], file = CLIP, signal = () => true }: { uploads?: Sent[]; file?: Buffer; signal?: (at: number) => boolean } = {}) {
  const of = (id: string, more: object) => ({ id, by: { kipitid: "sub-Ana", name: "Ana" }, takenAt: `${inDays(0)}T10:00:00`, addedAt: "2027-06-20T10:00:00Z", shift: 0, width: 4, height: 3, likes: 0, liked: false, canDelete: true, ...more });
  const photos = [of("p1", {}), of("v1", { takenAt: `${inDays(0)}T12:48:00`, video: { seconds: 75, size: 120e6 } })];
  const pictures: string[] = [];
  await page.route("**/api/trips/*/photos", (route) => route.fulfill({ json: { canAdd: true, canLike: true, photos, more: false, uploads } }));
  await page.route(/\/photos\/\w+\/thumb$/, (route) => route.fulfill({ contentType: "image/png", body: PNG }));
  await page.route(/\/photos\/\w+\/file$/, (route) => route.fulfill({ contentType: "video/mp4", body: file }));
  await page.route("**/api/trips/*/videos", (route) => {
    const { name, size } = route.request().postDataJSON() as Sent;
    let u = uploads.find((v) => v.name === name && v.size === size);
    if (!u) uploads.push((u = { id: `u${uploads.length + 1}`, name, size, sent: 0 }));
    return route.fulfill({ json: u });
  });
  await page.route(/\/videos\/\w+(\/thumb)?(\?at=\d+)?$/, (route) => {
    const [, id, thumb, at] = route.request().url().match(/videos\/(\w+)(\/thumb)?(?:\?at=(\d+))?$/)!;
    const u = uploads.findIndex((v) => v.id === id);
    if (thumb) {
      pictures.push(id);
      return route.fulfill({ status: 204 });
    }
    if (route.request().method() === "DELETE") {
      uploads.splice(u, 1);
      return route.fulfill({ status: 204 });
    }
    if (!signal(Number(at))) return route.abort("internetdisconnected");
    const sent = Math.min(uploads[u].size, Number(at) + 8 * MB);
    uploads[u].sent = sent;
    if (sent < uploads[u].size) return route.fulfill({ json: { sent } });
    const photo = of(id, { takenAt: `${inDays(1)}T09:00:00`, video: { seconds: 42, size: uploads[u].size } });
    photos.push(photo);
    uploads.splice(u, 1);
    return route.fulfill({ json: { sent, photo } });
  });
  return pictures;
}

const video = (name: string, size: number) => ({ name, mimeType: "video/mp4", buffer: Buffer.concat([CLIP, Buffer.alloc(size - CLIP.length)]) });
const day = (n: number) => dayName(inDays(n), "en");

async function pick(page: Page, button: string, files: ReturnType<typeof video>[]) {
  const chooser = page.waitForEvent("filechooser");
  await page.getByRole("button", { name: button }).first().click();
  await (await chooser).setFiles(files);
}

test("a video goes in pieces, through a lost signal and a pause, and is in the album", async ({ page, account: _, phone }) => {
  let signal = false;
  const pictures = await album(page, { signal: (at) => at === 0 || signal });
  const trip = await newTrip(page, { starts: inDays(0), ends: inDays(2) });
  await page.goto(`/trips/${trip}/photos`);
  await expect(page.getByRole("region", { name: day(0) })).toContainText("1 photo, 1 video");
  await pick(page, "Add photos or videos", [video("lake.mp4", 20 * MB)]);
  const sheet = page.getByRole("dialog", { name: "Adding photos and videos" });
  const row = sheet.getByRole("listitem").filter({ hasText: "lake.mp4" });
  await expect(row).toContainText("No signal. 8 of 21 MB are safe");
  await row.getByRole("button", { name: "Pause lake.mp4" }).click();
  await expect(row).toContainText("Paused at 8 of 21 MB");
  signal = true;
  await row.getByRole("button", { name: "Go on with lake.mp4" }).click();
  const ended = page.getByRole("dialog", { name: "Photos and videos added" });
  await expect(ended.getByRole("listitem")).toContainText("Added", { timeout: 20_000 }); // WebKit may never say it can't draw it
  await ended.getByRole("button", { name: "Done" }).click();
  await expect(page.getByRole("region", { name: day(1) })).toContainText("1 video");
  await expect(page.getByRole("link", { name: `Video by Ana, ${day(1)}, 9:00, 0:42` })).toBeVisible();
  if (!phone) expect(pictures).toEqual(["u1"]); // drawn from the file; what WebKit plays here depends on the system
});

test("a video left unfinished goes on once picked again, or is forgotten", async ({ page, account: _ }) => {
  await album(page, { uploads: [{ id: "u1", name: "lake.mp4", size: 12 * MB, sent: 8 * MB }, { id: "u2", name: "fire.mp4", size: 90e6, sent: 20e6 }] });
  const trip = await newTrip(page, { starts: inDays(0), ends: inDays(2) });
  await page.goto(`/trips/${trip}/photos`);
  const left = page.getByRole("region", { name: "2 videos aren't finished" });
  await expect(left.getByRole("listitem")).toHaveText([/lake\.mp4.*8 of 13 MB sent/, /fire\.mp4.*20 of 90 MB sent/]);
  await left.getByRole("button", { name: "Forget fire.mp4" }).click();
  await expect(page.getByRole("region", { name: "1 video isn't finished" })).toBeVisible();
  await pick(page, "Pick it again", [video("lake.mp4", 12 * MB)]);
  const ended = page.getByRole("dialog", { name: "Photos and videos added" });
  await expect(ended.getByRole("listitem")).toContainText("Added", { timeout: 20_000 }); // WebKit may never say it can't draw it
  await ended.getByRole("button", { name: "Done" }).click();
  await expect(page.getByText("isn't finished")).toHaveCount(0);
});

test("a video plays where it is, and goes as a photo does", async ({ page, account: _, phone }) => {
  test.skip(phone, "what WebKit plays here depends on the system");
  await album(page);
  const trip = await newTrip(page, { starts: inDays(0), ends: inDays(2) });
  await page.goto(`/trips/${trip}/photos`);
  await page.getByRole("link", { name: `Video by Ana, ${day(0)}, 12:48, 1:15` }).click();
  const player = page.getByLabel("Video by Ana").and(page.locator("video"));
  await expect.poll(() => player.evaluate((v: HTMLVideoElement) => v.duration)).toBe(3);
  await player.evaluate((v: HTMLVideoElement) => v.play());
  await expect.poll(() => player.evaluate((v: HTMLVideoElement) => v.currentTime)).toBeGreaterThan(0.2);
  await page.getByRole("button", { name: "Delete the video" }).click();
  await expect(page.getByRole("alertdialog", { name: "Delete this video?" })).toBeVisible();
});

test("a video the browser can't play can be downloaded", async ({ page, account: _ }) => {
  await album(page, { file: Buffer.from("no video a browser knows") });
  const trip = await newTrip(page, { starts: inDays(0), ends: inDays(2) });
  await page.goto(`/trips/${trip}/photos`);
  await page.getByRole("link", { name: "Video by Ana" }).click();
  await expect(page.getByRole("alert")).toContainText("This browser can't play this video");
  await expect(page.getByRole("link", { name: "Download, 120 MB" })).toHaveAttribute("download", "");
});

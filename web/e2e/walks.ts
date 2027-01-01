import type { Page } from "@playwright/test";

import { inDays } from "./fixtures";

// A hike recorded in kipitrek and photos in kipitdocs, as the server would answer: cmd/kipitogether's journeys test it. So
// is the map's style, which is another site's.

/** Eight hours around a lake, from 9:00 where the trip is, Paris. */
const turn = Array.from({ length: 81 }, (_, i) => i / 80);
const track = [turn.map((a) => [6.03 - 0.03 * Math.cos(2 * Math.PI * a) + 0.006 * Math.sin(14 * a), 45.2 + 0.02 * Math.sin(2 * Math.PI * a) + 0.003 * Math.sin(23 * a), Math.round(28800 * a), Math.round(14200 * a)])];

export async function walked(page: Page, { shown = false, photos, body, type = "image/png" }: { shown?: boolean; photos: { id: string; name: string; takenAt: string; video?: { seconds: number; size: number } }[]; body: (id: string) => Buffer | string; type?: string }) {
  // How many hours ahead of UTC it is there.
  const paris = new Date(new Date(`${inDays(1)}T12:00:00Z`).toLocaleString("en-US", { timeZone: "Europe/Paris" })).getHours() - 12;
  const walk = { id: "w1", name: "Lac du Merle", owner: "someone", startedAt: new Date(Date.parse(`${inDays(1)}T09:00:00Z`) - paris * 3_600_000).toISOString(), durationS: 28800, distanceM: 14200, elevationGainM: 1050 };
  const clocks: Record<string, number> = {};
  await page.route(/basemaps\.cartocdn\.com/, (route) => route.fulfill({ json: { version: 8, sources: {}, layers: [] } }));
  await page.route("**/api/trips/*/photos", (route) =>
    route.fulfill({
      json: {
        canAdd: true, canLike: true, more: false,
        photos: photos.map(({ id, name, takenAt, video }) => {
          const shift = clocks[`sub-${name}`] ?? 0;
          const at = takenAt && new Date(Date.parse(`${takenAt}Z`) + shift * 60_000).toISOString().slice(0, 19);
          return { id, by: { kipitid: `sub-${name}`, name }, takenAt: at, shift, addedAt: "2027-06-20T10:00:00Z", width: 4, height: 3, likes: 0, liked: false, canDelete: false, video };
        }),
      },
    }),
  );
  await page.route(/\/photos\/(\w+)\/(file|thumb)$/, (route) => route.fulfill({ contentType: type, body: body(route.request().url().match(/photos\/(\w+)\//)![1]) }));
  await page.route("**/api/trips/*/photo-clocks/*", (route) => {
    clocks[route.request().url().split("/").pop()!] = route.request().postDataJSON().minutes;
    return route.fulfill({ status: 204 });
  });
  await page.route("**/api/trips/*/my-walks", (route) => route.fulfill({ json: [{ ...walk, owner: "" }] }));
  await page.route("**/api/trips/*/walks", (route) => route.fulfill({ json: shown ? [walk] : [] }));
  await page.route("**/api/trips/*/walks/w1", (route) => {
    const method = route.request().method();
    if (method === "GET") return route.fulfill(shown ? { json: { ...walk, track } } : { status: 404, json: { error: "not found", code: "not_found" } });
    shown = method === "PUT";
    return route.fulfill({ status: 204 });
  });
}

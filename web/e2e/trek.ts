import type { Page } from "@playwright/test";

// kipitrek's answers stand in, and the hikes the server would keep: cmd/kipitogether's journeys test both. So does the
// map's style, which is another site's.

export const TREK = "https://trek.example.com";
/** A loop up a hill and back, in the Vercors. */
const turn = Array.from({ length: 41 }, (_, i) => (i / 40) * 2 * Math.PI);
const height = (a: number) => Math.round(1543 - 543 * Math.cos(a));
export const loop = {
  id: "h1",
  url: `${TREK}/hikes/h1`,
  name: "Grand Veymont loop",
  distanceM: 14200,
  elevationGainM: 1086,
  elevationLossM: 1086,
  maxEleM: 2086,
  walkS: 22_400,
  near: [5.51, 44.87],
  profile: turn.map((a) => [Math.round((a / (2 * Math.PI)) * 14200), height(a)]),
};
const track = [turn.map((a) => [5.51 - 0.02 * Math.cos(a), 44.87 + 0.015 * Math.sin(a), height(a)])];
export const walk = { ...loop, id: "h2", url: `${TREK}/hikes/h2`, name: "Lake walk", distanceM: 4100, elevationGainM: 0, elevationLossM: 0, maxEleM: undefined, profile: undefined, walkS: 3000 };

/** Has the person's planned hikes be those, and an event made from one have it, as of owner; "" is the person. */
export async function trek(page: Page, hikes: object[], owner = "") {
  const me = owner || (await (await page.request.get("/api/me")).json()).id;
  const hiked = new Set<string>();
  await page.route(/basemaps\.cartocdn\.com/, (route) => route.fulfill({ json: { version: 8, sources: {}, layers: [] } }));
  await page.route("**/api/trips/*/hikes", async (route) => {
    if (route.request().method() === "GET") return route.fulfill({ json: { url: `${TREK}/plan`, hikes } });
    const { day, starts, ends } = route.request().postDataJSON();
    const made = await page.request.post(route.request().url().replace(/hikes$/, "events"), { data: { day, starts, ends, title: loop.name, note: "", place: "", version: 0 } });
    hiked.add((await made.json()).id);
    return route.fulfill({ response: made });
  });
  await page.route(/\/api\/trips\/\w+$/, async (route) => {
    if (route.request().method() !== "GET") return route.fallback();
    const response = await route.fetch();
    const plan = await response.json();
    for (const e of plan.events) if (hiked.has(e.id)) e.hike = { ...loop, owner: me };
    return route.fulfill({ response, json: plan });
  });
  await page.route("**/api/trips/*/events/*/hike", (route) => route.fulfill({ json: { ...loop, owner: me, track } }));
}

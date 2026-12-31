import { DatabaseSync } from "node:sqlite";
import type { Page } from "@playwright/test";

import { expect, home } from "./fixtures";

// Two friends on the real server. The provider here (e2e/oidc.mjs) keeps no friends: the app is told it is connected to a
// kipitid, whose answers stand in, and the friendship is put in the database as its sync would. cmd/kipitogether's journeys
// test that side. The tests using it block service workers, which would answer the requests page.route changes.

export const link = (page: Page, name: string | RegExp) => page.getByRole("link", { name }).filter({ visible: true });

export const idOf = async (page: Page): Promise<string> => (await (await page.request.get("/api/auth/state")).json()).user.id;

export function befriend(...ids: [string, string]) {
  const [a, b] = ids.sort();
  const db = new DatabaseSync("e2e-data/kipitogether.db", { timeout: 5000 });
  const now = new Date().toISOString();
  db.prepare("INSERT INTO friendships (user_a, user_b, requested_by, created_at, accepted_at) VALUES (?, ?, ?, ?, ?)").run(a, b, a, now, now);
  db.close();
}

/** Has page's app connected to a kipitid, with these friends. */
export async function connected(page: Page, friends: { id: string; name: string }[]) {
  await page.route("**/api/auth/state", async (route) => {
    const res = await route.fetch();
    await route.fulfill({ response: res, json: { ...(await res.json()), account: "https://id.example.com/account" } });
  });
  await page.route("**/api/social/connections", (route) => route.fulfill({ json: { friends, incoming: [], outgoing: [] } }));
  await page.route("**/api/social/blocks", (route) => route.fulfill({ json: [] }));
  await page.reload();
  await expect(home(page)).toBeVisible();
}

export async function pick(page: Page, field: string, option: string) {
  await page.getByRole("combobox", { name: field }).click();
  await page.getByRole("option", { name: option }).click();
}

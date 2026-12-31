import type { Page } from "@playwright/test";

import { expect, inDays, newTrip, test } from "./fixtures";
import { pick } from "./friends";

// kipitspend's answers stand in: cmd/kipitogether's journeys test the server asking it. No service worker: it would answer
// the requests page.route changes.
test.use({ serviceWorkers: "block" });
test.afterEach(async ({ page }) => page.unrouteAll({ behavior: "ignoreErrors" }));

const money = {
  url: "https://spend.example.com/spaces/01SPEND",
  currency: "EUR",
  budget: 80000,
  spent: 38800,
  canAdd: true,
  members: [
    { id: "m1", name: "Ana", me: true, balance: 1225 },
    { id: "m2", name: "Bo", balance: -1225 },
  ],
  categories: [
    { id: "c1", name: "Food" },
    { id: "c2", name: "Transport" },
  ],
};

/** Has kipitspend answer with what now() is: a body, or an error's status and code. */
const spend = (page: Page, now: () => object | null, status = () => 200) =>
  page.route("**/api/trips/*/money", (route) => route.fulfill({ status: status(), json: now() }));

const budget = (page: Page) => page.getByRole("region", { name: "Budget" });

test("the trip's budget, and an expense added to it", async ({ page, account: _ }) => {
  let now = money;
  await spend(page, () => now);
  const sent: Record<string, unknown>[] = [];
  let refused = true;
  await page.route("**/api/trips/*/expenses", async (route) => {
    sent.push(route.request().postDataJSON());
    if (refused) return route.fulfill({ status: 503, json: { error: "away", code: "app_away", params: { app: "kipitspend" } } });
    now = { ...money, spent: 81250 };
    return route.fulfill({ status: 204 });
  });
  const trip = await newTrip(page, { starts: inDays(0), ends: inDays(2) });
  await page.goto(`/trips/${trip}`);
  await expect(budget(page)).toContainText("€412 left");
  await expect(budget(page)).toContainText("€388 of €800 spent");
  await expect(budget(page)).toContainText("You get back €12.25 so far.");
  await expect(budget(page).getByRole("link", { name: "kipitspend" })).toHaveAttribute("href", money.url);

  await budget(page).getByRole("button", { name: "Add expense" }).click();
  await page.getByLabel("Amount (EUR)").fill("424,5o");
  await page.getByRole("button", { name: "Add", exact: true }).click();
  await expect(page.getByText("Write an amount above zero, like 12.30.")).toBeVisible();
  await page.getByLabel("Amount (EUR)").fill("424,50");
  await page.getByLabel("What for").fill("Hut");
  await pick(page, "Paid by", "Bo");
  await pick(page, "Category", "Transport");
  await page.getByRole("button", { name: "Add", exact: true }).click();
  // Refused: what was typed stays, and goes again with the same key.
  await expect(page.getByText("kipitspend isn't answering. Try again in a few minutes.")).toBeVisible();
  refused = false;
  await page.getByRole("button", { name: "Add", exact: true }).click();
  await expect(page.getByRole("dialog")).toBeHidden();
  await expect(budget(page)).toContainText("€12.50 over budget");
  expect(sent).toHaveLength(2);
  expect(sent[1]).toEqual(sent[0]);
  expect(sent[0]).toEqual({ amount: 42450, note: "Hut", paidBy: "m2", categoryId: "c2", date: inDays(0), key: expect.stringMatching(/^[0-9A-Z]{26}$/) });

  // On the trail too.
  await page.goto(`/trips/${trip}/today`);
  await page.getByRole("button", { name: "Add expense" }).click();
  await expect(page.getByLabel("Amount (EUR)")).toBeFocused();
});

test("without kipitspend, the trip says nothing of money", async ({ page, account: _ }) => {
  const trip = await newTrip(page);
  const asked = page.waitForResponse("**/api/trips/*/money");
  await page.goto(`/trips/${trip}`);
  expect(await (await asked).json()).toBeNull();
  await expect(page.getByRole("heading", { name: "Questions" })).toBeVisible();
  await expect(page.getByRole("heading", { name: "Budget" })).toHaveCount(0);
  await page.getByRole("button", { name: "Add", exact: true }).click();
  await expect(page.getByRole("menuitem", { name: "To-do" })).toBeVisible();
  await expect(page.getByRole("menuitem", { name: "Expense" })).toHaveCount(0);
});

test("the budget says when it can't be read, and the trip stays", async ({ page, account: _ }) => {
  let code = "app_away";
  await spend(page, () => (code ? { error: code, code, params: { app: "kipitspend" } } : { ...money, budget: 0, spent: 0, canAdd: false, members: [] }), () => (code ? 503 : 200));
  const trip = await newTrip(page);
  await page.goto(`/trips/${trip}`);
  await expect(budget(page)).toContainText("kipitspend isn't answering.");
  code = "";
  await budget(page).getByRole("button", { name: "Retry" }).click();
  await expect(budget(page)).toContainText("Nothing spent yet.");
  await expect(page.getByRole("button", { name: "Add expense" })).toHaveCount(0);

  code = "kipitid_session_over";
  await page.reload();
  await expect(budget(page).getByRole("link", { name: "Sign in again" })).toHaveAttribute("href", `/api/auth/oidc/start?prompt=login&next=%2Ftrips%2F${trip}`);
});

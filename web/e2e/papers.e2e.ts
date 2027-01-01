import type { Page } from "@playwright/test";

import { dayName } from "../src/lib/dates";
import { expect, inDays, newTrip, test } from "./fixtures";
import { pick } from "./friends";

// kipitdocs's and kipitspend's answers stand in: cmd/kipitogether's journeys test the server asking them. No service
// worker: it would answer the requests page.route changes.
test.use({ serviceWorkers: "block" });
test.afterEach(async ({ page }) => page.unrouteAll({ behavior: "ignoreErrors" }));

const ID = "01JDZ0000000000000000000ZV";
const url = "https://docs.example.com/spaces/01DOCS";
const money = {
  url: "https://spend.example.com/spaces/01SPEND",
  currency: "EUR",
  budget: 80000,
  spent: 38800,
  canAdd: true,
  members: [
    { id: "m1", name: "Ana", me: true, balance: 0 },
    { id: "m2", name: "Bo", balance: 0 },
  ],
  categories: [{ id: "c1", name: "Transport" }],
};
const ticket = { kind: "train", from: "Lyon", to: "Grenoble", place: "", date: inDays(1), starts: "08:12", ends: "09:35", price: 2450, currency: "EUR", unsure: ["starts"] };
const file = { name: "billet.pdf", mimeType: "application/pdf", buffer: Buffer.from("%PDF-1.4 made up") };

/** Has kipitdocs read what is added as paper() says, on the second time it is asked. */
async function docs(page: Page, paper: () => object) {
  const papers: object[] = [];
  let asked = 0;
  await page.route("**/api/trips/*/papers", (route) => route.fulfill({ json: { url, canAdd: true, documents: papers, more: false } }));
  await page.route("**/api/trips/*/papers?name=*", (route) => {
    papers.splice(0, 1, { id: ID, title: "billet", status: "waiting" });
    return route.fulfill({ status: 201, json: papers[0] });
  });
  await page.route(`**/api/trips/*/papers/${ID}`, (route) => route.fulfill({ json: asked++ ? { id: ID, title: "billet", ...paper() } : papers[0] }));
}

const card = (page: Page) => page.getByRole("region", { name: "Tickets and papers" });

async function add(page: Page, what = file) {
  const chooser = page.waitForEvent("filechooser");
  await card(page).getByRole("button", { name: "Add a photo or file" }).click();
  await (await chooser).setFiles(what);
}

test("a ticket is read, checked, and in the plan with its price", async ({ page, account: _ }) => {
  await docs(page, () => ({ status: "read", kind: "ticket", ticket }));
  await page.route("**/api/trips/*/money", (route) => route.fulfill({ json: money }));
  const spent: Record<string, unknown>[] = [];
  await page.route("**/api/trips/*/expenses", (route) => {
    spent.push(route.request().postDataJSON());
    return route.fulfill({ status: 204 });
  });
  const trip = await newTrip(page, { starts: inDays(0), ends: inDays(2) });
  await page.goto(`/trips/${trip}`);
  await expect(card(page)).toContainText("Nothing yet.");
  await add(page);
  await expect(page.getByRole("status").filter({ hasText: "Reading it." })).toBeVisible();

  const sheet = page.getByRole("dialog", { name: "What is it?" });
  await expect(sheet.getByLabel("What", { exact: true })).toHaveValue("Train Lyon → Grenoble");
  await expect(sheet.getByRole("combobox", { name: "Day" })).toHaveText(dayName(inDays(1), "en"));
  await expect(sheet.getByLabel("Starts")).toHaveValue("08:12");
  await expect(sheet.getByLabel("Ends")).toHaveValue("09:35");
  await expect(sheet.getByLabel("Place")).toHaveValue("Lyon");
  await expect(sheet.getByText("Hard to read, please check")).toHaveCount(1);
  await expect(sheet.getByLabel("Amount (EUR)")).toHaveValue("24.50");

  // The plan refuses it once the price went in: tried again, the price doesn't go a second time.
  let refused = true;
  await page.route("**/api/trips/*/events", (route) => (refused ? route.fulfill({ status: 503, json: { error: "later", code: "app_away", params: { app: "It" } } }) : route.fallback()));
  await sheet.getByLabel("Starts").fill("08:15");
  await pick(page, "Paid by", "Bo");
  await sheet.getByRole("button", { name: "Add to the plan" }).click();
  await expect(sheet.getByText("The price is in the budget.")).toBeVisible();
  refused = false;
  await sheet.getByRole("button", { name: "Add to the plan" }).click();
  await expect(sheet).toBeHidden();
  expect(spent).toEqual([{ amount: 2450, note: "Train Lyon → Grenoble", paidBy: "m2", categoryId: "c1", date: inDays(0), key: expect.stringMatching(/^[0-9A-Z]{26}$/) }]);
  await expect(card(page).getByRole("link", { name: "billet" })).toHaveAttribute("href", `${url}/documents/${ID}`);

  await page.goto(`/trips/${trip}/plan?day=2`);
  const event = page.getByRole("listitem").filter({ hasText: "Train Lyon → Grenoble" }).last();
  await expect(event).toContainText("8:15 – 9:35");
  await expect(event.getByRole("link", { name: "Ticket" })).toHaveAttribute("href", `${url}/documents/${ID}`);
});

test("a ticket that can't be read, or for another day, is filled in by hand", async ({ page, account: _ }) => {
  let paper: object = { status: "failed" };
  await docs(page, () => paper);
  const trip = await newTrip(page, { starts: inDays(0), ends: inDays(2) });
  await page.goto(`/trips/${trip}`);
  await add(page);
  const sheet = page.getByRole("dialog", { name: "What is it?" });
  await expect(sheet).toContainText("We couldn't read this one");
  await expect(sheet.getByRole("radio", { name: "Paper" })).toBeChecked();
  await expect(sheet.getByRole("radio", { name: "Expense" })).toHaveCount(0); // no kipitspend
  await sheet.getByRole("radio", { name: "Event" }).click();
  await expect(sheet.getByLabel("What", { exact: true })).toHaveValue("billet");
  await expect(sheet).toContainText("We found no date.");
  await expect(sheet.getByText("Add the price to the budget")).toHaveCount(0); // no kipitspend
  await sheet.getByRole("button", { name: "Close" }).click();

  paper = { status: "read", kind: "ticket", ticket: { ...ticket, date: "2031-07-03" } };
  await add(page);
  await expect(sheet).toContainText("3 July 2031, which isn't a day of this trip.");
  await pick(page, "Day", dayName(inDays(2), "en"));
  await sheet.getByRole("button", { name: "Add to the plan" }).click();
  await expect(sheet).toBeHidden();
});

test("a file kipitdocs wouldn't take is refused before it is sent", async ({ page, account: _ }) => {
  await docs(page, () => ({}));
  const trip = await newTrip(page);
  await page.goto(`/trips/${trip}`);
  await add(page, { name: "notes.txt", mimeType: "text/plain", buffer: Buffer.from("hello") });
  await expect(page.getByRole("alert")).toContainText("It takes PDF, JPEG and PNG files");
  await expect(page.getByRole("button", { name: "Retry" })).toHaveCount(0);
});

const receipt = { shop: "Auberge du Lac", date: inDays(0), total: 8150, currency: "EUR", unsure: ["total"] };
const photo = {
  name: "IMG_1.png",
  mimeType: "image/png",
  buffer: Buffer.from("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==", "base64"),
};

test("a photo of a receipt is an expense once checked", async ({ page, account: _ }) => {
  let paper: object = { status: "read", kind: "receipt", receipt, ticket: { ...ticket, kind: "", from: "", to: "" } };
  await docs(page, () => paper);
  await page.route("**/api/trips/*/money", (route) => route.fulfill({ json: money }));
  const spent: Record<string, unknown>[] = [];
  let refused = true;
  await page.route("**/api/trips/*/expenses", (route) => {
    spent.push(route.request().postDataJSON());
    return refused ? route.fulfill({ status: 503, json: { error: "later", code: "app_away", params: { app: "It" } } }) : route.fulfill({ status: 204 });
  });
  const trip = await newTrip(page, { starts: inDays(0), ends: inDays(2) });
  await page.goto(`/trips/${trip}`);
  await add(page, photo);
  const sheet = page.getByRole("dialog", { name: "What is it?" });
  await expect(sheet.getByRole("radio", { name: "Expense" })).toBeChecked();
  await expect(sheet.getByLabel("Amount (EUR)")).toHaveValue("81.50");
  await expect(sheet.getByLabel("What for")).toHaveValue("Auberge du Lac");
  await expect(sheet.getByText("Hard to read, please check")).toHaveCount(1);
  await sheet.getByRole("button", { name: "See the whole photo" }).click();
  await expect(sheet.getByRole("img", { name: "The photo added" })).toHaveJSProperty("naturalWidth", 1);

  // Refused, looked at as an event, then sent again: still the same expense.
  await sheet.getByLabel("Amount (EUR)").fill("81.60");
  await sheet.getByRole("button", { name: "Add expense" }).click();
  await expect.poll(() => spent.length).toBe(1);
  refused = false;
  await sheet.getByRole("radio", { name: "Event" }).click();
  await expect(sheet.getByLabel("Place")).toBeVisible();
  await sheet.getByRole("radio", { name: "Expense" }).click();
  await sheet.getByRole("button", { name: "Add expense" }).click();
  await expect(sheet).toBeHidden();
  expect(spent).toHaveLength(2);
  expect(spent[1]).toEqual({ amount: 8150, note: "Auberge du Lac", paidBy: "m1", categoryId: "c1", date: inDays(0), key: spent[0].key });

  // In another currency, the amount is for the person to write.
  paper = { status: "read", kind: "receipt", receipt: { ...receipt, currency: "GBP" } };
  await add(page, photo);
  await expect(sheet).toContainText("It says 81.50 GBP. Write it in EUR.");
  await expect(sheet.getByLabel("Amount (EUR)")).toHaveValue("");
});

test("anything else is only kept", async ({ page, account: _ }) => {
  await docs(page, () => ({ status: "read", kind: "" }));
  await page.route("**/api/trips/*/money", (route) => route.fulfill({ json: money }));
  const trip = await newTrip(page);
  await page.goto(`/trips/${trip}`);
  await add(page, photo);
  const sheet = page.getByRole("dialog", { name: "What is it?" });
  await expect(sheet.getByRole("radio", { name: "Paper" })).toBeChecked();
  await expect(sheet).toContainText("It is with the trip's papers");
  await sheet.getByRole("button", { name: "Done" }).click();
  await expect(sheet).toBeHidden();
  await expect(card(page).getByRole("link", { name: "billet" })).toBeVisible();
});

test("a plain picture goes to the trip's photos instead", async ({ page, account: _ }) => {
  await docs(page, () => ({ status: "read", kind: "" }));
  await page.route("**/api/trips/*/photos", (route) => route.fulfill({ json: { canAdd: true, canLike: true, photos: [], more: false } }));
  let moved = 0;
  await page.route(`**/api/trips/*/papers/${ID}/photo`, (route) => {
    moved++;
    return route.fulfill({ status: 201, json: { id: "p", takenAt: "", addedAt: "2027-06-20T10:00:00Z", width: 1, height: 1, likes: 0, liked: false, canDelete: true } });
  });
  const trip = await newTrip(page, { starts: inDays(0), ends: inDays(2) });
  await page.goto(`/trips/${trip}`);
  await add(page, photo);
  const sheet = page.getByRole("dialog", { name: "What is it?" });
  await expect(sheet.getByRole("radio", { name: "Photo" })).toBeChecked();
  await sheet.getByRole("button", { name: "Add to the photos" }).click();
  await expect(sheet).toBeHidden();
  await expect(page.getByText("It is in the trip's photos")).toBeVisible();
  expect(moved).toBe(1);
});

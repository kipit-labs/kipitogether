import { dayName } from "../src/lib/dates";
import { expect, inDays, newTrip, test } from "./fixtures";
import { pick } from "./friends";
import { loop, TREK, trek, walk } from "./trek";

// No service worker: it would answer the requests page.route changes.
test.use({ serviceWorkers: "block" });
test.afterEach(async ({ page }) => page.unrouteAll({ behavior: "ignoreErrors" }));

test("a planned hike goes in the plan, with when it is back", async ({ page, account: _ }) => {
  await trek(page, [loop, walk]);
  const trip = await newTrip(page, { starts: "2031-06-13", ends: "2031-06-15" });
  await page.goto(`/trips/${trip}/plan`);
  await page.getByRole("button", { name: "Hike", exact: true }).click();
  const sheet = page.getByRole("dialog", { name: "Add a hike" });
  await expect(sheet.getByRole("link", { name: "Plan another in kipitrek" })).toHaveAttribute("href", `${TREK}/plan`);
  await expect(sheet.getByRole("button", { name: /Lake walk/ })).toContainText("4.1 km, about 50 min");
  await sheet.getByRole("button", { name: /Grand Veymont loop/ }).click();
  await expect(sheet).toContainText("14.2 km, 1,086 m up, about 6 h 15");
  await expect(sheet.getByRole("status")).toContainText("Back about 15:15, without breaks. Dark at 22:0");
  await sheet.getByLabel("Leaves").fill("18:00");
  await expect(sheet.getByRole("status")).toContainText(/Back about 0:15, after dark \(22:0\d\)\. Leave earlier\?/);
  await sheet.getByLabel("Leaves").fill("08:30");
  await pick(page, "Day", dayName("2031-06-14", "en"));
  await expect(sheet).toContainText("Everyone on the trip will see this route");
  await sheet.getByRole("button", { name: "Add to the plan" }).click();
  await expect(sheet).toBeHidden();

  await page.goto(`/trips/${trip}/plan?day=2`); // a phone shows a day at a time
  const event = page.getByRole("listitem").filter({ hasText: loop.name });
  await expect(event).toContainText("8:30 – 14:45");
  await expect(event.getByRole("img", { name: `Heights of ${loop.name}` })).toBeVisible();
  await event.getByRole("button", { name: `Route of ${loop.name}` }).click();
  const route = page.getByRole("dialog", { name: loop.name });
  await expect(route.getByRole("region", { name: `Map of ${loop.name}` })).toBeVisible();
  await expect(route).toContainText("2,086 m");
  await expect(route).toContainText("Your route from kipitrek.");
  await expect(route.getByRole("link", { name: "Open in kipitrek" })).toHaveAttribute("href", loop.url);
  await expect(route.getByRole("link", { name: "GPX" })).toHaveAttribute("href", /\/events\/\w+\/hike\.gpx$/);

  const id = /events\/(\w+)\/hike/.exec((await route.getByRole("link", { name: "GPX" }).getAttribute("href"))!)![1];
  await page.goto(`/trips/${trip}/plan?hike=${id}`); // as kipitchat links to it
  await expect(route).toBeVisible();
  await route.getByRole("button", { name: "Close" }).click();
  await expect(route).toBeHidden();
  await expect(event).toBeVisible(); // its day, on a phone too
  await page.goto(`/trips/${trip}`);
  await expect(page.getByRole("region", { name: "Saturday's hike" })).toContainText(loop.name);
  await page.getByRole("button", { name: `Route of ${loop.name}` }).click();
  await route.getByRole("button", { name: "Remove" }).click();
  await page.getByRole("alertdialog").getByRole("button", { name: "Remove" }).click();
  await expect(route).toBeHidden();
  await expect(page.getByRole("region", { name: "Saturday's hike" })).toHaveCount(0);
});

test("on the day, the hike says when it is back, and its route opens without signal", async ({ page, context, account: _ }) => {
  await trek(page, [loop], "someone");
  const trip = await newTrip(page, { starts: inDays(0), ends: inDays(1) });
  await page.goto(`/trips/${trip}/plan`);
  await page.getByRole("button", { name: "Hike", exact: true }).click();
  const sheet = page.getByRole("dialog", { name: "Add a hike" });
  await sheet.getByRole("button", { name: /Grand Veymont loop/ }).click();
  await sheet.getByLabel("Leaves").fill("00:00"); // on whenever this runs, until it is back
  await sheet.getByRole("button", { name: "Add to the plan" }).click();
  await expect(sheet).toBeHidden();
  await page.clock.setFixedTime(new Date(`${inDays(0)}T03:00:00`));
  const loaded = page.waitForResponse("**/hike");
  await page.goto(`/trips/${trip}/today`);
  await loaded;
  const now = page.getByRole("region", { name: loop.name });
  await expect(now).toContainText("6:15");
  await expect(now.getByRole("img", { name: `Map of ${loop.name}` })).toBeVisible();
  await context.setOffline(true);
  await now.getByRole("button", { name: "See the route" }).click();
  const route = page.getByRole("dialog", { name: loop.name });
  await expect(route).toContainText("Someone's route from kipitrek.");
  await expect(route.getByRole("link", { name: "Open in kipitrek" })).toHaveCount(0);
});

test("kipitrek away is said, and a person with no planned hike is sent to plan one", async ({ page, account: _ }) => {
  await trek(page, []);
  const trip = await newTrip(page);
  await page.goto(`/trips/${trip}/plan`);
  const button = page.getByRole("button", { name: "Hike", exact: true });
  await button.click();
  const sheet = page.getByRole("dialog", { name: "Add a hike" });
  await expect(sheet).toContainText("You have no planned hike in kipitrek.");
  await expect(sheet.getByRole("link", { name: "Plan one in kipitrek" })).toBeVisible();

  await page.route("**/api/trips/*/hikes", (route) => route.fulfill({ status: 503, json: { error: "away", code: "app_away", params: { app: "kipitrek" } } }));
  await page.reload();
  await button.click();
  await expect(sheet).toContainText("kipitrek isn't answering");
  await page.route("**/api/trips/*/hikes", (route) => route.fulfill({ json: null }));
  await sheet.getByRole("button", { name: "Retry" }).click();
  await page.reload();
  await expect(page.getByRole("button", { name: "Event", exact: true })).toBeVisible();
  await expect(button).toHaveCount(0);
});

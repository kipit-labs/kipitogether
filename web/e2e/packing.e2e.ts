import { add, expect, inDays, newTrip, test } from "./fixtures";

// What to bring, from the list to the bags: one tent for the group, by a guest in the end, and a head torch each.
test("the group shares out what to bring, and each packs their own", async ({ page, account: _, stranger: sam }) => {
  const trip = await newTrip(page, { starts: inDays(5), ends: inDays(7) });
  const { link } = await (await page.request.post(`/api/trips/${trip}/guests`, { data: { name: "Sam" } })).json();
  await page.goto(`/trips/${trip}/to-dos`);
  await page.getByRole("radio", { name: "Packing" }).click();
  await expect(page).toHaveURL(/\/to-dos\/packing$/);
  for (const thing of ["Tent", "Water filter"]) {
    await page.getByLabel("Add something to share").fill(thing);
    await page.getByRole("button", { name: "Add: To share" }).click();
    await expect(page.getByLabel("Add something to share")).toHaveValue("");
  }
  await page.getByLabel("Add something for everyone").fill("Head torch");
  await page.getByLabel("Add something for everyone").press("Enter");
  const shared = page.getByRole("list", { name: "To share" });
  const each = page.getByRole("list", { name: "Everyone brings" });
  await expect(each.getByText("0 of 2 packed")).toBeVisible();
  await expect(page.getByText("2 have nobody yet.")).toBeVisible();
  await expect(shared.getByRole("checkbox", { name: "Tent" })).toBeDisabled(); // nobody brings it

  await shared.getByRole("button", { name: "I bring it: Tent" }).click();
  await shared.getByRole("checkbox", { name: "Tent" }).click();
  await expect(shared.getByRole("checkbox", { name: "Tent" })).toBeChecked();
  await each.getByRole("checkbox", { name: "Head torch" }).click();
  await expect(each.getByText("1 of 2 packed")).toBeVisible();
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), "fits the screen").toBe(true);

  // The overview says what is left, then that the bag is ready.
  await page.goto(`/trips/${trip}`);
  await expect(page.getByText("Nobody brings yet")).toBeVisible();
  await expect(page.getByText("Water filter", { exact: true })).toBeVisible();
  await expect(page.getByText("Nothing: your bag is ready.")).toBeVisible();
  await page.getByRole("link", { name: "Open" }).click();

  // Sam brings the tent instead: it is in no bag anymore.
  await shared.getByRole("button", { name: "You: Tent. Change" }).click();
  const sheet = page.getByRole("dialog", { name: "Tent" });
  await sheet.getByRole("combobox", { name: "Who brings it" }).click();
  await page.getByRole("option", { name: "Sam (guest)" }).click();
  await sheet.getByRole("button", { name: "Save" }).click();
  await expect(shared.getByRole("button", { name: "Sam: Tent. Change" })).toBeVisible();
  await expect(shared.getByRole("checkbox", { name: "Tent" })).not.toBeChecked();

  const url = new URL(link);
  await sam.goto(url.pathname + url.hash);
  await sam.getByRole("button", { name: "See the trip" }).click();
  const theirs = sam.getByRole("list", { name: "To share" });
  await theirs.getByRole("checkbox", { name: "Tent" }).click();
  await expect(theirs.getByRole("checkbox", { name: "Tent" })).toBeChecked();
  await theirs.getByRole("button", { name: "I don't bring it any more: Tent" }).click();
  await expect(theirs.getByRole("button", { name: "I bring it: Tent" })).toBeVisible();
  await theirs.getByRole("button", { name: "I bring it: Water filter" }).click();
  await expect(theirs.getByRole("listitem").filter({ hasText: "Water filter" })).toContainText("You");
  await sam.getByRole("checkbox", { name: "Head torch" }).click();
  await expect(sam.getByText("2 of 2 packed")).toBeVisible();
  expect(await sam.evaluate(() => document.documentElement.scrollWidth <= innerWidth), "fits the screen").toBe(true);

  await page.reload();
  await expect(shared.getByRole("button", { name: "Sam: Water filter. Change" })).toBeVisible();
  await each.getByRole("button", { name: "Change “Head torch”" }).click();
  await page.getByRole("dialog", { name: "Head torch" }).getByRole("button", { name: "Delete" }).click();
  await expect(each).toHaveCount(0);
});

test("another trip takes the packing list along, brought by nobody yet", async ({ page, account: _ }) => {
  const trip = await newTrip(page, { starts: inDays(-4), ends: inDays(-2) });
  const tent = await add(page, trip, "packing", { text: "Tent", shared: true });
  expect((await page.request.put(`/api/trips/${trip}/packing/${tent}/mine`, { data: { mine: true } })).status()).toBe(204);
  await page.goto(`/trips/${trip}`);
  await page.getByRole("button", { name: "Plan another trip" }).click();
  const sheet = page.getByRole("dialog", { name: "Plan another trip" });
  await expect(sheet.getByRole("checkbox", { name: "What to bring" })).toBeChecked();
  await sheet.getByLabel("Name").fill("Vercors");
  await sheet.getByRole("button", { name: "Create" }).click();
  await expect(page.getByText("Nobody brings yet")).toBeVisible();
});

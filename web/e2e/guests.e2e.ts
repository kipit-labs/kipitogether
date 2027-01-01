import { add, expect, newTrip, test } from "./fixtures";

// Someone without an account, from the link the owner makes them to the votes that go with them.
test("a guest votes from their link, until they are removed", async ({ page, account: _, stranger: sam, phone }) => {
  const trip = await newTrip(page, { starts: "2030-06-11", ends: "2030-06-13" });
  await add(page, trip, "events", { title: "Swim in the lake" });
  await add(page, trip, "events", { day: 1, title: "Train to Grenoble", starts: "17:10", place: "Gare de Lyon", note: "Coach 7" });
  await add(page, trip, "polls", { question: "Up at 5:00?" });
  await add(page, trip, "polls", { question: "Which hut?", choices: ["Merle", "Camp"] });
  await page.goto(`/trips/${trip}/members`);
  await page.getByRole("button", { name: "Invite a guest" }).click();
  const sheet = page.getByRole("dialog");
  await expect(sheet.getByText("tickets and papers")).toBeVisible();
  await sheet.getByLabel("Their name").fill("Sam");
  await sheet.getByRole("button", { name: "Make the link" }).click();
  await expect(page.getByRole("dialog", { name: "Sam's link is ready" })).toContainText("This link works until 20 June.");
  const link = (await sheet.getByText(/\/g#\w{40,}$/).textContent())!;
  await sheet.getByRole("button", { name: "Done" }).click();
  await expect(page.getByRole("list", { name: "Guests" })).toContainText("Not opened yet. Until 20 Jun.");

  // A to-do for them, from the sheet.
  await page.goto(`/trips/${trip}/to-dos`);
  await page.getByRole("button", { name: "To-do", exact: true }).click();
  await page.getByLabel("What to do").fill("Bring the first-aid kit");
  await page.getByRole("combobox", { name: "Who" }).click();
  await page.getByRole("option", { name: "Sam (guest)" }).click();
  await page.getByRole("button", { name: "Add", exact: true }).click();
  await expect(page.getByRole("img", { name: "Sam (guest)" })).toBeVisible();

  const url = new URL(link);
  await sam.goto(url.pathname + url.hash);
  await expect(sam.getByRole("heading", { name: "Hi Sam" })).toBeVisible();
  await expect(sam.getByText("Ana invites you to")).toBeVisible();
  await sam.getByRole("button", { name: "See the trip" }).click();
  await expect(sam.getByRole("heading", { name: "Belledonne weekend" })).toBeVisible();
  const day = sam.getByRole("region", { name: /11 June/ });
  await expect(day).toContainText("17:10");
  await expect(day).toContainText("Coach 7");
  await sam.getByRole("button", { name: "I want “Swim in the lake”" }).click();
  await expect(sam.getByText("1 of 2")).toBeVisible();
  await sam.getByRole("radio", { name: "Yes" }).click();
  await expect(sam.getByText("1 yes, 0 no")).toBeVisible();
  const hut = sam.getByRole("list", { name: "Which hut?" });
  await hut.getByRole("checkbox", { name: "Camp" }).click();
  await expect(hut.getByRole("listitem", { name: "Camp" })).toContainText("1 of 2");
  await expect(hut.getByRole("listitem", { name: "Merle" })).toContainText("0 of 2");
  const kit = sam.getByRole("checkbox", { name: "Bring the first-aid kit" });
  await kit.click();
  await expect(kit).toBeChecked();
  expect(await sam.evaluate(() => document.documentElement.scrollWidth <= innerWidth), "fits the screen").toBe(true);
  // Welcomed once, and shown nothing of the app around it.
  await sam.reload();
  await expect(kit).toBeChecked();
  await expect(sam.getByRole("navigation")).toHaveCount(0);

  await page.goto(`/trips/${trip}/plan`);
  await expect(page.getByText("1 of 2")).toBeVisible();
  await page.goto(`/trips/${trip}`);
  await page.getByRole("link", { name: "Up at 5:00?" }).click();
  await expect(page.getByText("Sam: Yes")).toBeAttached();

  await page.goto(`/trips/${trip}/members`);
  await expect(page.getByRole("list", { name: "Guests" })).toContainText("Last seen");
  if (phone) expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
  // Another link ends the first; then no link at all.
  await page.getByRole("button", { name: "New link for Sam" }).click();
  await page.getByRole("alertdialog").getByRole("button", { name: "New link" }).click();
  const again = new URL((await sheet.getByText(/\/g#\w{40,}$/).textContent())!);
  await sheet.getByRole("button", { name: "Done" }).click();
  await sam.reload();
  await expect(sam.getByRole("heading", { name: "This link no longer works" })).toBeVisible();
  await sam.goto("about:blank");
  await sam.goto(again.pathname + again.hash);
  await expect(kit).toBeChecked();
  await page.getByRole("button", { name: "Remove Sam" }).click();
  await page.getByRole("alertdialog").getByRole("button", { name: "Remove" }).click();
  await expect(page.getByText("No guests yet.")).toBeVisible();
  await sam.reload();
  await expect(sam.getByRole("heading", { name: "This link no longer works" })).toBeVisible();
  await page.goto(`/trips/${trip}/plan`);
  await expect(page.getByText("0 of 1")).toBeVisible();
});

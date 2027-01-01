import { add, expect, home, inDays, join, mainNav, navTo, newTrip, test, watch } from "./fixtures";
import { befriend, connected, idOf } from "./friends";

test("a trip from nothing to its first day", async ({ page, account: _ }) => {
  await page.getByRole("button", { name: "New trip" }).click();
  await page.getByLabel("Name").fill("Belledonne weekend");
  await page.getByRole("button", { name: "Create" }).click();
  await expect(page.getByRole("heading", { name: "Belledonne weekend", level: 1 })).toBeVisible();
  await expect(page.getByText("No dates yet")).toBeVisible();

  // Its dates, on the calendar: today and the next day there is on it.
  await page.getByRole("link", { name: "Set the dates" }).click();
  await page.getByRole("button", { name: "Change the dates" }).click();
  await page.getByLabel("First day").click();
  await page.getByRole("gridcell", { selected: false }).getByRole("button", { name: /^Today/ }).click();
  await page.getByRole("button", { name: "Save" }).click();
  await expect(page.getByRole("dialog")).toBeHidden();

  await navTo(page, "Overview");
  await expect(page.getByText("Day 1 of 1")).toBeVisible();
  const adding = async (what: string) => {
    await page.getByRole("button", { name: "Add", exact: true }).click();
    await page.getByRole("menuitem", { name: what }).click();
  };
  await adding("Event");
  await page.getByLabel("What").fill("Train to Grenoble");
  await page.getByLabel("Starts").fill("00:01");
  await page.getByLabel("Place").fill("Gare de Lyon");
  await page.getByRole("button", { name: "Add", exact: true }).click();
  await expect(page.getByRole("dialog")).toBeHidden();
  await adding("To-do");
  await page.getByLabel("What to do").fill("Book the hut");
  await page.getByRole("combobox", { name: "Who" }).click();
  await page.getByRole("option", { name: "Ana" }).click();
  await page.getByRole("button", { name: "Add", exact: true }).click();

  // One's own comes first, until it is done.
  const forYou = page.getByRole("list", { name: "Your to-dos" });
  await forYou.getByRole("checkbox", { name: "Book the hut" }).click();
  await expect(forYou).toBeHidden();
  await expect(page.getByRole("link", { name: "1 of 1 done" })).toBeVisible();

  await navTo(page, "Today");
  const now = page.getByRole("region", { name: "Train to Grenoble" });
  await expect(now).toContainText("since 0:01");
  await expect(now.getByRole("link", { name: "Gare de Lyon" })).toHaveAttribute("href", /openstreetmap\.org\/search\?query=Gare\+de\+Lyon$/);
});

test("an idea goes on a day, an event to another", async ({ page, account: _, phone }) => {
  const trip = await newTrip(page, { starts: "2030-06-11", ends: "2030-06-13" });
  await add(page, trip, "events", { day: 0, title: "Swim in the lake" });
  await add(page, trip, "events", { day: 1, title: "Dinner in town" });
  await page.goto(`/trips/${trip}/plan`);
  const day = (name: string) => page.getByRole("region", { name });
  const want = page.getByRole("button", { name: "I want “Swim in the lake”" });
  await want.click();
  await expect(want).toHaveAttribute("aria-pressed", "true");
  await expect(page.getByText("1 of 1")).toBeVisible();
  if (phone) {
    await page.getByRole("button", { name: "Wed 12 June" }).click();
    await page.getByRole("button", { name: "Add to Wed" }).click();
    await expect(day("Wed 12 June").getByText("Swim in the lake")).toBeVisible();
  } else {
    await day("Ideas").getByText("Swim in the lake").dragTo(day("Wed 12 June"));
    await expect(day("Wed 12 June").getByText("Swim in the lake")).toBeVisible();
    // Before another of a day.
    await day("Wed 12 June").getByText("Swim in the lake").dragTo(day("Tue 11 June").getByText("Dinner in town"));
    await expect(day("Tue 11 June").getByRole("listitem")).toHaveText([/Swim/, /Dinner/]);
    await page.reload();
    await expect(day("Tue 11 June").getByRole("listitem")).toHaveText([/Swim/, /Dinner/]);
  }
  // With the pencil, by touch and keyboard too.
  await page.getByRole("button", { name: "Change “Swim in the lake”" }).click();
  await page.getByRole("combobox", { name: "Day" }).click();
  await page.getByRole("option", { name: "Thu 13 June" }).click();
  await page.getByRole("button", { name: "Save" }).click();
  await expect(page.getByRole("dialog")).toBeHidden();
  if (phone) await page.getByRole("button", { name: "Thu 13 June" }).click();
  await expect(day("Thu 13 June").getByText("Swim in the lake")).toBeVisible();
});

// Two people change one event: the second is told, keeps what they typed, and decides.
test("a change made meanwhile isn't written over unseen", async ({ page, account: _ }) => {
  const trip = await newTrip(page, { starts: "2030-06-11", ends: "2030-06-11" });
  const id = await add(page, trip, "events", { day: 1, title: "Dinner", starts: "19:00" });
  await page.goto(`/trips/${trip}/plan`);
  await page.getByRole("button", { name: "Change “Dinner”" }).click();
  await page.getByLabel("Note").fill("At the harbour");
  const res = await page.request.put(`/api/trips/${trip}/events/${id}`, { data: { day: 1, title: "Dinner", starts: "20:00", version: 1 } });
  expect(res.ok()).toBe(true);
  await page.getByRole("button", { name: "Save" }).click();
  await expect(page.getByText("Someone changed it meanwhile. Save again to keep yours.")).toBeVisible();
  await expect(page.getByLabel("Note")).toHaveValue("At the harbour");
  await page.getByRole("button", { name: "Save" }).click();
  await expect(page.getByRole("dialog")).toBeHidden();
  await expect(page.getByRole("region", { name: "Tue 11 June" })).toContainText("At the harbour");
});

test.describe("with a friend", () => {
  test.use({ serviceWorkers: "block" });
  test.afterEach(async ({ page }) => page.unrouteAll({ behavior: "ignoreErrors" }));

  test("both plan, answer, and the dates are chosen", async ({ page, account: _, stranger: bo, baseURL, phone, errors }) => {
    watch(bo, errors);
    await join(bo, baseURL, "Bo");
    const friend = { id: await idOf(bo), name: "Bo" };
    befriend(await idOf(page), friend.id);
    const trip = await newTrip(page);
    await connected(page, [friend]);

    await page.goto(`/trips/${trip}/members`);
    await page.getByRole("button", { name: "Add Bo" }).click();
    await expect(page.getByRole("list", { name: "Members" })).toContainText("Bo");

    await navTo(page, "Overview");
    await page.getByRole("button", { name: "Ask when they can" }).click();
    for (const [field, days] of [["Dates 1", ["10", "12"]], ["Dates 2", ["17", "19"]]] as const) {
      await page.getByLabel(field).click();
      const month = page.getByRole("grid").last(); // next month where two show, so no day is taken for one of this one
      if (phone) await page.getByRole("button", { name: "Go to the Next Month" }).click();
      for (const d of days) await month.getByRole("gridcell").getByRole("button", { name: new RegExp(` ${d}(st|nd|rd|th)?,? `) }).or(month.getByRole("gridcell", { name: d, exact: true }).getByRole("button")).first().click();
    }
    await page.getByRole("button", { name: "Ask", exact: true }).click();
    await expect(page.getByRole("heading", { name: "When can you make it?", level: 1 })).toBeVisible();
    const options = page.getByRole("listitem").filter({ has: page.getByRole("radiogroup") });
    await expect(options).toHaveCount(2);
    await options.nth(0).getByRole("radio", { name: "Maybe" }).click();
    await options.nth(1).getByRole("radio", { name: "Yes" }).click();
    await expect(page.getByText("Waiting for Bo")).toBeVisible();

    // Bo finds it on the trip, first thing.
    await bo.goto(`/trips/${trip}`);
    await bo.getByRole("link", { name: "Answer" }).click();
    const his = bo.getByRole("listitem").filter({ has: bo.getByRole("radiogroup") });
    await his.nth(0).getByRole("radio", { name: "No" }).click();
    await expect(his.nth(0).getByRole("radio", { name: "No" })).toBeChecked();
    await his.nth(1).getByRole("radio", { name: "Yes" }).click();
    await expect(bo.getByText("Everyone answered")).toBeVisible();

    await page.reload();
    await expect(options.nth(1)).toContainText("2 of 2 yes");
    await expect(options.nth(0).getByText("Bo: No")).toBeAttached();
    await options.nth(1).getByRole("button", { name: /^Choose/ }).click();
    await expect(page.getByText("Chosen")).toBeVisible();
    await navTo(page, "Overview");
    await expect(page.getByText(/^In \d+ days$/)).toBeVisible();

    // A viewer sees, votes and answers, and changes nothing.
    await page.request.put(`/api/trips/${trip}/members/${friend.id}`, { data: { role: "viewer" } });
    await add(page, trip, "events", { day: 1, title: "Dinner" });
    await bo.goto(`/trips/${trip}/plan`);
    await expect(bo.getByText("Dinner")).toBeVisible();
    await expect(bo.getByRole("button", { name: "Event" })).toHaveCount(0);
    await expect(bo.getByRole("button", { name: /^Change “/ })).toHaveCount(0);
    await bo.goto(`/trips/${trip}/settings`);
    await expect(bo.getByRole("button", { name: "Delete the trip" })).toHaveCount(0);
    await bo.getByRole("button", { name: "Leave" }).click();
    await bo.getByRole("alertdialog").getByRole("button", { name: "Leave" }).click();
    await expect(home(bo)).toBeVisible();
    await expect(bo.getByText("No trip yet")).toBeVisible();
  });
});

test("a question of yes or no, closed", async ({ page, account: _ }) => {
  const trip = await newTrip(page, { starts: inDays(5), ends: inDays(6) });
  await page.goto(`/trips/${trip}`);
  await page.getByRole("button", { name: "Add", exact: true }).click();
  await page.getByRole("menuitem", { name: "Question" }).click();
  await page.getByRole("textbox", { name: "Question" }).fill("Up at 5:00?");
  await page.getByRole("button", { name: "Ask", exact: true }).click();
  await page.getByRole("button", { name: "Yes: Up at 5:00?" }).click();
  await expect(page.getByText("For you")).toBeHidden();
  await page.getByRole("link", { name: "Up at 5:00?" }).click();
  await page.getByRole("button", { name: "Close the question" }).click();
  await expect(page.getByText("You said: Yes")).toBeVisible();
  await navTo(page, "Overview");
  await expect(page.getByText("1 yes, 0 no")).toBeVisible();
});

test("a question with choices: several suit, one is chosen and goes in the plan", async ({ page, account: _, phone }) => {
  const trip = await newTrip(page, { starts: "2030-06-11", ends: "2030-06-13" });
  await page.goto(`/trips/${trip}`);
  await page.getByRole("button", { name: "Add", exact: true }).click();
  await page.getByRole("menuitem", { name: "Question" }).click();
  await page.getByRole("radio", { name: "Choices" }).click();
  await page.getByRole("textbox", { name: "Question" }).fill("Which hut?");
  await page.getByRole("textbox", { name: "Choice 1" }).fill("Refuge du Merle");
  await page.getByRole("button", { name: "Ask", exact: true }).click();
  await expect(page.getByRole("alert")).toContainText("Write 2 to 10 different choices");
  await page.getByRole("textbox", { name: "Choice 2" }).fill("Refuge des Lacs");
  await page.getByRole("button", { name: "More choices" }).click();
  await page.getByRole("textbox", { name: "Choice 3" }).fill("Camp by the lake");
  await page.getByRole("button", { name: "Ask", exact: true }).click();

  const list = page.getByRole("list", { name: "Which hut?" });
  await expect(list.getByRole("checkbox")).toHaveCount(3);
  await expect(page.getByText("Waiting for Ana")).toBeVisible();
  await page.goto(`/trips/${trip}`);
  const form = page.getByRole("form", { name: "Which hut?" });
  await form.getByRole("checkbox", { name: "Refuge du Merle" }).click();
  await form.getByRole("checkbox", { name: "Refuge des Lacs" }).click();
  await form.getByRole("button", { name: "Answer" }).click();
  await expect(page.getByText("For you")).toBeHidden();

  await page.getByRole("link", { name: "Which hut?" }).click();
  await expect(page.getByText("Everyone answered")).toBeVisible();
  await expect(list.getByRole("checkbox", { name: "Refuge du Merle" })).toBeChecked();
  await list.getByRole("checkbox", { name: "Refuge du Merle" }).click();
  await expect(list.getByRole("listitem", { name: "Refuge du Merle" })).toContainText("0 of 1");
  if (phone) expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), "fits the screen").toBe(true);
  await page.getByRole("button", { name: "Choose Refuge des Lacs" }).click();
  await expect(list.getByText("Chosen")).toBeVisible();
  await expect(list.getByRole("checkbox", { name: "Camp by the lake" })).toBeDisabled();

  await page.getByRole("button", { name: "Add to the plan" }).click();
  await expect(page.getByLabel("What", { exact: true })).toHaveValue("Refuge des Lacs");
  await page.getByRole("combobox", { name: "Day" }).click();
  await page.getByRole("option", { name: /12 June/ }).click();
  await page.getByRole("button", { name: "Add", exact: true }).click();
  await page.getByRole("link", { name: "See the plan" }).click();
  await expect(page.getByRole("region", { name: /12 June/ })).toContainText("Refuge des Lacs");
  await navTo(page, "Overview");
  await expect(page.getByText("Refuge des Lacs").first()).toBeVisible();
});

test("a calendar app follows a secret link, until it is removed", async ({ page, account: _, request }) => {
  const trip = await newTrip(page, { starts: "2030-06-11", ends: "2030-06-13" });
  await add(page, trip, "events", { day: 2, title: "Hike", starts: "09:00", ends: "15:00" });
  await page.goto(`/trips/${trip}/plan`);
  await page.getByRole("button", { name: "Add to my calendar" }).click();
  await page.getByRole("button", { name: "Make the link" }).click();
  const open = page.getByRole("link", { name: "Open in my calendar app" });
  const link = (await open.getAttribute("href"))!;
  expect(link).toMatch(/^webcal:\/\/localhost:\d+\/api\/calendar\/\w+\.ics$/);
  const feed = () => request.get(link.replace("webcal:", "http:"));
  const text = await (await feed()).text();
  expect(text).toContain("SUMMARY:Hike");
  expect(text).toContain("DTSTART:20300612T070000Z"); // 9:00 in Paris
  await page.getByRole("button", { name: "Remove" }).click();
  await page.getByRole("alertdialog").getByRole("button", { name: "Remove" }).click();
  await expect(open).toBeHidden();
  expect((await feed()).status()).toBe(404);
});

test("a trip is archived, renamed and deleted by its owner", async ({ page, account: _ }) => {
  const trip = await newTrip(page, { starts: "2030-06-11", ends: "2030-06-13" });
  await page.goto(`/trips/${trip}/settings`);
  await page.getByRole("button", { name: "Change the name" }).click();
  await page.getByRole("textbox", { name: "Name" }).fill("Vercors");
  await page.getByRole("button", { name: "Save" }).click();
  await expect(page.getByRole("group", { name: "Name" })).toContainText("Vercors");
  await page.getByRole("button", { name: "Archive" }).click();
  await expect(page.getByRole("button", { name: "Take out of the archive" })).toBeVisible();
  await page.goto("/");
  await expect(page.getByRole("heading", { name: "Past" })).toBeVisible();
  await page.getByRole("link", { name: /Vercors/ }).filter({ hasText: "Archived" }).click();
  await navTo(page, "Trip settings");
  await page.getByRole("button", { name: "Delete the trip" }).click();
  await page.getByLabel("Type “Vercors” to confirm").fill("Vercors");
  await page.getByRole("alertdialog").getByRole("button", { name: "Delete the trip" }).click();
  await expect(page.getByText("No trip yet")).toBeVisible();
  await expect(mainNav(page).getByRole("link")).toHaveText(["Trips"]);
});

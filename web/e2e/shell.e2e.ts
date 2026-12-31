import { existsSync, readFileSync } from "node:fs";

import { add, expect, home, inDays, mainNav, navTo, newTrip, openSettings, test } from "./fixtures";

// From 768px a sidebar (icons only until 1024px), on phones a tab bar. Each page names the tab and takes the focus to
// its heading.
test("the shell leads to every page in both layouts", async ({ page, account: _, phone }) => {
  await expect(home(page)).toBeVisible();
  await expect(page).toHaveTitle("Trips");
  await expect(mainNav(page).getByRole("link")).toHaveText(["Trips"]); // no trip to be about yet
  await newTrip(page);
  await page.reload();
  const everyday = ["Today", "Overview", "Plan", "To-dos"];
  await expect(mainNav(page).getByRole("link")).toHaveText(phone ? everyday : [...everyday, "Members", "Trip settings"]);
  for (const name of ["Today", "Plan", "To-dos", "Members", "Trip settings"]) {
    await navTo(page, name);
    await expect(page.getByRole("heading", { name, level: 1 })).toBeFocused();
    await expect(page).toHaveTitle(name);
  }
  await navTo(page, "Overview");
  await expect(page.getByRole("heading", { name: "Belledonne weekend", level: 1 })).toBeFocused();
  await expect(mainNav(page).getByRole("link", { name: "Overview", exact: true })).toHaveAttribute("aria-current", "page");
  await openSettings(page);
  await expect(page.getByRole("heading", { name: "Account", level: 1 })).toBeFocused();
  await expect(page).toHaveTitle("Account");
  // Back to the trips by the switcher.
  if (phone) await mainNav(page).getByRole("button", { name: "More" }).click();
  await page.getByRole("button", { name: "Trip: Belledonne weekend. Switch trip" }).click();
  await page.getByRole("menuitem", { name: "All trips" }).click();
  await expect(home(page)).toBeVisible();
});

// The sidebar, on phones the More sheet, says which release runs and who is signed in, whose menu opens the account and
// signs out.
test("the sidebar shows the version and the user's menu", async ({ page, account, phone }) => {
  const more = async () => {
    if (phone) await mainNav(page).getByRole("button", { name: "More" }).click();
  };
  const user = page.getByRole("button", { name: /, account menu$/ });
  await expect(home(page)).toBeVisible();
  await more();
  const version = existsSync("../VERSION") ? readFileSync("../VERSION", "utf8").trim() : "dev";
  await expect(page.getByText(`v${version}`, { exact: true })).toBeVisible();
  await expect(user).toContainText(account.email);
  await user.click();
  await page.getByRole("menuitem", { name: "Account" }).click();
  await expect(page.getByRole("heading", { name: "Account", level: 1 })).toBeVisible();
  await expect(page.getByRole("dialog")).toBeHidden();
  await more();
  await user.click();
  await page.getByRole("menuitem", { name: "Sign out" }).click();
  await expect(page.getByRole("button", { name: "Sign in", exact: true })).toBeVisible();
});

// Nothing pushes a page wider than the screen: no sideways scrolling, however long the trip and its words.
test("pages fit the screen", async ({ page, account: _ }) => {
  const long = "Lunch by the lake at ".concat("averylongname".repeat(9)).slice(0, 120);
  const trip = await newTrip(page, { name: "The longest walk around the whole lake, with everyone", starts: inDays(-3), ends: inDays(12) });
  await add(page, trip, "events", { day: 1, title: long, note: long, place: long, starts: "09:00", ends: "10:00" });
  await add(page, trip, "events", { day: 0, title: long });
  await add(page, trip, "todos", { text: long, due: inDays(3) });
  const poll = await add(page, trip, "polls", { question: long, dates: [3, 4].map((n) => ({ starts: inDays(n), ends: inDays(n + 400) })) });
  for (const path of ["/", "/settings", ...["", "/today", "/plan?day=1", "/to-dos", "/members", "/settings", `/polls/${poll}`].map((p) => `/trips/${trip}${p}`)]) {
    await page.goto(path);
    await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
    const [scroll, inner] = await page.evaluate(() => [document.documentElement.scrollWidth, innerWidth]);
    expect(scroll, `${path} is ${scroll}px wide on a ${inner}px screen`).toBeLessThanOrEqual(inner);
  }
});

// The UI speaks the account's language: French, picked on the account page, follows it.
test("the app speaks French", async ({ page, account: _ }) => {
  await page.goto("/settings");
  await page.getByRole("group", { name: "Language" }).getByRole("radio", { name: "Français" }).click();
  await expect(page.getByRole("heading", { name: "Compte", level: 1 })).toBeVisible();
  await page.goto("/");
  await expect(page.getByRole("heading", { name: "Voyages", level: 1 })).toBeVisible();
  await expect(page).toHaveTitle("Voyages");
  await expect(page.getByRole("button", { name: "Nouveau voyage" })).toBeVisible();
});

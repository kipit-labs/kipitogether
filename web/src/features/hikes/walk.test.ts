import { describe, expect, it } from "vitest";

import type { Hike } from "@/lib/api";

import { backAt, darkAt, endOf, nextHike, timeOf } from "./walk";

const hike = (walkS: number) => ({ walkS }) as Hike;

describe("a hike's times", () => {
  it("is back after the walk, to the next 5 minutes", () => {
    expect(timeOf(backAt(hike(22_400), "09:00"))).toBe("15:15");
    expect(endOf(hike(22_400), "21:30")).toBe("03:45");
    expect(backAt(hike(22_400), "21:30")).toBeGreaterThan(1440);
  });
  it("has no end without a start, nor over a day long", () => {
    expect(endOf(hike(3600), "")).toBe("");
    expect(endOf(hike(30 * 3600), "09:00")).toBe("");
  });
});

describe("darkAt", () => {
  const grenoble: [number, number] = [5.72, 45.18];
  it("is the clock there, whatever the season", () => {
    // Sunset is at 21:29 and 16:52, and twilight lasts about half an hour.
    for (const [date, about] of [["2027-06-12", 22 * 60 + 4], ["2027-12-12", 17 * 60 + 24]] as const)
      expect(Math.abs(darkAt(grenoble, date, "Europe/Paris")! - about)).toBeLessThan(6);
  });
  it("is that day's on the other side of the world", () => {
    const dark = darkAt([172.64, -43.53], "2027-01-10", "Pacific/Auckland")!;
    expect(dark).toBeGreaterThan(21 * 60);
    expect(dark).toBeLessThan(22 * 60);
  });
  it("needs a date", () => expect(darkAt(grenoble, undefined, "Europe/Paris")).toBeUndefined());
  it("can be after midnight, or never", () => {
    expect(darkAt([24.94, 60.17], "2027-06-05", "Europe/Helsinki")).toBeGreaterThan(1440);
    expect(darkAt([18.96, 69.65], "2027-06-12", "Europe/Oslo")).toBeUndefined();
  });
});

it("shows the next hike, and none once they are past", () => {
  const events = [{ day: 0, hike: hike(1) }, { day: 1 }, { day: 2, hike: hike(1) }, { day: 3, hike: hike(1) }];
  expect(nextHike(events, 1)).toBe(events[2]);
  expect(nextHike(events, 3)).toBe(events[3]);
  expect(nextHike(events, 4)).toBeUndefined();
});

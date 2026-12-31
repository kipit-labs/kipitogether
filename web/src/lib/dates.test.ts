import { expect, test } from "vitest";

import type { TripEvent } from "./api";
import { addDays, clock, dayCount, dayName, daysBetween, nowAndNext, phase, rangeName, whereItIs } from "./dates";

const june = { starts: "2027-06-11", ends: "2027-06-13" };
const event = (id: string, day: number, starts = "", ends = "") => ({ id, day, starts, ends }) as TripEvent;

test("days count across a change of clocks and of month", () => {
  expect(addDays("2027-03-27", 2)).toBe("2027-03-29");
  expect(daysBetween("2027-02-27", "2027-03-01")).toBe(2);
});

test("dates read in the person's language", () => {
  expect(dayName("2027-06-11", "en")).toBe("Fri 11 June");
  expect(dayName("2027-06-11", "fr")).toBe("ven. 11 juin");
  expect(rangeName(june.starts, june.ends, "en", "2027-01-01")).toMatch(/^11\s?–\s?13 June$/);
  expect(rangeName(june.starts, june.ends, "en", "2026-12-31")).toContain("2027");
  expect(clock("09:00")).toBe("9:00");
  expect(clock("19:00")).toBe("19:00");
});

test("the date and time are the trip's, not the device's", () => {
  const now = new Date("2027-06-11T22:30:00Z");
  expect(whereItIs("Europe/Paris", now)).toEqual({ date: "2027-06-12", time: "00:30" });
  expect(whereItIs("America/New_York", now)).toEqual({ date: "2027-06-11", time: "18:30" });
  expect(whereItIs("Not/AZone", now).date).toMatch(/^2027-06-1[12]$/);
});

test("a trip is before, during or after", () => {
  expect(phase({ starts: "", ends: "" }, "2027-06-11")).toBeUndefined();
  expect(phase(june, "2027-06-10")).toEqual({ is: "before", days: 1 });
  expect(phase(june, "2027-06-13")).toEqual({ is: "during", day: 3, of: 3 });
  expect(phase(june, "2027-06-14")).toEqual({ is: "after" });
});

test("a plan keeps the days its events are on", () => {
  expect(dayCount(june, [])).toBe(3);
  expect(dayCount(june, [event("a", 5)])).toBe(5);
  expect(dayCount({ starts: "", ends: "" }, [event("a", 0)])).toBe(1);
});

test("now is what started last, unless it ended", () => {
  const day = [event("lunch", 1, "13:00", "14:00"), event("walk", 1), event("bus", 1, "07:30"), event("night", 1, "22:00", "06:00")];
  const ids = (time: string) => {
    const { now, next } = nowAndNext(day, time);
    return [now?.id, next?.id];
  };
  expect(ids("07:00")).toEqual([undefined, "bus"]);
  expect(ids("12:59")).toEqual(["bus", "lunch"]);
  expect(ids("14:00")).toEqual([undefined, "night"]);
  expect(ids("23:00")).toEqual(["night", undefined]);
});

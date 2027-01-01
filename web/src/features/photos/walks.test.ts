import { expect, test } from "vitest";

import type { Photo, Walk } from "@/lib/api";

import { dayOf, moved, placeAt, placed, secondsInto } from "./walks";

const walk: Walk = {
  id: "w", name: "Lac du Merle", owner: "me", startedAt: "2027-06-12T07:00:10Z", durationS: 7200, distanceM: 3000, elevationGainM: 0,
  track: [[[5, 45, 0, 0], [6, 45, 3600, 1000]], [[6, 46, 4600, 1000], [6, 47, 7200, 3000]]],
};
const photo = (id: string, takenAt: string): Photo => ({ id, takenAt, addedAt: "", shift: 0, width: 1, height: 1, likes: 0, liked: false, canDelete: false });

test("a photo is placed by its time, on the clock where the trip is", () => {
  expect(dayOf(walk, "Europe/Paris")).toBe("2027-06-12");
  expect(dayOf({ ...walk, startedAt: "2027-06-12T22:30:00Z" }, "Europe/Paris")).toBe("2027-06-13");
  expect(secondsInto("2027-06-12T09:30:10", walk, "Europe/Paris")).toBe(1800);
  expect(secondsInto("2027-06-12T09:30:10", walk, "UTC")).toBeUndefined();
  expect(secondsInto("2027-06-12T09:00:09", walk, "Europe/Paris")).toBeUndefined();
  expect(secondsInto("2027-06-12T11:00:10", walk, "Europe/Paris")).toBe(7200);
  expect(secondsInto("", walk, "Europe/Paris")).toBeUndefined();
});

test("where the walker was is on the line between two points", () => {
  const track = walk.track!;
  expect(placeAt(track, 0)).toEqual([5, 45, 0]);
  expect(placeAt(track, 1800)).toEqual([5.5, 45, 500]);
  expect(placeAt(track, 3600)).toEqual([6, 45, 1000]);
  expect(placeAt(track, 4100)).toEqual([6, 45.5, 1000]); // not recorded: between where it stopped and went on
  expect(placeAt(track, 7200)).toEqual([6, 47, 3000]);
  expect(placeAt(track, 7300)).toEqual([6, 47, 3000]);
});

test("the photos of a walk are as they were taken", () => {
  const all = [photo("late", "2027-06-12T10:50:10"), photo("no", ""), photo("early", "2027-06-12T09:30:10"), photo("after", "2027-06-12T20:00:00")];
  expect(placed(all, walk, "Europe/Paris").map((p) => p.photo.id)).toEqual(["early", "late"]);
});

test("a clock moves over midnight", () => {
  expect(moved("2027-06-12T00:30:05", -60)).toBe("2027-06-11T23:30:05");
  expect(moved("2027-06-12T12:48:00", 0)).toBe("2027-06-12T12:48:00");
});

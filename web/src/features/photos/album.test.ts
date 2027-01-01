import { expect, test } from "vitest";

import type { Member, Photo } from "@/lib/api";

import { addedBy, byDay, peopleOf } from "./album";

const photo = (id: string, takenAt: string, by?: Photo["by"]): Photo => ({
  id, takenAt, by, addedAt: `2027-07-01T00:00:0${id}Z`, width: 4, height: 3, shift: 0, likes: 0, liked: false, canDelete: false,
});
const ana: Member = { person: { id: "01ANA", name: "Ana", avatarId: "sub-ana" }, role: "owner" };

test("photos are by the day they were taken, those that don't say last", () => {
  const days = byDay([photo("4", ""), photo("3", ""), photo("2", "2027-06-12T18:00:00"), photo("1", "2027-06-12T09:00:00"), photo("5", "2027-06-11T23:59:00")]);
  expect(days.map((d) => [d.date, d.photos.map((p) => p.id).join("")])).toEqual([
    ["2027-06-11", "5"],
    ["2027-06-12", "12"],
    ["", "34"],
  ]);
  expect(byDay([])).toEqual([]);
});

test("who added a photo is the trip's member, else who kipitdocs says", () => {
  const photos = [photo("1", "", { kipitid: "sub-cy", name: "Cy" }), photo("2", "", { kipitid: "sub-ana", name: "Ana there" }), photo("3", ""), photo("4", "", { kipitid: "sub-ana", name: "Ana there" })];
  expect(addedBy(photos[1], [ana])).toBe(ana.person);
  expect(addedBy(photos[2], [ana])).toBeUndefined();
  expect(peopleOf(photos, [ana])).toEqual([ana.person, { id: "sub-cy", name: "Cy", avatarId: "sub-cy" }]);
});

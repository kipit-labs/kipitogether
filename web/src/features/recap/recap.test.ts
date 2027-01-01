import { expect, test } from "vitest";

import type { Money, Photo, Plan, Walk } from "@/lib/api";

import { cardsOf, outings, spending, whoDid } from "./recap";

const walk = (id: string, startedAt: string, hours: number, km: number, owner = "ana"): Walk => ({ id, owner, name: id, startedAt, durationS: hours * 3600, distanceM: km * 1000, elevationGainM: 500 });
const photo = (id: string, likes: number, takenAt = "", by = "Ana"): Photo => ({ id, by: { kipitid: `sub-${by}`, name: by }, takenAt, shift: 0, addedAt: "", width: 4, height: 3, likes, liked: false, canDelete: false });
const todo = (person: string, done: boolean) => ({ id: person, text: "", person, due: "", done, version: 1 });
const plan = {
  members: [
    { person: { id: "tom", name: "Tom", avatarId: "sub-Tom" }, role: "editor" },
    { person: { id: "ana", name: "Ana", avatarId: "sub-Ana" }, role: "owner" },
    { person: { id: "bo", name: "Bo" }, role: "viewer" },
  ],
  todos: [todo("tom", true), todo("bo", false), todo("", true)],
} as Plan;
const money = (spent: number, ...by: number[]): Money => ({ url: "", currency: "EUR", budget: 0, spent, canAdd: true, members: [], categories: by.map((n, i) => ({ id: `c${i}`, name: `C${i}`, spent: n })) });

test("a hike recorded by two friends is walked once", () => {
  const walks = [walk("bo's", "2027-06-12T07:05:00Z", 8, 14), walk("ana's", "2027-06-12T07:00:00Z", 8, 14.2), walk("sunday's", "2027-06-13T07:00:00Z", 2, 5)];
  expect(outings(walks).map((w) => w.id)).toEqual(["ana's", "sunday's"]);
  expect(cardsOf(plan, [], walks)[1]).toMatchObject({ is: "walked", distanceM: 19200, elevationGainM: 1000 });
});

test("who did what is by name, without those the trip knows nothing of", () => {
  const did = whoDid(plan, [photo("a", 0), photo("b", 0, "", "Tom"), photo("c", 0, "", "Gone")], [walk("w", "2027-06-12T07:00:00Z", 1, 1)]);
  expect(did.map((d) => [d.person.name, d.todos, d.photos, d.walks])).toEqual([["Ana", 0, 1, 1], ["Tom", 1, 1, 0]]);
});

test("a card is there only with something to say", () => {
  const nothing = { members: plan.members.slice(0, 1), todos: [] as Plan["todos"] } as Plan;
  expect(cardsOf(nothing, [], [], null).map((c) => c.is)).toEqual(["trip", "end"]);
  expect(cardsOf(nothing, [photo("a", 0)], [], money(0)).map((c) => c.is)).toEqual(["trip", "end"]);
  const all = cardsOf(plan, [photo("late", 2, "2027-06-13T08:00:00"), photo("early", 2, "2027-06-12T08:00:00")], [walk("w", "2027-06-12T07:00:00Z", 1, 1)], money(100));
  expect(all.map((c) => c.is)).toEqual(["trip", "walked", "liked", "who", "cost", "end"]);
  expect(all[2]).toMatchObject({ photo: { id: "early" } });
  expect(all[0]).toMatchObject({ photo: { id: "late" } });
});

test("a video may be the most liked, and is counted apart, but is no cover", () => {
  const film = (id: string, likes: number): Photo => ({ ...photo(id, likes), video: { seconds: 9, size: 9 } });
  const cards = cardsOf(plan, [film("v", 5), photo("a", 1), film("w", 3)], []);
  expect(cards[0]).toMatchObject({ photo: { id: "a" } });
  expect(cards[1]).toMatchObject({ is: "liked", photo: { id: "v" } });
  expect(cards[2]).toMatchObject({ did: [{ photos: 1, videos: 2 }, { person: { name: "Tom" } }] });
  expect(cardsOf(plan, [film("v", 5)], [])[0]).toMatchObject({ is: "trip", photo: undefined });
});

test("what is spent is by category, the most first, the small ones together", () => {
  expect(spending(money(412, 121, 0, 168)).map((c) => [c.name, c.spent])).toEqual([["C2", 168], ["C0", 121], ["", 123]]);
  expect(spending(money(28, 1, 2, 3, 4, 5, 6, 7)).map((c) => c.spent)).toEqual([7, 6, 5, 4, 6]);
  expect(spending(money(300, 0, 0))).toEqual([]);
});

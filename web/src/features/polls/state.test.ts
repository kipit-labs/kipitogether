import { ofChoices, picking } from "./state";
import { expect, test } from "vitest";

import { contextOf } from "@/features/trips/useTrip";
import type { Answer, Member, Plan, Poll } from "@/lib/api";

import { best, canNudge, count, missing } from "./state";

const members = ["ana", "bo", "cy"].map((id) => ({ person: { id, name: id }, role: "editor" }) as Member);
const poll = (...options: Record<string, Answer>[]) => ({ options: options.map((answers, i) => ({ id: String(i), starts: "", ends: "", answers })) }) as Poll;

test("someone is missing until they answered every option", () => {
  expect(missing(poll({ ana: "yes", bo: "no" }, { ana: "yes" }), members).map((p) => p.id)).toEqual(["bo", "cy"]);
});

test("a guest is waited for and counts, as anyone", () => {
  const people = contextOf({ members, guests: [{ id: "sam", name: "Sam", until: "2027-06-20" }] } as unknown as Plan).people;
  const asked = poll({ ana: "yes", bo: "no", cy: "no", sam: "yes" }, { ana: "yes", bo: "yes", cy: "yes" });
  expect(missing(asked, people)).toEqual([{ id: "sam", name: "Sam", guest: true }]);
  expect(count(asked.options[0], "yes", people)).toBe(2);
  expect(contextOf({ members } as unknown as Plan).people).toHaveLength(3); // a trip kept before there were guests
});

test("the best is what most can make, maybes telling equals apart", () => {
  expect(best(poll({}, {}), members)).toEqual([]);
  expect(best(poll({ ana: "yes", bo: "yes" }, { ana: "yes", bo: "yes", cy: "maybe" }, { ana: "maybe", bo: "maybe", cy: "maybe" }), members)).toEqual(["1"]);
  expect(best(poll({ ana: "yes", gone: "yes" }, { bo: "yes" }), members)).toEqual(["0", "1"]); // one who left doesn't count
});

test("a nudge a day", () => {
  const p = { nudgedAt: "2027-06-01T10:00:00Z" } as Poll;
  expect(canNudge(p, Date.parse("2027-06-02T09:59:00Z"))).toBe(false);
  expect(canNudge(p, Date.parse("2027-06-02T10:00:00Z"))).toBe(true);
  expect(canNudge({} as Poll)).toBe(true);
});

test("a choice picked is a yes, and a no to those not answered yet", () => {
  expect(picking([{ id: "a" }, { id: "b", mine: "" }, { id: "c", mine: "yes" }], "a", true)).toEqual({ a: "yes", b: "no" });
  expect(picking([{ id: "a", mine: "yes" }, { id: "b", mine: "no" }], "a", false)).toEqual({ a: "no" });
  expect([ofChoices({ options: [{ text: "Camp" }] }), ofChoices({ options: [{ text: "" }] }), ofChoices({ options: [] })]).toEqual([true, false, false]);
});

import { expect, test } from "vitest";

import type { Answer, Member, Poll } from "@/lib/api";

import { best, canNudge, missing } from "./state";

const members = ["ana", "bo", "cy"].map((id) => ({ person: { id, name: id }, role: "editor" }) as Member);
const poll = (...options: Record<string, Answer>[]) => ({ options: options.map((answers, i) => ({ id: String(i), starts: "", ends: "", answers })) }) as Poll;

test("someone is missing until they answered every option", () => {
  expect(missing(poll({ ana: "yes", bo: "no" }, { ana: "yes" }), members).map((p) => p.id)).toEqual(["bo", "cy"]);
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

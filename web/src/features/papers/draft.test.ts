import type { TFunction } from "i18next";
import { expect, test } from "vitest";

import type { Ticket } from "@/lib/api";

import { draftOf, spentOf } from "./draft";

const t = ((key: string, values: object) => `${key} ${Object.values(values).join(", ")}`) as unknown as TFunction;
const ticket: Ticket = { kind: "train", from: "Lyon", to: "Grenoble", place: "", date: "2027-06-12", starts: "08:12", ends: "09:35", price: 0, currency: "", unsure: [] };
const trip = { starts: "2027-06-11", ends: "2027-06-13" };
const draft = (change: Partial<Ticket>, on = trip) => draftOf({ title: "scan-12", ticket: { ...ticket, ...change } }, on, t);

test("a journey is on its day, where it leaves from", () => {
  expect(draft({})).toEqual({ title: "papers.kind.train Lyon, Grenoble", day: 2, starts: "08:12", ends: "09:35", place: "Lyon" });
});

test("a date out of the trip, or a trip without dates, leaves the day to choose", () => {
  expect(draft({ date: "2027-06-14" }).day).toBe(0);
  expect(draft({ date: "" }).day).toBe(0);
  expect(draft({}, { starts: "", ends: "" }).day).toBe(0);
});

test("anything else is named after its place or its paper", () => {
  expect(draft({ kind: "stay", from: "", to: "", place: "Refuge" }).title).toBe("papers.kind.stay Refuge");
  expect(draft({ kind: "", from: "", to: "", place: "Museum" })).toMatchObject({ title: "scan-12", place: "Museum" });
  expect(draft({ kind: "train", from: "", to: "" }).title).toBe("scan-12");
  expect(draftOf({ title: "x".repeat(130) }, trip, t)).toEqual({ title: "x".repeat(120), day: 0, starts: "", ends: "", place: "" });
});

test("a receipt is an expense of its shop's, its total only in the budget's currency", () => {
  const receipt = { shop: "Auberge", date: "2027-06-12", total: 8150, currency: "EUR", unsure: [] };
  expect(spentOf({ title: "scan", receipt }, "EUR")).toEqual({ amount: "81.50", note: "Auberge", date: "2027-06-12", other: undefined, unsure: [] });
  expect(spentOf({ title: "scan", receipt: { ...receipt, currency: "" } }, "EUR").amount).toBe("81.50");
  expect(spentOf({ title: "scan", receipt: { ...receipt, currency: "GBP" } }, "EUR")).toMatchObject({ amount: "", other: { total: 8150, currency: "GBP" } });
  expect(spentOf({ title: "scan", receipt: { ...receipt, shop: "", total: 0 } }, "EUR")).toMatchObject({ amount: "", note: "scan", other: undefined });
  expect(spentOf({ title: "scan" }, "EUR")).toMatchObject({ amount: "", note: "scan", date: "" });
});

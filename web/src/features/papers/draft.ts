import type { TFunction } from "i18next";

import { plainAmount } from "@/features/money/amounts";
import type { Paper, Receipt, Trip } from "@/lib/api";
import { daysBetween } from "@/lib/dates";

/** The event a ticket makes, before a person checks it: day 0 when its date is none of the trip's. */
export function draftOf({ title, ticket }: Pick<Paper, "title" | "ticket">, trip: Pick<Trip, "starts" | "ends">, t: TFunction) {
  if (!ticket) return { title: title.slice(0, 120), day: 0, starts: "", ends: "", place: "" };
  const { kind, from, to, place, date, starts, ends } = ticket;
  const day = date && trip.starts && date >= trip.starts && date <= trip.ends ? daysBetween(trip.starts, date) + 1 : 0;
  const name = kind && kind !== "stay" && to ? t(`papers.kind.${kind}`, { from, to }) : kind === "stay" && place ? t("papers.kind.stay", { place }) : title;
  return { title: name.slice(0, 120), day, starts, ends: ends === starts ? "" : ends, place: from || place };
}

/** What a person may say a paper is; "paper" is only kept, "photo" goes to the trip's photos instead. */
export type Kind = "expense" | "event" | "paper" | "photo";
export const kindsOf = (money: boolean, photo: boolean): Kind[] => [...(money ? ["expense" as const] : []), "event", "paper", ...(photo ? ["photo" as const] : [])];

/** The expense a receipt makes, before a person checks it. other is its total when that isn't in the budget's currency: it
 * is for the person to change. */
export function spentOf({ title, receipt }: Pick<Paper, "title" | "receipt">, currency: string) {
  const r: Receipt = receipt ?? { shop: "", date: "", total: 0, currency: "", unsure: [] };
  const other = r.total > 0 && r.currency !== "" && r.currency !== currency ? r : undefined;
  return { amount: r.total > 0 && !other ? plainAmount(r.total, currency) : "", note: (r.shop || title).slice(0, 200), date: r.date, other, unsure: r.unsure };
}

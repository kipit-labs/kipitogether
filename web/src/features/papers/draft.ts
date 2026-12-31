import type { TFunction } from "i18next";

import type { Paper, Trip } from "@/lib/api";
import { daysBetween } from "@/lib/dates";

/** The event a ticket makes, before a person checks it: day 0 when its date is none of the trip's. */
export function draftOf({ title, ticket }: Pick<Paper, "title" | "ticket">, trip: Pick<Trip, "starts" | "ends">, t: TFunction) {
  if (!ticket) return { title: title.slice(0, 120), day: 0, starts: "", ends: "", place: "" };
  const { kind, from, to, place, date, starts, ends } = ticket;
  const day = date && trip.starts && date >= trip.starts && date <= trip.ends ? daysBetween(trip.starts, date) + 1 : 0;
  const name = kind && kind !== "stay" && to ? t(`papers.kind.${kind}`, { from, to }) : kind === "stay" && place ? t("papers.kind.stay", { place }) : title;
  return { title: name.slice(0, 120), day, starts, ends: ends === starts ? "" : ends, place: from || place };
}

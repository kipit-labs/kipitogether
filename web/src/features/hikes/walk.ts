import { getTimes } from "suncalc";

import type { Hike } from "@/lib/api";
import { addDays, daysBetween, whereItIs } from "@/lib/dates";

// Times of a day are minutes since its midnight where the trip is: past 1440, they are the next day's.

const DAY = 1440;

export const minutes = (time: string) => Number(time.slice(0, 2)) * 60 + Number(time.slice(3));

/** HH:MM of a minute, whichever its day. */
export const timeOf = (minute: number) => `${String(Math.floor(minute / 60) % 24).padStart(2, "0")}:${String(minute % 60).padStart(2, "0")}`;

/** How long the walk is, to the next 5 minutes: it is an estimate. */
export const walkMinutes = (h: Hike) => Math.ceil(h.walkS / 300) * 5;

/** When a hike leaving at a time is back. */
export const backAt = (h: Hike, starts: string) => minutes(starts) + walkMinutes(h);

/** An event's end: "" for a hike of a day or more, whose end a time alone can't say. */
export const endOf = (h: Hike, starts: string) => (starts && walkMinutes(h) < DAY ? timeOf(backAt(h, starts)) : "");

/** When it gets dark there that day, the end of civil twilight; undefined when it doesn't, is all day, or there is no date yet. */
export function darkAt([lon, lat]: [number, number], date: string | undefined, timeZone: string) {
  if (!date) return undefined;
  const noon = new Date(Date.parse(`${date}T12:00:00Z`) - (lon / 15) * 3_600_000); // the sun's, there
  const { dusk } = getTimes(noon, lat, lon);
  if (!dusk || Number.isNaN(dusk.getTime())) return undefined;
  const there = whereItIs(timeZone, dusk);
  return daysBetween(date, there.date) * DAY + minutes(there.time);
}

/** The hike to show first: today's or the next one, none once they are all past; day is today's, 1 before the trip. */
export const nextHike = <E extends { day: number; hike?: Hike }>(events: E[], day: number) => events.find((e) => e.hike && e.day > 0 && e.day >= day);

/** The date of a day of a trip, undefined before it has dates. */
export const dateOf = ({ starts }: { starts: string }, day: number) => (starts && day > 0 ? addDays(starts, day - 1) : undefined);

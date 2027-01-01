import type { Trip, TripEvent } from "./api";

// Days are YYYY-MM-DD strings and times HH:MM, the clock on the wall where the trip is.

const DAY = 86_400_000;
const at = (date: string) => new Date(`${date}T00:00:00Z`);
const iso = (d: Date) => d.toISOString().slice(0, 10);
const locale = (lang: string) => (lang.startsWith("fr") ? "fr-FR" : "en-GB");

export const addDays = (date: string, n: number) => iso(new Date(at(date).getTime() + n * DAY));

/** How many days from a to b, 0 for the same. */
export const daysBetween = (a: string, b: string) => Math.round((at(b).getTime() - at(a).getTime()) / DAY);

/** The date and the time where the trip is; on this device without a time zone, or with one this browser doesn't know. */
export function whereItIs(timeZone: string, now = new Date()) {
  const part = (opts: Intl.DateTimeFormatOptions) => {
    try {
      return new Intl.DateTimeFormat("sv-SE", { ...opts, timeZone: timeZone || undefined }).format(now);
    } catch {
      return new Intl.DateTimeFormat("sv-SE", opts).format(now);
    }
  };
  return { date: part({ dateStyle: "short" }), time: part({ timeStyle: "short" }) };
}

/** "Fri 11 June", or with what opts asks for. */
export const dayName = (date: string, lang: string, opts: Intl.DateTimeFormatOptions = { weekday: "short", day: "numeric", month: "long" }) =>
  new Intl.DateTimeFormat(locale(lang), { ...opts, timeZone: "UTC" }).format(at(date));

/** "11–13 June", with the year when it isn't this one. */
export function rangeName(starts: string, ends: string, lang: string, today = iso(new Date())) {
  const year = starts.slice(0, 4) === today.slice(0, 4) && ends.slice(0, 4) === today.slice(0, 4) ? undefined : "numeric";
  return new Intl.DateTimeFormat(locale(lang), { day: "numeric", month: "long", year, timeZone: "UTC" }).formatRange(at(starts), at(ends));
}

/** "9:00" for 09:00. */
export const clock = (time: string) => time.replace(/^0/, "");

/** Where a trip is on a day: days until it starts, which day of how many it is, or over; undefined without dates. */
export function phase({ starts, ends }: Pick<Trip, "starts" | "ends">, today: string) {
  if (!starts) return undefined;
  if (today < starts) return { is: "before" as const, days: daysBetween(today, starts) };
  if (today > ends) return { is: "after" as const };
  return { is: "during" as const, day: daysBetween(starts, today) + 1, of: daysBetween(starts, ends) + 1 };
}

/** How many days the plan has: the trip's, and those past them that events are still on. One at least without dates. */
export const dayCount = ({ starts, ends }: Pick<Trip, "starts" | "ends">, events: Pick<TripEvent, "day">[]) =>
  Math.max(starts ? daysBetween(starts, ends) + 1 : 1, ...events.map((e) => e.day));

/**
 * What is on at a time of a day, and what comes next, in events, that day's. One without an end lasts until the next.
 * shortcut: yesterday's that end after midnight aren't on any more; look at the day before when night trains matter.
 */
export function nowAndNext(events: TripEvent[], time: string) {
  const timed = events.filter((e) => e.starts).sort((a, b) => a.starts.localeCompare(b.starts));
  const last = timed.findLast((e) => e.starts <= time);
  const over = last?.ends && last.ends > last.starts && last.ends <= time;
  return { now: over ? undefined : last, next: timed.find((e) => e.starts > time) };
}

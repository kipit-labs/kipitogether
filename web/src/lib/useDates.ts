import { useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { enGB, fr } from "react-day-picker/locale";

import type { Trip } from "./api";
import { dayName, phase, rangeName, whereItIs } from "./dates";

/** The day of a trip number n as people say it: its date, or "Day 2" before there are dates. */
export function useDates() {
  const { t, i18n } = useTranslation();
  const lang = i18n.language;
  return {
    /** For the kit's date fields. */
    locale: lang === "fr" ? fr : enGB,
    day: (date: string, opts?: Intl.DateTimeFormatOptions) => dayName(date, lang, opts),
    range: (r: { starts: string; ends: string }) => rangeName(r.starts, r.ends, lang),
    /** "In 12 days", "Day 2 of 3", "Over", or "No dates yet". */
    when: (trip: Pick<Trip, "starts" | "ends">, today: string) => {
      const p = phase(trip, today);
      if (!p) return t("trips.noDates");
      if (p.is === "after") return t("trips.over");
      if (p.is === "before") return t("trips.in", { count: p.days });
      return t("trips.dayOf", { n: p.day, count: p.of });
    },
  };
}

/** The date and the time where the trip is, kept up to date. */
export function useNow(timeZone: string) {
  const [now, setNow] = useState(() => new Date());
  useEffect(() => {
    const id = setInterval(() => setNow(new Date()), 20_000);
    return () => clearInterval(id);
  }, []);
  return whereItIs(timeZone, now);
}

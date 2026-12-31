import { useTranslation } from "react-i18next";

import { usePlan } from "@/features/trips/useTrip";
import { addDays } from "@/lib/dates";
import { useDates } from "@/lib/useDates";

/** Names a day of the trip by its date, "Day 2" before there are dates. */
export function useDayName() {
  const { t } = useTranslation();
  const { starts } = usePlan();
  const { day } = useDates();
  return (n: number, opts?: Intl.DateTimeFormatOptions) => (starts ? day(addDays(starts, n - 1), opts) : t("plan.dayN", { n }));
}

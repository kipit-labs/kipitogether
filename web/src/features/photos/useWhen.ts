import { useTranslation } from "react-i18next";

import type { Photo } from "@/lib/api";
import { clock } from "@/lib/dates";
import { useDates } from "@/lib/useDates";

import { taken } from "./album";

/** When a photo was taken, as people say it: "Sat 12 June, 12:48". */
export function useWhen() {
  const { t } = useTranslation();
  const { day } = useDates();
  return (photo: Photo) => {
    const { date, time } = taken(photo);
    return date ? t("photos.when", { day: day(date), time: clock(time) }) : t("photos.noDate");
  };
}

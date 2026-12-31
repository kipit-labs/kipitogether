import { useState } from "react";
import { useTranslation } from "react-i18next";
import { Button } from "@kipit-labs/kipitidy/button";
import { DateField } from "@kipit-labs/kipitidy/date-field";
import { PersonAvatar } from "@kipit-labs/kipitidy/person-avatar";

import { pictureOf, type Person } from "@/lib/api";
import { useDates } from "@/lib/useDates";

export const Face = ({ person, className }: { person: Person; className?: string }) => (
  <PersonAvatar person={person} src={pictureOf(person)} title={person.name} className={className ?? "size-7"} />
);

/** A trip's first and last day, as the form fields starts and ends; optional, both or none. */
export function TripDates({ starts: first = "", ends: last = "" }: { starts?: string; ends?: string }) {
  const { t } = useTranslation();
  const { locale } = useDates();
  const [{ starts, ends }, set] = useState({ starts: first, ends: last });
  return (
    <div className="space-y-2">
      <div className="grid grid-cols-2 gap-3">
        <DateField
          label={t("trips.starts")}
          name="starts"
          locale={locale}
          value={starts}
          onChange={(v) => set({ starts: v, ends: ends < v ? v : ends })}
        />
        <DateField label={t("trips.ends")} name="ends" locale={locale} value={ends} onChange={(v) => set({ starts: !starts || starts > v ? v : starts, ends: v })} />
      </div>
      {starts && (
        <Button variant="link" size="sm" className="px-1" onClick={() => set({ starts: "", ends: "" })}>
          {t("trips.clearDates")}
        </Button>
      )}
    </div>
  );
}

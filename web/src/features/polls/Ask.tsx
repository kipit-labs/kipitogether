import { useQueryClient } from "@tanstack/react-query";
import { Plus } from "lucide-react";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { useNavigate } from "react-router";
import { Button } from "@kipit-labs/kipitidy/button";
import { DateRangeField } from "@kipit-labs/kipitidy/date-field";
import { FloatingInput } from "@kipit-labs/kipitidy/floating-input";
import { Segmented, SegmentedItem } from "@kipit-labs/kipitidy/segmented";

import { FormSheet } from "@/components/FormSheet";
import { useChange, usePlan } from "@/features/trips/useTrip";
import { api } from "@/lib/api";
import { useDates } from "@/lib/useDates";

const MAX = 10;

/** Asks the others: yes or no, or which of some dates they can make. */
export function Ask({ dates: first = false, onClose }: { dates?: boolean; onClose: () => void }) {
  const { t } = useTranslation();
  const { id, base } = usePlan();
  const { locale } = useDates();
  const navigate = useNavigate();
  const client = useQueryClient();
  const [dates, setDates] = useState(first);
  const [rows, setRows] = useState(2);
  const [missing, setMissing] = useState(false);
  const ask = useChange(
    ({ question, ranges }: { question: string; ranges: { starts: string; ends: string }[] }) => api.ask(id, question, ranges),
    async (made) => {
      if (dates) {
        await client.invalidateQueries({ queryKey: ["trips", id] }); // its page leads back to the trip while the trip hasn't it
        await navigate(`${base}/polls/${made.id}`);
      }
      onClose();
    },
  );
  return (
    <FormSheet
      title={t("polls.new")}
      description={t("polls.newHint")}
      submit={t("polls.ask")}
      busy={ask.isPending}
      onClose={onClose}
      onSubmit={({ question, ...fields }) => {
        const ranges = Array.from({ length: dates ? rows : 0 }, (_, i) => ({ starts: fields[`starts${i}`], ends: fields[`ends${i}`] })).filter((r) => r.ends);
        if (dates && ranges.length < 2) return setMissing(true);
        ask.mutate({ question, ranges });
      }}
    >
      <Segmented value={dates ? "dates" : "yesNo"} onValueChange={(v) => setDates(v === "dates")} aria-label={t("polls.kind")} className="w-full">
        <SegmentedItem value="yesNo" className="flex-1">
          {t("polls.yesNo")}
        </SegmentedItem>
        <SegmentedItem value="dates" className="flex-1">
          {t("polls.dates")}
        </SegmentedItem>
      </Segmented>
      <FloatingInput
        key={String(dates)}
        label={t("polls.question")}
        name="question"
        required
        maxLength={120}
        autoComplete="off"
        defaultValue={dates ? t("polls.whichDates") : ""}
        placeholder={t("polls.example")}
      />
      {dates && (
        <div className="space-y-3">
          {Array.from({ length: rows }, (_, i) => (
            <DateRangeField key={i} label={t("polls.option", { n: i + 1 })} fromName={`starts${i}`} toName={`ends${i}`} locale={locale} />
          ))}
          {missing && (
            <p role="alert" className="px-1 text-sm text-destructive">
              {t("errors.invalid_poll_dates")}
            </p>
          )}
          {rows < MAX && (
            <Button variant="outline" size="sm" onClick={() => setRows(rows + 1)}>
              <Plus data-icon="inline-start" aria-hidden />
              {t("polls.addDates")}
            </Button>
          )}
        </div>
      )}
    </FormSheet>
  );
}

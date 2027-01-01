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
type Kind = "yesNo" | "choices" | "dates";

/** Asks the others: yes or no, which of some choices suit them, or which of some dates they can make. */
export function Ask({ dates: first = false, onClose }: { dates?: boolean; onClose: () => void }) {
  const { t } = useTranslation();
  const { id, base } = usePlan();
  const { locale } = useDates();
  const navigate = useNavigate();
  const client = useQueryClient();
  const [kind, setKind] = useState<Kind>(first ? "dates" : "yesNo");
  const dates = kind === "dates";
  const [rows, setRows] = useState(2);
  const [missing, setMissing] = useState(false);
  const ask = useChange(
    ({ question, ...of }: { question: string; dates?: { starts: string; ends: string }[]; choices?: string[] }) => api.ask(id, question, of),
    async (made) => {
      if (kind !== "yesNo") {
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
        const all = <T,>(of: (i: number) => T) => Array.from({ length: rows }, (_, i) => of(i));
        if (kind === "yesNo") return ask.mutate({ question });
        const ranges = dates ? all((i) => ({ starts: fields[`starts${i}`], ends: fields[`ends${i}`] })).filter((r) => r.ends) : [];
        const choices = dates ? [] : all((i) => fields[`choice${i}`].trim()).filter(Boolean);
        if (ranges.length + choices.length < 2) return setMissing(true);
        ask.mutate(dates ? { question, dates: ranges } : { question, choices });
      }}
    >
      <Segmented
        value={kind}
        onValueChange={(v) => {
          setKind(v as Kind);
          setMissing(false);
        }}
        aria-label={t("polls.kind")} className="w-full">
        <SegmentedItem value="yesNo" className="flex-1">
          {t("polls.yesNo")}
        </SegmentedItem>
        <SegmentedItem value="choices" className="flex-1">
          {t("polls.choices")}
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
      {kind !== "yesNo" && (
        <div className="space-y-3">
          {Array.from({ length: rows }, (_, i) =>
            dates ? (
              <DateRangeField key={`dates${i}`} label={t("polls.option", { n: i + 1 })} fromName={`starts${i}`} toName={`ends${i}`} locale={locale} />
            ) : (
              <FloatingInput key={`choice${i}`} label={t("polls.choice", { n: i + 1 })} name={`choice${i}`} maxLength={120} autoComplete="off" />
            ),
          )}
          {!dates && <p className="px-1 text-sm text-muted-foreground">{t("polls.severalHint")}</p>}
          {missing && (
            <p role="alert" className="px-1 text-sm text-destructive">
              {t(dates ? "errors.invalid_poll_dates" : "errors.invalid_poll_choices")}
            </p>
          )}
          {rows < MAX && (
            <Button type="button" variant="outline" size="sm" onClick={() => setRows(rows + 1)}>
              <Plus data-icon="inline-start" aria-hidden />
              {t(dates ? "polls.addDates" : "polls.addChoice")}
            </Button>
          )}
        </div>
      )}
    </FormSheet>
  );
}

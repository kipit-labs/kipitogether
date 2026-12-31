import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { Button } from "@kipit-labs/kipitidy/button";
import { CheckboxField } from "@kipit-labs/kipitidy/checkbox-field";
import { FloatingInput } from "@kipit-labs/kipitidy/floating-input";
import { FloatingSelect } from "@kipit-labs/kipitidy/floating-select";
import { FloatingTextarea } from "@kipit-labs/kipitidy/floating-textarea";
import { ResponsiveSheet, ResponsiveSheetContent, ResponsiveSheetHeader, ResponsiveSheetTitle } from "@kipit-labs/kipitidy/responsive-sheet";
import { Spinner } from "@kipit-labs/kipitidy/spinner";

import { FormSheet } from "@/components/FormSheet";
import { parseAmount, plainAmount } from "@/features/money/amounts";
import { useMoney } from "@/features/money/useMoney";
import { useDayName } from "@/features/plan/useDayName";
import { useChange, usePlan } from "@/features/trips/useTrip";
import { ApiError, api, type Money, type Paper } from "@/lib/api";
import { dayCount, dayName as dateName } from "@/lib/dates";
import { errorMessage } from "@/lib/errors";
import { ulid } from "@/lib/ulid";
import { useNow } from "@/lib/useDates";

import { draftOf } from "./draft";
import { ACCEPT, MAX_BYTES } from "./usePapers";

/** How long a ticket is waited for: past it, the person writes what it says. */
const READ_FOR = 60_000;

/** Puts the file in kipitdocs, and waits until it is read. */
async function read(trip: string, file: File, signal: AbortSignal): Promise<Paper> {
  if (file.size > MAX_BYTES || !ACCEPT.split(",").includes(file.type)) throw new ApiError(400, "not a ticket", "paper_refused");
  const { id } = await api.addPaper(trip, file, signal);
  for (const until = Date.now() + READ_FOR; ; ) {
    const paper = await api.paper(trip, id, signal);
    if (paper.status !== "waiting" || Date.now() > until) return paper;
    await new Promise((done) => setTimeout(done, 1000));
    signal.throwIfAborted();
  }
}

/** Adds a ticket to the trip: kipitdocs keeps and reads it, and a person checks what was read before it is in the plan. */
export function TicketSheet({ file, onClose }: { file: File; onClose: () => void }) {
  const { t } = useTranslation();
  const { id } = usePlan();
  const [key] = useState(() => ulid());
  const paper = useQuery({ queryKey: ["ticket", key], queryFn: ({ signal }) => read(id, file, signal), retry: false, gcTime: 0, staleTime: Infinity });
  const money = useMoney();
  if (paper.data && !money.isPending) return <Check paper={paper.data} money={money.data?.canAdd ? money.data : undefined} onClose={onClose} />;
  return (
    <ResponsiveSheet open onOpenChange={(open) => !open && onClose()}>
      <ResponsiveSheetContent closeLabel={t("common.close")} aria-describedby={undefined}>
        <ResponsiveSheetHeader>
          <ResponsiveSheetTitle>{t("papers.add")}</ResponsiveSheetTitle>
        </ResponsiveSheetHeader>
        <div className="space-y-4 px-4 pb-6">
          <p className="truncate font-medium">{file.name}</p>
          {paper.error && !paper.isFetching ? (
            <>
              <p role="alert" className="text-sm text-destructive">
                {errorMessage(paper.error)}
              </p>
              {!(paper.error instanceof ApiError && paper.error.code === "paper_refused") && (
                <Button variant="outline" onClick={() => void paper.refetch()}>
                  {t("common.retry")}
                </Button>
              )}
            </>
          ) : (
            <p role="status" className="flex items-center gap-2 text-sm text-muted-foreground">
              <Spinner />
              {t("papers.reading")}
            </p>
          )}
        </div>
      </ResponsiveSheetContent>
    </ResponsiveSheet>
  );
}

/** What was read, for a person to check; money is where its price may go, undefined for nowhere. */
function Check({ paper, money, onClose }: { paper: Paper; money?: Money; onClose: () => void }) {
  const { t, i18n } = useTranslation();
  const plan = usePlan();
  const dayName = useDayName();
  const today = useNow(plan.timeZone).date;
  const { ticket } = paper;
  // Read once: the trip is read again meanwhile, and what the person wrote stays.
  const [draft] = useState(() => draftOf(paper, plan, t));
  const [day, setDay] = useState(draft.day);
  const [starts, setStarts] = useState(draft.starts);
  const priced = !!money && !!ticket?.price && ticket.currency === money.currency;
  const [spend, setSpend] = useState(priced && !ticket.unsure.includes("price"));
  const [amount, setAmount] = useState(priced ? plainAmount(ticket.price, ticket.currency) : "");
  const [paidBy, setPaidBy] = useState((money?.members.find((m) => m.me) ?? money?.members[0])?.id ?? "");
  const [categoryId, setCategory] = useState(money?.categories[0]?.id ?? "");
  const [tried, setTried] = useState(false);
  const [paid, setPaid] = useState(false);
  // Kept while it is tried again, so it is never added twice.
  const [key] = useState(() => ulid());
  const value = money && parseAmount(amount, money.currency);
  const days = Array.from({ length: dayCount(plan, plan.events) + (plan.starts ? 0 : 1) }, (_, i) => i + 1);
  const save = useChange(async (e: { title: string; place: string; note: string; ends: string }) => {
    if (spend && value && !paid) {
      await api.addExpense(plan.id, { amount: value, note: e.title, paidBy, categoryId, date: today, key });
      setPaid(true);
    }
    await api.addEvent(plan.id, { ...e, day, starts, version: 0, paper: paper.id });
  }, onClose);
  const check = (field: "date" | "starts" | "price") => (ticket?.unsure.includes(field) ? <Unsure /> : undefined);
  return (
    <FormSheet
      title={t("papers.check")}
      description={t(ticket ? "papers.checkHint" : "papers.unread")}
      submit={t("papers.save")}
      busy={save.isPending}
      onClose={onClose}
      onSubmit={({ title, place, note, ends = "" }) => {
        setTried(true);
        if (!spend || value) save.mutate({ title, place, note, ends: starts && ends });
      }}
    >
      <FloatingInput label={t("plan.what")} name="title" required maxLength={120} defaultValue={draft.title} autoComplete="off" />
      <FloatingSelect
        label={t("plan.day")}
        value={String(day)}
        onValueChange={(v) => setDay(Number(v))}
        options={[{ value: "0", label: t("plan.anIdea") }, ...days.map((n) => ({ value: String(n), label: dayName(n) }))]}
        description={
          draft.day > 0 ? (
            check("date")
          ) : ticket?.date ? (
            <Unsure>{t("papers.otherDay", { date: dateName(ticket.date, i18n.language, { dateStyle: "full" }) })}</Unsure>
          ) : (
            <Unsure>{t("papers.noDay")}</Unsure>
          )
        }
      />
      {day > 0 && (
        <div className="grid grid-cols-2 gap-3">
          <FloatingInput type="time" label={t("plan.starts")} value={starts} onChange={(e) => setStarts(e.target.value)} description={check("starts")} />
          <FloatingInput type="time" label={t("plan.ends")} name="ends" defaultValue={draft.ends} disabled={!starts} />
        </div>
      )}
      <FloatingInput label={t("plan.place")} name="place" maxLength={200} defaultValue={draft.place} autoComplete="off" />
      <FloatingTextarea label={t("plan.note")} name="note" maxLength={2000} />
      {money && !paid && <CheckboxField label={t("papers.spend")} description={t("money.addHint")} checked={spend} onCheckedChange={setSpend} />}
      {money && spend && !paid && (
        <>
          <FloatingInput
            label={t("money.amount", { currency: money.currency })}
            inputMode="decimal"
            required
            autoComplete="off"
            value={amount}
            onChange={(e) => setAmount(e.target.value)}
            description={check("price")}
            error={tried && !value ? t("money.badAmount") : undefined}
          />
          <FloatingSelect label={t("money.paidBy")} value={paidBy} onValueChange={setPaidBy} options={money.members.map((m) => ({ value: m.id, label: m.name }))} />
          <FloatingSelect label={t("money.category")} value={categoryId} onValueChange={setCategory} options={money.categories.map((c) => ({ value: c.id, label: c.name }))} />
        </>
      )}
      {paid && <p className="text-sm text-muted-foreground">{t("papers.paid")}</p>}
    </FormSheet>
  );
}

function Unsure({ children }: { children?: string }) {
  const { t } = useTranslation();
  return <span className="font-medium text-warning">{children ?? t("papers.unsure")}</span>;
}

import { useState } from "react";
import { useTranslation } from "react-i18next";
import { CheckboxField } from "@kipit-labs/kipitidy/checkbox-field";
import { FloatingInput } from "@kipit-labs/kipitidy/floating-input";
import { FloatingSelect } from "@kipit-labs/kipitidy/floating-select";
import { FloatingTextarea } from "@kipit-labs/kipitidy/floating-textarea";

import { SheetForm } from "@/components/FormSheet";
import { parseAmount, plainAmount } from "@/features/money/amounts";
import { useDayName } from "@/features/plan/useDayName";
import { useChange, usePlan } from "@/features/trips/useTrip";
import { api, type Money, type Paper } from "@/lib/api";
import { dayCount, dayName as dateName } from "@/lib/dates";
import { useNow } from "@/lib/useDates";

import { draftOf } from "./draft";
import { Unsure } from "./Unsure";

/** The event a ticket makes, for a person to check; money is where its price may go, undefined for nowhere, with that key. */
export function EventForm({ paper, money, spendKey, onClose }: { paper: Paper; money?: Money; spendKey: string; onClose: () => void }) {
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
  const value = money && parseAmount(amount, money.currency);
  const days = Array.from({ length: dayCount(plan, plan.events) + (plan.starts ? 0 : 1) }, (_, i) => i + 1);
  const save = useChange(async (e: { title: string; place: string; note: string; ends: string }) => {
    if (spend && value && !paid) {
      await api.addExpense(plan.id, { amount: value, note: e.title, paidBy, categoryId, date: today, key: spendKey });
      setPaid(true);
    }
    await api.addEvent(plan.id, { ...e, day, starts, version: 0, paper: paper.id });
  }, onClose);
  const check = (field: "date" | "starts" | "price") => (ticket?.unsure.includes(field) ? <Unsure /> : undefined);
  return (
    <SheetForm
      submit={t("papers.save")}
      busy={save.isPending}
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
    </SheetForm>
  );
}

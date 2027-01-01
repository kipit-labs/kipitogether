import { useState, type ReactNode } from "react";
import { useTranslation } from "react-i18next";
import { DateField } from "@kipit-labs/kipitidy/date-field";
import { FloatingInput } from "@kipit-labs/kipitidy/floating-input";
import { FloatingSelect } from "@kipit-labs/kipitidy/floating-select";

import { Sheet, SheetForm } from "@/components/FormSheet";
import { useChange, usePlan } from "@/features/trips/useTrip";
import { api, type Expense, type Money } from "@/lib/api";
import { ulid } from "@/lib/ulid";
import { useDates, useNow } from "@/lib/useDates";

import { parseAmount } from "./amounts";

/** Adds an expense for everyone to the trip's money. */
export function ExpenseSheet({ money, onClose }: { money: Money; onClose: () => void }) {
  const { t } = useTranslation();
  return (
    <Sheet title={t("money.add")} description={t("money.addHint")} onClose={onClose}>
      <ExpenseForm money={money} submit={t("common.add")} onClose={onClose} />
    </Sheet>
  );
}

/** What an expense starts with, and what to say of its fields. */
export type ExpenseDraft = { amount: string; note: string; date: string; key: string; amountHint?: ReactNode; dateHint?: ReactNode };

export function ExpenseForm({ money, draft, submit, onClose }: { money: Money; draft?: ExpenseDraft; submit: string; onClose: () => void }) {
  const { t } = useTranslation();
  const plan = usePlan();
  const { locale } = useDates();
  const today = useNow(plan.timeZone).date;
  const [amount, setAmount] = useState(draft?.amount ?? "");
  const [tried, setTried] = useState(false);
  const [paidBy, setPaidBy] = useState((money.members.find((m) => m.me) ?? money.members[0])?.id ?? "");
  const [categoryId, setCategory] = useState(money.categories[0]?.id ?? "");
  const [date, setDate] = useState(draft?.date || today);
  // Kept while it is tried again, so it is never added twice.
  const [key] = useState(() => draft?.key ?? ulid());
  const value = parseAmount(amount, money.currency);
  const save = useChange((e: Expense) => api.addExpense(plan.id, e), onClose);
  return (
    <SheetForm
      submit={submit}
      busy={save.isPending}
      onSubmit={({ note }) => {
        setTried(true);
        if (value) save.mutate({ amount: value, note, paidBy, categoryId, date, key });
      }}
    >
      <FloatingInput
        label={t("money.amount", { currency: money.currency })}
        inputMode="decimal"
        required
        autoFocus={!draft}
        autoComplete="off"
        value={amount}
        onChange={(e) => setAmount(e.target.value)}
        description={draft?.amountHint}
        error={tried && !value ? t("money.badAmount") : undefined}
      />
      <FloatingInput label={t("money.what")} name="note" maxLength={200} defaultValue={draft?.note} autoComplete="off" />
      <FloatingSelect label={t("money.paidBy")} value={paidBy} onValueChange={setPaidBy} options={money.members.map((m) => ({ value: m.id, label: m.name }))} />
      <FloatingSelect label={t("money.category")} value={categoryId} onValueChange={setCategory} options={money.categories.map((c) => ({ value: c.id, label: c.name }))} />
      <DateField label={t("money.date")} locale={locale} value={date} onChange={setDate} />
      {draft?.dateHint && <p className="text-sm">{draft.dateHint}</p>}
    </SheetForm>
  );
}

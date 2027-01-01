import { useState } from "react";
import { useTranslation } from "react-i18next";
import { useNavigate } from "react-router";
import { toast } from "sonner";
import { CheckboxField } from "@kipit-labs/kipitidy/checkbox-field";
import { FloatingInput } from "@kipit-labs/kipitidy/floating-input";

import { FormSheet } from "@/components/FormSheet";
import { useChange, usePlan } from "@/features/trips/useTrip";
import { api } from "@/lib/api";
import { useMe } from "@/lib/auth";

import { useNames } from "./useNames";

/** Names a trip made from this one and says what comes along, then goes to it. */
export function AgainSheet({ onClose }: { onClose: () => void }) {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const names = useNames();
  const me = useMe();
  const plan = usePlan();
  const [on, setOn] = useState({ people: true, todos: true, packing: true, ideas: true, plan: false });
  const others = plan.members.filter((m) => m.person.id !== me.id).map((m) => m.person.name);
  const ideas = plan.events.filter((e) => e.day === 0).length;
  const events = plan.events.length - ideas;
  const add = useChange(
    (name: string) => api.again(plan.id, { name, timeZone: plan.timeZone, ...on }),
    async ({ id, without }) => {
      await navigate(`/trips/${id}`);
      if (without.length > 0) toast.warning(t("again.without", { names: names(without) }));
      onClose();
    },
  );
  const field = (key: keyof typeof on, label: string, description: string) => (
    <CheckboxField label={label} description={description} checked={on[key]} onCheckedChange={(v) => setOn({ ...on, [key]: v })} />
  );
  return (
    <FormSheet title={t("recap.plan")} description={t("again.hint")} submit={t("trips.create")} busy={add.isPending} onClose={onClose} onSubmit={({ name }) => add.mutate(name)}>
      <FloatingInput label={t("trips.name")} name="name" required autoFocus maxLength={60} autoComplete="off" />
      {others.length + plan.todos.length + plan.packing.length + plan.events.length > 0 && (
        <fieldset className="space-y-4">
          <legend className="mb-3 text-sm text-muted-foreground">{t("again.bring", { name: plan.name })}</legend>
          {others.length > 0 && field("people", t("again.people"), names(others))}
          {plan.todos.length > 0 && field("todos", t("again.todos"), t("again.todosHint", { count: plan.todos.length }))}
          {plan.packing.length > 0 && field("packing", t("packing.title"), t("again.packingHint", { count: plan.packing.length }))}
          {ideas > 0 && field("ideas", t("again.ideas"), String(ideas))}
          {events > 0 && field("plan", t("again.plan"), t("again.planHint", { count: events }))}
        </fieldset>
      )}
    </FormSheet>
  );
}

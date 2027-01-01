import { Trash2 } from "lucide-react";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { Button } from "@kipit-labs/kipitidy/button";
import { DateField } from "@kipit-labs/kipitidy/date-field";
import { FloatingInput } from "@kipit-labs/kipitidy/floating-input";
import { FloatingSelect } from "@kipit-labs/kipitidy/floating-select";

import { FormSheet } from "@/components/FormSheet";
import { useChange, usePlan } from "@/features/trips/useTrip";
import { api, type Todo } from "@/lib/api";
import { useDates } from "@/lib/useDates";

const NOBODY = "nobody"; // a select has no empty value

/** Adds a to-do, or changes one. */
export function TodoSheet({ todo, onClose }: { todo?: Todo; onClose: () => void }) {
  const { t } = useTranslation();
  const plan = usePlan();
  const { locale } = useDates();
  const [person, setPerson] = useState(todo?.person || NOBODY);
  const [due, setDue] = useState(todo?.due ?? "");
  const save = useChange(async (e: Omit<Todo, "id" | "done">) => (todo ? api.editTodo(plan.id, todo.id, e) : api.addTodo(plan.id, e)), onClose);
  const remove = useChange(() => api.deleteTodo(plan.id, todo!.id), onClose);
  // As EventSheet's.
  const version = plan.todos.find((x) => x.id === todo?.id)?.version ?? todo?.version ?? 0;
  return (
    <FormSheet
      title={t(todo ? "todos.edit" : "todos.new")}
      submit={t(todo ? "common.save" : "common.add")}
      busy={save.isPending || remove.isPending}
      onClose={onClose}
      onSubmit={({ text }) => save.mutate({ text, person: person === NOBODY ? "" : person, due, version })}
      extra={
        todo && (
          <Button variant="ghost" className="text-destructive sm:mr-auto" onClick={() => remove.mutate()}>
            <Trash2 data-icon="inline-start" aria-hidden />
            {t("common.delete")}
          </Button>
        )
      }
    >
      <FloatingInput label={t("todos.what")} name="text" required autoFocus={!todo} maxLength={120} defaultValue={todo?.text} autoComplete="off" />
      <FloatingSelect
        label={t("todos.who")}
        value={person}
        onValueChange={setPerson}
        options={[{ value: NOBODY, label: t("todos.nobody") }, ...plan.people.map(({ person: p }) => ({ value: p.id, label: p.guest ? t("guests.named", { name: p.name }) : p.name }))]}
      />
      <div>
        <DateField label={t("todos.due")} locale={locale} value={due} onChange={setDue} />
        {due && (
          <Button variant="link" size="sm" className="px-1" onClick={() => setDue("")}>
            {t("todos.clearDue")}
          </Button>
        )}
      </div>
    </FormSheet>
  );
}

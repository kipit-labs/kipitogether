import { ListChecks, Pencil, Plus } from "lucide-react";
import { useId, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link } from "react-router";
import { Button } from "@kipit-labs/kipitidy/button";
import { Checkbox } from "@kipit-labs/kipitidy/checkbox";
import { EmptyState } from "@kipit-labs/kipitidy/empty-state";
import { Section } from "@kipit-labs/kipitidy/section";
import { PageBody } from "@kipit-labs/kipitidy/top-bar";
import { cn } from "cn";

import { TopBar } from "@/features/layout/TopBar";
import { TodoTabs } from "@/features/packing/Packing";
import { Face } from "@/features/trips/parts";
import { useChange, usePlan } from "@/features/trips/useTrip";
import { api, type Todo } from "@/lib/api";
import { useMe } from "@/lib/auth";
import { useDates, useNow } from "@/lib/useDates";

import { TodoSheet } from "./TodoSheet";

/** What there is to do for the trip, what is done last. */
export function Todos() {
  const { t } = useTranslation();
  const plan = usePlan();
  const [editing, setEditing] = useState<Todo | "new">();
  const add = plan.canEdit && (
    <Button onClick={() => setEditing("new")}>
      <Plus data-icon="inline-start" aria-hidden />
      {t("todos.todo")}
    </Button>
  );
  const done = plan.todos.filter((x) => x.done);
  return (
    <>
      <TopBar crumbs={[{ label: plan.name, link: <Link to={plan.base} /> }, { label: t("nav.todos") }]} actions={plan.todos.length > 0 && add} />
      <PageBody className="max-w-3xl">
        <TodoTabs on="todos" />
        {plan.todos.length === 0 ? (
          <EmptyState icon={ListChecks} title={t("todos.empty")} description={t("todos.emptyHint")} action={add} />
        ) : (
          <>
            <Section title={t("todos.left")}>
              {done.length === plan.todos.length ? (
                <p className="text-sm text-muted-foreground">{t("todos.allDone")}</p>
              ) : (
                <TodoList label={t("todos.left")} todos={plan.todos.filter((x) => !x.done)} onEdit={setEditing} />
              )}
            </Section>
            {done.length > 0 && (
              <Section title={t("todos.done")}>
                <TodoList label={t("todos.done")} todos={done} onEdit={setEditing} />
              </Section>
            )}
          </>
        )}
      </PageBody>
      {editing && <TodoSheet todo={editing === "new" ? undefined : editing} onClose={() => setEditing(undefined)} />}
    </>
  );
}

/** To-dos to tick off, with who does each and by when; onEdit gives editors a pencil. */
export function TodoList({ label, todos, onEdit }: { label: string; todos: Todo[]; onEdit?: (todo: Todo) => void }) {
  return (
    <ul aria-label={label} className="divide-y">
      {todos.map((todo) => (
        <Row key={todo.id} todo={todo} onEdit={onEdit} />
      ))}
    </ul>
  );
}

function Row({ todo, onEdit }: { todo: Todo; onEdit?: (todo: Todo) => void }) {
  const { t } = useTranslation();
  const id = useId();
  const me = useMe();
  const plan = usePlan();
  const { day } = useDates();
  const { date } = useNow(plan.timeZone);
  const tick = useChange((v: boolean) => api.setTodoDone(plan.id, todo.id, v));
  const done = tick.isPending ? tick.variables : todo.done;
  const person = plan.people.find((m) => m.person.id === todo.person)?.person;
  return (
    <li className="flex min-h-12 items-center gap-3 py-1.5">
      <Checkbox id={id} checked={done} disabled={tick.isPending || !(plan.canEdit || todo.person === me.id)} onCheckedChange={(v) => tick.mutate(v === true)} />
      <label htmlFor={id} className={cn("min-w-0 flex-1 break-words", done && "text-muted-foreground line-through")}>
        {todo.text}
      </label>
      {todo.due && (
        <time dateTime={todo.due} className={cn("shrink-0 text-sm text-muted-foreground", !done && todo.due < date && "font-medium text-destructive")}>
          {day(todo.due, { day: "numeric", month: "short" })}
        </time>
      )}
      {person && <Face person={person} />}
      {onEdit && plan.canEdit && (
        <Button variant="ghost" size="icon-sm" className="text-muted-foreground" aria-label={t("common.edit", { name: todo.text })} onClick={() => onEdit(todo)}>
          <Pencil />
        </Button>
      )}
    </li>
  );
}

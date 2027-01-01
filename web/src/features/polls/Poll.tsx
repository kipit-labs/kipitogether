import { Check, CircleHelp, Minus, Trash2, X } from "lucide-react";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, Navigate, useNavigate, useParams } from "react-router";
import { Badge } from "@kipit-labs/kipitidy/badge";
import { Button } from "@kipit-labs/kipitidy/button";
import { ConfirmDialog } from "@kipit-labs/kipitidy/confirm-dialog";
import { Section } from "@kipit-labs/kipitidy/section";
import { Segmented, SegmentedItem } from "@kipit-labs/kipitidy/segmented";
import { PageBody } from "@kipit-labs/kipitidy/top-bar";
import { cn } from "cn";

import { TopBar } from "@/features/layout/TopBar";
import { EventSheet } from "@/features/plan/EventSheet";
import { nameOf } from "@/features/trips/names";
import { Face } from "@/features/trips/parts";
import { useChange, usePlan } from "@/features/trips/useTrip";
import { type Answer, api, type Option, type Person, type Poll } from "@/lib/api";
import { useMe } from "@/lib/auth";
import { useDates } from "@/lib/useDates";

import { Choices } from "./Choices";
import { Nudge } from "./Nudge";
import { best, count, missing, ofChoices } from "./state";

const marks = {
  yes: { icon: Check, look: "bg-success text-white dark:text-black" },
  maybe: { icon: CircleHelp, look: "bg-warning text-white dark:text-black" },
  no: { icon: X, look: "border bg-muted text-muted-foreground" },
} as const;

/** A question: what everyone answers, the person's own answers to give, and for its editors the choice. */
export function PollPage() {
  const { t } = useTranslation();
  const me = useMe();
  const plan = usePlan();
  const navigate = useNavigate();
  const { poll: id } = useParams();
  const poll = plan.polls.find((p) => p.id === id);
  const answer = useChange((a: Record<string, Answer>) => api.answer(plan.id, id!, a));
  const close = useChange((choice: string) => api.closePoll(plan.id, id!, choice));
  const remove = useChange(() => api.deletePoll(plan.id, id!), () => navigate(plan.base, { replace: true }));
  if (!poll) return <Navigate to={plan.base} replace />;
  const top = best(poll, plan.people);
  const waiting = missing(poll, plan.people);
  const choices = ofChoices(poll);
  const chosen = poll.options.find((o) => o.id === poll.chosen);
  const others = plan.people.map((m) => m.person).filter((p) => p.id !== me.id);
  return (
    <>
      <TopBar
        crumbs={[{ label: plan.name, link: <Link to={plan.base} /> }, { label: poll.question }]}
        actions={
          plan.canEdit && (
            <ConfirmDialog
              trigger={
                <Button variant="ghost" size="icon" aria-label={t("polls.delete")} disabled={remove.isPending}>
                  <Trash2 />
                </Button>
              }
              title={t("common.deleteTitle", { name: poll.question })}
              description={t("polls.deleteHint")}
              confirmLabel={t("common.delete")}
              cancelLabel={t("common.cancel")}
              onConfirm={() => remove.mutate()}
            />
          )
        }
      />
      <PageBody className="max-w-4xl">
        <div className="space-y-1">
          <p className="font-heading text-2xl font-semibold break-words">{poll.question}</p>
          <p className="text-muted-foreground">
            {t(poll.closed ? "polls.closed" : choices ? "polls.pickAll" : "polls.askedBy", { name: nameOf(plan.members, poll.by) ?? t("polls.someone") })}
          </p>
        </div>
        {choices ? (
          <Choices
            label={poll.question}
            count={plan.people.length}
            sending={answer.isPending ? answer.variables : undefined}
            onAnswer={poll.closed ? undefined : answer.mutate}
            choices={poll.options.map((o) => {
              const people = plan.people.map((m) => m.person).filter((p) => o.answers[p.id] === "yes");
              const marked = poll.closed ? o === chosen : top.includes(o.id);
              return {
                id: o.id,
                text: o.text,
                mine: o.answers[me.id],
                yes: people.length,
                people,
                marked,
                extra: <Choose poll={poll} option={o} name={o.text} best={marked} choosing={close.isPending} onChoose={() => close.mutate(o.id)} />,
              };
            })}
          />
        ) : (
          <ul className="space-y-3">
            {poll.options.map((o) => (
              <OptionCard
                key={o.id}
                poll={poll}
                option={o}
                others={others}
                mine={(answer.isPending && answer.variables[o.id]) || o.answers[me.id]}
                onAnswer={(a) => answer.mutate({ [o.id]: a })}
                best={top.includes(o.id)}
                choosing={close.isPending}
                onChoose={() => close.mutate(o.id)}
              />
            ))}
          </ul>
        )}
        {choices && chosen && plan.canEdit && <ToPlan text={chosen.text} />}
        {!poll.closed && (
          <div className="flex flex-wrap items-center justify-between gap-3">
            <Waiting people={waiting} />
            <span className="flex gap-2">
              <Nudge poll={poll} />
              {plan.canEdit && (
                <Button variant="outline" size="sm" loading={close.isPending} onClick={() => close.mutate("")}>
                  {t(poll.dates || choices ? "polls.closeWithout" : "polls.close")}
                </Button>
              )}
            </span>
          </div>
        )}
      </PageBody>
    </>
  );
}

/** Puts what was chosen in the plan. */
function ToPlan({ text }: { text: string }) {
  const { t } = useTranslation();
  const { base, events } = usePlan();
  const [adding, setAdding] = useState(false);
  const there = events.find((e) => e.title === text);
  return (
    <Section title={t("polls.itIs", { name: text })}>
      <div className="flex flex-wrap items-center justify-between gap-3">
        <p className="text-sm text-muted-foreground">{t(there ? "polls.inPlan" : "polls.toPlanHint")}</p>
        {there ? (
          <Button asChild variant="outline">
            <Link to={`${base}/plan?day=${there.day}`}>{t("polls.seePlan")}</Link>
          </Button>
        ) : (
          <Button onClick={() => setAdding(true)}>{t("polls.toPlan")}</Button>
        )}
      </div>
      {adding && <EventSheet editing={{ day: 1, title: text }} onClose={() => setAdding(false)} />}
    </Section>
  );
}

/** Who hasn't answered yet. */
export function Waiting({ people }: { people: Person[] }) {
  const { t, i18n } = useTranslation();
  const names = new Intl.ListFormat(i18n.language).format(people.map((p) => p.name));
  return <span className="min-w-0 text-sm text-muted-foreground">{people.length ? t("polls.waiting", { names }) : t("polls.allAnswered")}</span>;
}

type OptionProps = {
  poll: Poll;
  option: Option;
  others: Person[];
  mine?: Answer;
  onAnswer: (a: Answer) => void;
  best: boolean;
  choosing: boolean;
  onChoose: () => void;
};

function OptionCard({ poll, option, others, mine, onAnswer, best: top, choosing, onChoose }: OptionProps) {
  const { t } = useTranslation();
  const { range } = useDates();
  const { people } = usePlan();
  const name = poll.dates ? range(option) : poll.question;
  const chosen = poll.chosen === option.id;
  return (
    <li
      aria-label={name}
      className={cn("grid items-center gap-x-6 gap-y-3 rounded-xl border bg-card p-4 md:grid-cols-[minmax(9rem,1fr)_auto_13rem_6.5rem]", (chosen || (top && !poll.closed && poll.dates)) && "border-foreground/40")}
    >
      <div>
        {poll.dates && <p className="font-medium">{name}</p>}
        <p className="text-sm text-muted-foreground">{t("polls.yesCount", { n: count(option, "yes", people), count: people.length })}</p>
      </div>
      {others.length > 0 && (
        <ul className="flex flex-wrap gap-2">
          {others.map((p) => (
            <li key={p.id} className="w-12 text-center">
              <span className="relative inline-block pr-1.5 pb-1">
                <Face person={p} className="size-8" />
                <Mark answer={option.answers[p.id]} name={p.name} />
              </span>
              <span aria-hidden className="block truncate text-xs text-muted-foreground">
                {p.name}
              </span>
            </li>
          ))}
        </ul>
      )}
      <div className="md:col-start-3">
        {poll.closed ? (
          mine && <span className="text-sm text-muted-foreground">{t("polls.mine", { answer: t(`polls.${mine}`) })}</span>
        ) : (
          <Segmented value={mine ?? ""} onValueChange={(v) => onAnswer(v as Answer)} aria-label={t("polls.yourAnswer", { name })} className="w-full md:w-fit">
            {(poll.dates ? (["yes", "maybe", "no"] as const) : (["yes", "no"] as const)).map((a) => (
              <SegmentedItem key={a} value={a} className="flex-1">
                {t(`polls.${a}`)}
              </SegmentedItem>
            ))}
          </Segmented>
        )}
      </div>
      <div className="md:col-start-4 md:justify-self-end">
        {poll.dates && <Choose poll={poll} option={option} name={name} best={top} choosing={choosing} onChoose={onChoose} className="w-full md:w-fit" />}
      </div>
    </li>
  );
}

type ChooseProps = { poll: Poll; option: Option; name: string; best: boolean; choosing: boolean; onChoose: () => void; className?: string };

/** Ends the poll with an option, for who can edit; then says which it was. */
function Choose({ poll, option, name, best: top, choosing, onChoose, className }: ChooseProps) {
  const { t } = useTranslation();
  const { canEdit } = usePlan();
  if (poll.chosen === option.id) return <Badge>{t("polls.chosen")}</Badge>;
  if (!canEdit || poll.closed) return null;
  return (
    <Button variant={top ? "default" : "outline"} className={className} disabled={choosing} aria-label={t("polls.chooseThis", { name })} onClick={onChoose}>
      {t("polls.choose")}
    </Button>
  );
}

function Mark({ answer, name }: { answer?: Answer; name: string }) {
  const { t } = useTranslation();
  const { icon: Icon, look } = answer ? marks[answer] : { icon: Minus, look: "border bg-background text-muted-foreground" };
  return (
    <span className={cn("absolute right-0 bottom-0 flex size-4.5 items-center justify-center rounded-full", look)}>
      <Icon className="size-3" aria-hidden />
      <span className="sr-only">{t("polls.answerOf", { name, answer: t(`polls.${answer ?? "none"}`) })}</span>
    </span>
  );
}

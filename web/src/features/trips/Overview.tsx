import { CalendarSearch, Plus, UserPlus } from "lucide-react";
import { useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link } from "react-router";
import { AvatarGroup } from "@kipit-labs/kipitidy/avatar";
import { Button } from "@kipit-labs/kipitidy/button";
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from "@kipit-labs/kipitidy/dropdown-menu";
import { Section } from "@kipit-labs/kipitidy/section";
import { PageBody } from "@kipit-labs/kipitidy/top-bar";

import { NextHike } from "@/features/hikes/HikeCard";
import { HikeSheet } from "@/features/hikes/HikeSheet";
import { useCanAddHike } from "@/features/hikes/useHikes";
import { TopBar } from "@/features/layout/TopBar";
import { Budget } from "@/features/money/Budget";
import { ExpenseSheet } from "@/features/money/ExpenseSheet";
import { useMoney } from "@/features/money/useMoney";
import { ToBring } from "@/features/packing/Packing";
import { Papers } from "@/features/papers/Papers";
import { PaperSheet } from "@/features/papers/PaperSheet";
import { ACCEPT, usePapers } from "@/features/papers/usePapers";
import { EventSheet } from "@/features/plan/EventSheet";
import { Ask } from "@/features/polls/Ask";
import { PickForm } from "@/features/polls/Choices";
import { Nudge } from "@/features/polls/Nudge";
import { Waiting } from "@/features/polls/Poll";
import { count, missing, ofChoices } from "@/features/polls/state";
import { GoAgain, Recap } from "@/features/recap/Recap";
import { TodoSheet } from "@/features/todos/TodoSheet";
import { TodoList } from "@/features/todos/Todos";
import { api, type Poll } from "@/lib/api";
import { useMe } from "@/lib/auth";
import { phase } from "@/lib/dates";
import { useDates, useNow } from "@/lib/useDates";

import { nameOf } from "./names";
import { Face } from "./parts";
import { useChange, usePlan } from "./useTrip";

type Adding = "event" | "idea" | "todo" | "poll" | "dates" | "expense" | "hike";

const SHOWN = 6;

/** A trip at a glance: what is up to the person first, then what there is to do and what is asked. */
export function Overview() {
  const { t } = useTranslation();
  const plan = usePlan();
  const { range, when } = useDates();
  const { date } = useNow(plan.timeZone);
  const [adding, setAdding] = useState<Adding>();
  const money = useMoney().data;
  const canAddPaper = !!usePapers().data?.canAdd && plan.canEdit;
  const canAddHike = useCanAddHike();
  const [paper, setPaper] = useState<File>();
  const picker = useRef<HTMLInputElement>(null);
  const pick = () => picker.current?.click();
  const close = () => setAdding(undefined);
  const left = plan.todos.filter((x) => !x.done);
  const over = phase(plan, date)?.is === "after";
  return (
    <>
      <TopBar
        crumbs={[{ label: plan.name }]}
        actions={
          <>
            <Button asChild variant="outline">
              <Link to={`${plan.base}/members`}>
                <UserPlus data-icon="inline-start" aria-hidden />
                {t(plan.owns ? "trips.invite" : "nav.members")}
              </Link>
            </Button>
            {plan.canEdit && (
              <DropdownMenu>
                <DropdownMenuTrigger asChild>
                  <Button>
                    <Plus data-icon="inline-start" aria-hidden />
                    {t("common.add")}
                  </Button>
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end">
                  {(["event", "idea", "todo", "poll"] as const).map((what) => (
                    <DropdownMenuItem key={what} onSelect={() => setAdding(what)}>
                      {t(`trips.adding.${what}`)}
                    </DropdownMenuItem>
                  ))}
                  {canAddHike && <DropdownMenuItem onSelect={() => setAdding("hike")}>{t("hikes.hike")}</DropdownMenuItem>}
                  {money?.canAdd && <DropdownMenuItem onSelect={() => setAdding("expense")}>{t("trips.adding.expense")}</DropdownMenuItem>}
                  {canAddPaper && <DropdownMenuItem onSelect={pick}>{t("trips.adding.paper")}</DropdownMenuItem>}
                </DropdownMenuContent>
              </DropdownMenu>
            )}
          </>
        }
      />
      <PageBody>
        <div className="flex flex-wrap items-end justify-between gap-4">
          <div className="min-w-0">
            <p className="font-heading text-2xl font-semibold break-words">{plan.starts ? range(plan) : t("trips.noDates")}</p>
            <p className="text-muted-foreground">{plan.starts ? when(plan, date) : t("trips.noDatesHint")}</p>
          </div>
          <Link to={`${plan.base}/members`} aria-label={t("nav.members")} className="rounded-lg outline-none focus-visible:ring-3 focus-visible:ring-ring/50">
            <AvatarGroup>
              {plan.people.map((m) => (
                <Face key={m.person.id} person={m.person} className="size-8" />
              ))}
            </AvatarGroup>
          </Link>
        </div>
        {!plan.starts && plan.canEdit && (
          <div className="flex flex-wrap gap-2">
            <Button onClick={() => setAdding("dates")}>
              <CalendarSearch data-icon="inline-start" aria-hidden />
              {t("trips.askDates")}
            </Button>
            <Button asChild variant="outline">
              <Link to={`${plan.base}/settings`}>{t("trips.setDates")}</Link>
            </Button>
          </div>
        )}
        {over && <Recap />}
        <ForYou />
        <div className="grid grid-cols-1 items-start gap-4 lg:grid-cols-[3fr_2fr]">
          <Section
            title={t("nav.todos")}
            actions={
              plan.todos.length > 0 && (
                <Link to={`${plan.base}/to-dos`} className="text-sm text-muted-foreground underline-offset-4 hover:underline">
                  {t("todos.progress", { n: plan.todos.length - left.length, count: plan.todos.length })}
                </Link>
              )
            }
          >
            {plan.todos.length === 0 ? (
              <p className="text-sm text-muted-foreground">{t("todos.emptyHint")}</p>
            ) : left.length === 0 ? (
              <p className="text-sm text-muted-foreground">{t("todos.allDone")}</p>
            ) : (
              <TodoList label={t("nav.todos")} todos={left.slice(0, SHOWN)} />
            )}
            {left.length > SHOWN && (
              <Button asChild variant="outline" className="w-full">
                <Link to={`${plan.base}/to-dos`}>{t("todos.all")}</Link>
              </Button>
            )}
          </Section>
          <div className="space-y-4">
            {!over && <ToBring />}
            <NextHike />
            <Budget onAdd={() => setAdding("expense")} />
            {over && <GoAgain />}
            <Papers canAdd={canAddPaper} onPick={pick} onFile={setPaper} />
            <Section title={t("polls.title")}>
              {plan.polls.length === 0 ? (
                <p className="text-sm text-muted-foreground">{t("polls.empty")}</p>
              ) : (
                <ul aria-label={t("polls.title")} className="divide-y">
                  {plan.polls.map((p) => (
                    <Question key={p.id} poll={p} />
                  ))}
                </ul>
              )}
            </Section>
          </div>
        </div>
      </PageBody>
      <input
        ref={picker}
        type="file"
        hidden
        accept={ACCEPT}
        onChange={(e) => {
          setPaper(e.target.files?.[0]);
          e.target.value = ""; // the same file can be picked again
        }}
      />
      {paper && <PaperSheet file={paper} onClose={() => setPaper(undefined)} />}
      {adding === "expense" && money && <ExpenseSheet money={money} onClose={close} />}
      {adding === "hike" && <HikeSheet day={1} onClose={close} />}
      {adding === "event" && <EventSheet editing={{ day: 1 }} onClose={close} />}
      {adding === "idea" && <EventSheet editing={{ day: 0 }} onClose={close} />}
      {adding === "todo" && <TodoSheet onClose={close} />}
      {(adding === "poll" || adding === "dates") && <Ask dates={adding === "dates"} onClose={close} />}
    </>
  );
}

/** What waits for the person: their to-dos, and the questions they haven't answered. */
function ForYou() {
  const { t } = useTranslation();
  const me = useMe();
  const plan = usePlan();
  const todos = plan.todos.filter((x) => !x.done && x.person === me.id);
  const polls = plan.polls.filter((p) => !p.closed && missing(p, plan.members).some((x) => x.id === me.id));
  if (todos.length + polls.length === 0) return null;
  return (
    <Section title={t("trips.forYou")} className="border-foreground/40">
      <div className="grid grid-cols-1 items-start gap-x-8 gap-y-4 md:grid-cols-2">
        {todos.length > 0 && <TodoList label={t("trips.yourTodos")} todos={todos} />}
        {polls.length > 0 && (
          <ul aria-label={t("trips.yourAnswers")} className="space-y-4">
            {polls.map((p) => (
              <Asked key={p.id} poll={p} />
            ))}
          </ul>
        )}
      </div>
    </Section>
  );
}

function Asked({ poll }: { poll: Poll }) {
  const { t } = useTranslation();
  const { id, base, members } = usePlan();
  const choices = ofChoices(poll);
  const answer = useChange((a: "yes" | "no") => api.answer(id, poll.id, { [poll.options[0].id]: a }));
  return (
    <li className="space-y-2">
      <div>
        <p className="font-medium break-words">{poll.question}</p>
        <p className="text-sm text-muted-foreground">{t(choices ? "polls.pickAll" : "polls.askedBy", { name: nameOf(members, poll.by) ?? t("polls.someone") })}</p>
      </div>
      {choices ? (
        <PickForm poll={poll} />
      ) : poll.dates ? (
        <Button asChild variant="outline" className="w-full">
          <Link to={`${base}/polls/${poll.id}`}>{t("polls.answer")}</Link>
        </Button>
      ) : (
        <div className="grid grid-cols-2 gap-2">
          {(["yes", "no"] as const).map((a) => (
            <Button key={a} variant="outline" disabled={answer.isPending} aria-label={`${t(`polls.${a}`)}: ${poll.question}`} onClick={() => answer.mutate(a)}>
              {t(`polls.${a}`)}
            </Button>
          ))}
        </div>
      )}
    </li>
  );
}

function Question({ poll }: { poll: Poll }) {
  const { t } = useTranslation();
  const { base, people } = usePlan();
  const { range } = useDates();
  const [first] = poll.options;
  const chosen = poll.options.find((o) => o.id === poll.chosen);
  const result = chosen ? chosen.text || range(chosen) : poll.dates || ofChoices(poll) ? t("polls.noneChosen") : t("polls.result", { yes: count(first, "yes", people), no: count(first, "no", people) });
  return (
    <li className="flex items-center justify-between gap-3 py-2.5 first:pt-0 last:pb-0">
      <div className="min-w-0">
        <Link to={`${base}/polls/${poll.id}`} className="block font-medium break-words underline-offset-4 hover:underline">
          {poll.question}
        </Link>
        {poll.closed ? <span className="text-sm text-muted-foreground">{result}</span> : <Waiting people={missing(poll, people)} />}
      </div>
      <Nudge poll={poll} />
    </li>
  );
}

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { ThumbsUp } from "lucide-react";
import { type ReactNode, useId, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useLocation } from "react-router";
import { Button } from "@kipit-labs/kipitidy/button";
import { Checkbox } from "@kipit-labs/kipitidy/checkbox";
import { Loading } from "@kipit-labs/kipitidy/loading";
import { usePageTitle } from "@kipit-labs/kipitidy/page-title";
import { Section } from "@kipit-labs/kipitidy/section";
import { Segmented, SegmentedItem } from "@kipit-labs/kipitidy/segmented";
import { Toggle } from "@kipit-labs/kipitidy/toggle";
import { cn } from "cn";

import { useHikeFacts } from "@/features/hikes/useHikes";
import { ThingRow } from "@/features/packing/ThingRow";
import { Place } from "@/features/plan/EventCard";
import { Choices } from "@/features/polls/Choices";
import { ofChoices } from "@/features/polls/state";
import { Face } from "@/features/trips/parts";
import { type Answer, ApiError, type GuestEvent, type GuestPoll, type GuestThing, type GuestTodo, guestApi, type GuestView } from "@/lib/api";
import { addDays, clock, dayCount } from "@/lib/dates";
import { errorMessage } from "@/lib/errors";
import { useDates, useNow } from "@/lib/useDates";

const key = (token: string) => ["guest", token];

/** A trip as someone without an account sees it: the secret in the address, after the #, is all they have. */
export function GuestPage() {
  const { t } = useTranslation();
  const token = useLocation().hash.slice(1);
  const { data, error, refetch } = useQuery({
    queryKey: key(token),
    queryFn: ({ signal }) => guestApi(token).see(signal),
    refetchInterval: (q) => (q.state.status === "error" ? false : 30_000),
  });
  const [opened, setOpened] = useState(false);
  usePageTitle(data?.trip.name);
  if (error instanceof ApiError && error.code === "guest_link_over")
    return (
      <Centered title={t("guests.over")}>
        <p className="text-muted-foreground">{t("guests.overHint")}</p>
        <Button asChild variant="outline">
          <Link to="/">{t("guests.signIn")}</Link>
        </Button>
      </Centered>
    );
  if (!data)
    return error ? (
      <Centered title={errorMessage(error)}>
        <Button variant="outline" onClick={() => refetch()}>
          {t("common.retry")}
        </Button>
      </Centered>
    ) : (
      <Loading className="min-h-svh items-center" />
    );
  if (!opened && !knows(data.id))
    return (
      <Welcome
        view={data}
        onOpen={() => {
          remember(data.id);
          setOpened(true);
        }}
      />
    );
  return <Trip view={data} token={token} />;
}

const KNOWN = "guest:";

/** Whether this browser was past the welcome of this guest. */
function knows(id: string) {
  try {
    return localStorage.getItem(KNOWN + id) !== null;
  } catch {
    return false; // storage blocked
  }
}

function remember(id: string) {
  try {
    localStorage.setItem(KNOWN + id, "");
  } catch {
    // Storage blocked: welcomed again next time.
  }
}

const Centered = ({ title, children }: { title: string; children: ReactNode }) => (
  <main className="flex min-h-svh flex-col items-center justify-center gap-4 p-6 text-center">
    <img src="/icon.svg" alt="" className="size-14" />
    <h1 className="max-w-md font-heading text-2xl font-semibold break-words">{title}</h1>
    {children}
  </main>
);

function Welcome({ view, onOpen }: { view: GuestView; onOpen: () => void }) {
  const { t } = useTranslation();
  const { range } = useDates();
  const { name, by, trip } = view;
  return (
    <Centered title={t("guests.hello", { name })}>
      <div className="max-w-sm">
        <p className="text-muted-foreground">{by ? t("guests.invitedBy", { name: by }) : t("guests.invited")}</p>
        <p className="text-lg font-medium break-words">{trip.name}</p>
        {trip.starts && <p className="text-muted-foreground">{range(trip)}</p>}
      </div>
      <Button className="min-w-52" onClick={onOpen}>
        {t("guests.open")}
      </Button>
      <p className="max-w-sm text-sm text-muted-foreground">{t("guests.noAccount")}</p>
      <p className="max-w-sm text-sm text-muted-foreground">{t("guests.notYou", { name })}</p>
    </Centered>
  );
}

/** What changing something does: the page then shows it as the server has it. */
function useGuestChange<V>(token: string, change: (v: V) => Promise<unknown>) {
  const client = useQueryClient();
  return useMutation({ mutationFn: change, onSettled: () => client.invalidateQueries({ queryKey: key(token) }) });
}

function Trip({ view, token }: { view: GuestView; token: string }) {
  const { t } = useTranslation();
  const { range, when, day } = useDates();
  const { trip, people, events, todos, packing, polls } = view;
  const { date } = useNow(trip.timeZone);
  const ideas = events.filter((e) => e.day === 0).sort((a, b) => b.votes - a.votes);
  const days = Array.from({ length: dayCount(trip, events) }, (_, i) => i + 1).map((n) => ({
    name: trip.starts ? day(addDays(trip.starts, n - 1), { weekday: "long", day: "numeric", month: "long" }) : t("plan.dayN", { n }),
    events: events.filter((e) => e.day === n),
  }));
  return (
    <>
      <header className="flex items-center gap-2 border-b px-4 py-3">
        <img src="/icon.svg" alt="" className="size-6" />
        <span className="flex-1 font-heading font-semibold">kipitrip</span>
        <span className="truncate text-sm text-muted-foreground">{t("guests.as", { name: view.name })}</span>
      </header>
      <main className="mx-auto w-full max-w-5xl space-y-4 p-4 md:p-6">
        <div>
          <h1 className="font-heading text-2xl font-semibold break-words">{trip.name}</h1>
          <p className="text-muted-foreground">{trip.starts ? `${range(trip)}, ${when(trip, date).toLowerCase()}` : t("trips.noDates")}</p>
        </div>
        <div className="grid grid-cols-1 items-start gap-4 lg:grid-cols-[3fr_2fr]">
          {/* First on a phone, beside the plan on a desktop. */}
          <div className="space-y-4 lg:order-2">
            {todos.length + polls.length > 0 && (
              <Section title={t("trips.forYou")} className="border-foreground/40">
                {todos.length > 0 && (
                  <ul aria-label={t("trips.yourTodos")} className="divide-y">
                    {todos.map((todo) => (
                      <Todo key={todo.id} todo={todo} token={token} late={!todo.done && !!todo.due && todo.due < date} />
                    ))}
                  </ul>
                )}
                {polls.map((poll) => (
                  <Poll key={poll.id} poll={poll} token={token} count={people.length} />
                ))}
              </Section>
            )}
            {packing.length > 0 && (
              <Section title={t("packing.title")}>
                {(["shared", "each"] as const).map((kind) => {
                  const things = packing.filter((x) => x.shared === (kind === "shared"));
                  return (
                    things.length > 0 && (
                      <div key={kind}>
                        <h3 className="font-medium">{t(`packing.${kind}`)}</h3>
                        <ul aria-label={t(`packing.${kind}`)} className="divide-y">
                          {things.map((x) => (
                            <Thing key={x.id} thing={x} token={token} count={people.length} />
                          ))}
                        </ul>
                      </div>
                    )
                  );
                })}
              </Section>
            )}
            {ideas.length > 0 && (
              <Section title={t("plan.ideas")}>
                <ul aria-label={t("plan.ideas")} className="divide-y">
                  {ideas.map((e) => (
                    <li key={e.id} className="flex items-start gap-3 py-2.5 first:pt-0 last:pb-0">
                      <What event={e} />
                      <Want event={e} token={token} count={people.length} />
                    </li>
                  ))}
                </ul>
              </Section>
            )}
            <Section title={t("guests.who")}>
              <ul aria-label={t("guests.who")} className="flex flex-wrap gap-x-4 gap-y-2">
                {people.map((p, i) => (
                  <li key={i} className="flex items-center gap-2 text-sm">
                    <span aria-hidden>
                      <Face person={{ id: p.name, name: p.name, guest: p.guest }} />
                    </span>
                    {p.name}
                  </li>
                ))}
              </ul>
            </Section>
          </div>
          <Section title={t("nav.plan")}>
            {days.map((d) => (
              <section key={d.name} aria-label={d.name} className="space-y-2">
                <h3 className="font-medium">{d.name}</h3>
                {d.events.length === 0 && <p className="text-sm text-muted-foreground">{t("plan.emptyDay")}</p>}
                <ul className="space-y-3">
                  {d.events.map((e) => (
                    <li key={e.id} className="grid grid-cols-[3rem_1fr] gap-2">
                      <span className="text-sm leading-6 text-muted-foreground tabular-nums">{e.starts && clock(e.starts)}</span>
                      <What event={e} />
                    </li>
                  ))}
                </ul>
              </section>
            ))}
          </Section>
        </div>
        <p className="text-sm text-muted-foreground">
          {t("guests.works", { day: day(view.until, { day: "numeric", month: "long" }) })} {t("guests.members")}
        </p>
      </main>
    </>
  );
}

function What({ event }: { event: GuestEvent }) {
  const { t } = useTranslation();
  const facts = useHikeFacts();
  const { hike } = event;
  return (
    <div className="min-w-0 flex-1 space-y-0.5">
      <p className="font-medium break-words">{event.title}</p>
      {event.ends && <p className="text-sm text-muted-foreground">{t("guests.ends", { time: clock(event.ends) })}</p>}
      {hike && <p className="text-sm text-muted-foreground">{t("guests.hike", { length: facts.distance(hike.distanceM), up: facts.up(hike) })}</p>}
      {event.note && <p className="text-sm break-words whitespace-pre-line text-muted-foreground">{event.note}</p>}
      {event.place && <Place place={event.place} />}
    </div>
  );
}

function Want({ event, token, count }: { event: GuestEvent; token: string; count: number }) {
  const { t } = useTranslation();
  const want = useGuestChange(token, (v: boolean) => guestApi(token).want(event.id, v));
  return (
    <div className="flex shrink-0 items-center gap-1.5 text-sm text-muted-foreground">
      <Toggle
        size="sm"
        variant="outline"
        pressed={want.isPending ? want.variables : event.mine}
        disabled={want.isPending}
        onPressedChange={(v) => want.mutate(v)}
        aria-label={t("plan.want", { name: event.title })}
        tooltip={false}
        className="aria-pressed:bg-primary aria-pressed:text-primary-foreground"
      >
        <ThumbsUp />
      </Toggle>
      {t("plan.votes", { n: event.votes, count })}
    </div>
  );
}

function Todo({ todo, token, late }: { todo: GuestTodo; token: string; late: boolean }) {
  const id = useId();
  const { day } = useDates();
  const tick = useGuestChange(token, (v: boolean) => guestApi(token).setDone(todo.id, v));
  const done = tick.isPending ? tick.variables : todo.done;
  return (
    <li className="flex min-h-12 items-center gap-3 py-1.5">
      <Checkbox id={id} checked={done} disabled={tick.isPending} onCheckedChange={(v) => tick.mutate(v === true)} />
      <label htmlFor={id} className={cn("min-w-0 flex-1 break-words", done && "text-muted-foreground line-through")}>
        {todo.text}
      </label>
      {todo.due && (
        <time dateTime={todo.due} className={cn("shrink-0 text-sm text-muted-foreground", late && "font-medium text-destructive")}>
          {day(todo.due, { day: "numeric", month: "short" })}
        </time>
      )}
    </li>
  );
}

function Thing({ thing, token, count }: { thing: GuestThing; token: string; count: number }) {
  const pack = useGuestChange(token, (v: boolean) => guestApi(token).pack(thing.id, v));
  const bring = useGuestChange(token, (v: boolean) => guestApi(token).bring(thing.id, v));
  return <ThingRow thing={thing} count={count} canPack={!thing.shared || thing.mine} pack={pack} bring={bring} />;
}

function Poll({ poll, token, count }: { poll: GuestPoll; token: string; count: number }) {
  const { t } = useTranslation();
  const { range } = useDates();
  const answer = useGuestChange(token, (a: Record<string, Answer>) => guestApi(token).answer(poll.id, a));
  return (
    <div className="space-y-2">
      <div>
        <p className="font-medium break-words">{poll.question}</p>
        <p className="text-sm text-muted-foreground">{t(ofChoices(poll) ? "polls.pickAll" : "polls.askedBy", { name: poll.by || t("polls.someone") })}</p>
      </div>
      {ofChoices(poll) && (
        <Choices label={poll.question} choices={poll.options} count={count} sending={answer.isPending ? answer.variables : undefined} onAnswer={answer.mutate} />
      )}
      {!ofChoices(poll) && poll.options.map((o) => {
        const name = poll.dates ? range(o) : poll.question;
        return (
          <div key={o.id} className="space-y-1.5">
            <p className="flex flex-wrap justify-between gap-x-3 text-sm">
              {poll.dates && <span className="font-medium">{name}</span>}
              <span className="text-muted-foreground">{t(poll.dates ? "guests.saidDates" : "polls.result", { yes: o.yes, maybe: o.maybe, no: o.no })}</span>
            </p>
            <Segmented
              value={(answer.isPending && answer.variables[o.id]) || o.mine}
              onValueChange={(v) => answer.mutate({ [o.id]: v as Answer })}
              aria-label={t("polls.yourAnswer", { name })}
              className="w-full"
            >
              {(poll.dates ? (["yes", "maybe", "no"] as const) : (["yes", "no"] as const)).map((a) => (
                <SegmentedItem key={a} value={a} className="flex-1">
                  {t(`polls.${a}`)}
                </SegmentedItem>
              ))}
            </Segmented>
          </div>
        );
      })}
    </div>
  );
}

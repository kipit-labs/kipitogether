import { useQueries } from "@tanstack/react-query";
import { CalendarDays, Plus } from "lucide-react";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { Link } from "react-router";
import { Button } from "@kipit-labs/kipitidy/button";
import { EmptyState } from "@kipit-labs/kipitidy/empty-state";
import { PageBody } from "@kipit-labs/kipitidy/top-bar";
import { Section } from "@kipit-labs/kipitidy/section";
import { cn } from "cn";

import { OnTheWay, RouteButton } from "@/features/hikes/HikeCard";
import { isHike, routeOf } from "@/features/hikes/useHikes";
import { TopBar } from "@/features/layout/TopBar";
import { ExpenseSheet } from "@/features/money/ExpenseSheet";
import { useMoney } from "@/features/money/useMoney";
import { usePlan } from "@/features/trips/useTrip";
import type { TripEvent } from "@/lib/api";
import { addDays, clock, nowAndNext, phase } from "@/lib/dates";
import { useDates, useNow } from "@/lib/useDates";

import { Place } from "./EventCard";

/** The day of the trip it is there: what is on now, what comes next, and the day whole. Before the trip, its first day. */
export function Today() {
  const { t } = useTranslation();
  const plan = usePlan();
  const { date, time } = useNow(plan.timeZone);
  const { day, when } = useDates();
  const money = useMoney().data;
  const [adding, setAdding] = useState(false);
  const at = phase(plan, date);
  const n = at?.is === "during" ? at.day : 1;
  const events = plan.events.filter((e) => e.day === n);
  // The day's routes are read before they are walked: there may be no signal then.
  useQueries({ queries: events.filter(isHike).map((e) => routeOf(plan.id, e.id)) });
  const { now, next } = at?.is === "during" ? nowAndNext(events, time) : {};
  return (
    <>
      <TopBar crumbs={[{ label: plan.name, link: <Link to={plan.base} /> }, { label: t("nav.today") }]}
        actions={
          money?.canAdd && (
            <Button variant="outline" onClick={() => setAdding(true)}>
              <Plus data-icon="inline-start" aria-hidden />
              {t("money.add")}
            </Button>
          )
        }
      />
      <PageBody>
        {!at || at.is === "after" ? (
          <EmptyState
            icon={CalendarDays}
            title={when(plan, date)}
            description={t(at ? "today.overHint" : "today.noDatesHint")}
            action={
              <Button asChild variant="outline">
                <Link to={at ? `${plan.base}/plan` : plan.base}>{t(at ? "nav.plan" : "nav.overview")}</Link>
              </Button>
            }
          />
        ) : (
          <>
            <div>
              <p className="font-heading text-2xl font-semibold">{day(addDays(plan.starts, n - 1), { weekday: "long", day: "numeric", month: "long" })}</p>
              <p className="text-muted-foreground">{when(plan, date)}</p>
            </div>
            <div className="grid grid-cols-1 items-start gap-4 lg:grid-cols-[3fr_2fr]">
              {(now || next) && (
                <div className="space-y-4">
                  {now && (
                    <Card event={now} label={<span className="font-medium text-success">{t("today.now")}</span>} time={t("today.since", { time: clock(now.starts) })} big />
                  )}
                  {next && <Card event={next} label={t("today.next")} time={clock(next.starts)} />}
                </div>
              )}
              <Section title={t(at.is === "before" ? "today.firstDay" : "today.day")}>
                {events.length === 0 ? <p className="text-sm text-muted-foreground">{t("plan.emptyDay")}</p> : <Timeline events={events} now={now} time={at.is === "during" ? time : ""} />}
              </Section>
            </div>
          </>
        )}
      </PageBody>
      {adding && money && <ExpenseSheet money={money} onClose={() => setAdding(false)} />}
    </>
  );
}

function Card({ event, label, time, big }: { event: TripEvent; label: React.ReactNode; time: string; big?: boolean }) {
  return (
    <section aria-label={event.title} className="space-y-1.5 rounded-xl border bg-card p-4">
      <p className="flex justify-between gap-3 text-sm text-muted-foreground">
        <span>{label}</span>
        <span className="tabular-nums">{time}</span>
      </p>
      <h2 className={cn("font-medium break-words", big && "font-heading text-xl font-semibold")}>{event.title}</h2>
      {event.note && <p className="text-sm whitespace-pre-line text-muted-foreground break-words">{event.note}</p>}
      {event.place && <Place place={event.place} />}
      {isHike(event) && (big ? <OnTheWay event={event} /> : <RouteButton event={event} />)}
    </section>
  );
}

function Timeline({ events, now, time }: { events: TripEvent[]; now?: TripEvent; time: string }) {
  const { t } = useTranslation();
  return (
    <ol>
      {events.map((e, i) => {
        const past = !!e.starts && e.starts <= time && e !== now;
        return (
          <li key={e.id} className="flex gap-3" aria-current={e === now ? "time" : undefined}>
            <span className="w-11 shrink-0 text-right text-sm text-muted-foreground tabular-nums">{e.starts && clock(e.starts)}</span>
            <span aria-hidden className="flex flex-col items-center">
              <span className={cn("mt-1.5 size-2.5 rounded-full border-2 border-muted-foreground", past && "bg-muted-foreground", e === now && "border-success bg-success")} />
              {i < events.length - 1 && <span className="w-px flex-1 bg-border" />}
            </span>
            <span className={cn("min-w-0 flex-1 pb-4", past && "text-muted-foreground")}>
              <span className={cn("block break-words", e === now && "font-medium")}>{e.title}</span>
              {e === now && <span className="block text-sm text-success">{t("today.now")}</span>}
              {e.note && <span className="block truncate text-sm text-muted-foreground">{e.note}</span>}
            </span>
          </li>
        );
      })}
    </ol>
  );
}

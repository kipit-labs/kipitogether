import { useQueryClient } from "@tanstack/react-query";
import { CalendarPlus, Plus } from "lucide-react";
import { type DragEvent, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useSearchParams } from "react-router";
import { Button } from "@kipit-labs/kipitidy/button";
import { PageBody } from "@kipit-labs/kipitidy/top-bar";
import { useIsMobile } from "@kipit-labs/kipitidy/use-mobile";
import { cn } from "cn";

import { HikeButton, HikeSheet } from "@/features/hikes/HikeSheet";
import { RouteSheet } from "@/features/hikes/Route";
import { isHike } from "@/features/hikes/useHikes";
import { TopBar } from "@/features/layout/TopBar";
import { CalendarSheet } from "@/features/me/Calendar";
import { useChange, usePlan } from "@/features/trips/useTrip";
import { api, type Plan as Whole, type TripEvent } from "@/lib/api";
import { dayCount, phase } from "@/lib/dates";
import { useNow } from "@/lib/useDates";

import { EventCard } from "./EventCard";
import { type Editing, EventSheet } from "./EventSheet";
import { useDayName } from "./useDayName";

type Move = { event: TripEvent; day: number; before: string };

/** Puts an event on a day, before another of it or last; shown at once, the server then ordering those with a time. */
function useMove() {
  const { id } = usePlan();
  const client = useQueryClient();
  const move = useChange(({ event, day, before }: Move) => api.editEvent(id, event.id, { ...event, day, before }));
  return (m: Move) => {
    client.setQueryData<Whole>(["trips", id], (plan) => {
      if (!plan) return plan;
      const events = plan.events.filter((e) => e.id !== m.event.id);
      const at = events.findIndex((e) => e.id === m.before);
      events.splice(at < 0 ? events.length : at, 0, { ...m.event, day: m.day });
      return { ...plan, events };
    });
    move.mutate(m);
  };
}

/** The ideas, the most wanted first. */
const ideasOf = (events: TripEvent[]) => events.filter((e) => e.day === 0).sort((a, b) => b.votes.length - a.votes.length);

/** The trip day by day, and the ideas without one yet. Side by side on a desktop, where cards are dragged between them;
 * one day at a time on a phone. */
export function Plan() {
  const { t } = useTranslation();
  const plan = usePlan();
  const phone = useIsMobile();
  const [editing, setEditing] = useState<Editing>();
  const [calendar, setCalendar] = useState(false);
  const [hiking, setHiking] = useState(false);
  const [params, setParams] = useSearchParams();
  const now = phase(plan, useNow(plan.timeZone).date);
  const days = dayCount(plan, plan.events);
  // A hike shared in kipitchat opens here, on its day.
  const shared = plan.events.find((e) => e.id === params.get("hike"));
  const day = Math.min(Math.max(Number(params.get("day")) || shared?.day || (now?.is === "during" ? now.day : 1), 1), days);
  return (
    <>
      <TopBar
        crumbs={[{ label: plan.name, link: <Link to={plan.base} /> }, { label: t("nav.plan") }]}
        actions={
          <>
            <Button variant="outline" size={phone ? "icon" : "default"} aria-label={t("calendar.add")} onClick={() => setCalendar(true)}>
              <CalendarPlus data-icon={phone ? undefined : "inline-start"} aria-hidden />
              {!phone && t("calendar.add")}
            </Button>
            <HikeButton onClick={() => setHiking(true)} />
            {plan.canEdit && (
              <Button onClick={() => setEditing({ day: phone ? day : 1 })}>
                <Plus data-icon="inline-start" aria-hidden />
                {t("plan.event")}
              </Button>
            )}
          </>
        }
      />
      {phone ? (
        <OneDay days={days} day={day} onDay={(n) => setParams({ day: String(n) }, { replace: true })} onEdit={setEditing} />
      ) : (
        <Columns days={days} today={now?.is === "during" ? now.day : 0} onEdit={setEditing} />
      )}
      {editing && <EventSheet editing={editing} onClose={() => setEditing(undefined)} />}
      {hiking && <HikeSheet day={phone ? day : 1} onClose={() => setHiking(false)} />}
      {shared && isHike(shared) && <RouteSheet event={shared} onClose={() => setParams({ day: String(day) }, { replace: true })} />}
      {calendar && <CalendarSheet onClose={() => setCalendar(false)} />}
    </>
  );
}

function OneDay({ days, day, onDay, onEdit }: { days: number; day: number; onDay: (n: number) => void; onEdit: (e: Editing) => void }) {
  const { t } = useTranslation();
  const plan = usePlan();
  const dayName = useDayName();
  const move = useMove();
  const events = plan.events.filter((e) => e.day === day);
  const ideas = ideasOf(plan.events);
  return (
    <PageBody>
      <div role="group" aria-label={t("plan.days")} className="-mx-4 flex gap-2 overflow-x-auto px-4 pb-1">
        {Array.from({ length: days }, (_, i) => i + 1).map((n) => (
          <Button
            key={n}
            variant={n === day ? "default" : "outline"}
            aria-pressed={n === day}
            aria-label={dayName(n)}
            className="h-12 min-w-16 flex-1 flex-col gap-0"
            onClick={() => onDay(n)}
          >
            {plan.starts ? (
              <>
                <span className="text-xs font-normal">{dayName(n, { weekday: "short" })}</span>
                <span>{dayName(n, { day: "numeric" })}</span>
              </>
            ) : (
              dayName(n)
            )}
          </Button>
        ))}
      </div>
      <section aria-label={dayName(day)}>
        {events.length === 0 ? (
          <p className="py-6 text-center text-sm text-muted-foreground">{t("plan.emptyDay")}</p>
        ) : (
          <ul className="space-y-2">
            {events.map((e) => (
              <EventCard key={e.id} event={e} onEdit={() => onEdit(e)} />
            ))}
          </ul>
        )}
      </section>
      <section className="space-y-3">
        <IdeasTitle onEdit={onEdit} />
        {ideas.length === 0 && <p className="text-sm text-muted-foreground">{t("plan.noIdeas")}</p>}
        <ul className="space-y-2">
          {ideas.map((e) => (
            <EventCard
              key={e.id}
              event={e}
              onEdit={() => onEdit(e)}
              action={
                plan.canEdit && (
                  <Button variant="outline" size="sm" onClick={() => move({ event: e, day, before: "" })}>
                    {t("plan.addTo", { day: dayName(day, { weekday: "short" }) })}
                  </Button>
                )
              }
            />
          ))}
        </ul>
      </section>
    </PageBody>
  );
}

function IdeasTitle({ onEdit }: { onEdit: (e: Editing) => void }) {
  const { t } = useTranslation();
  return <ColumnTitle title={t("plan.ideas")} add={t("plan.newIdea")} onAdd={() => onEdit({ day: 0 })} />;
}

function ColumnTitle({ title, add, onAdd }: { title: string; add: string; onAdd: () => void }) {
  const { canEdit } = usePlan();
  return (
    <div className="flex min-h-8 items-center justify-between gap-2">
      <h2 className="font-medium">{title}</h2>
      {canEdit && (
        <Button variant="secondary" size="icon-sm" aria-label={add} onClick={onAdd}>
          <Plus />
        </Button>
      )}
    </div>
  );
}

function Columns({ days, today, onEdit }: { days: number; today: number; onEdit: (e: Editing) => void }) {
  const { t } = useTranslation();
  const plan = usePlan();
  const dayName = useDayName();
  const move = useMove();
  const [dragged, setDragged] = useState<TripEvent>();
  const [over, setOver] = useState("");
  /** Takes the card dragged, as `at` says: onto a day, or before a card of it. */
  const drop = (at: string, day: number, before = "") => ({
    onDragOver: (e: DragEvent) => {
      if (!dragged) return;
      e.preventDefault();
      e.stopPropagation();
      setOver(at);
    },
    onDrop: (e: DragEvent) => {
      e.preventDefault();
      e.stopPropagation();
      setOver("");
      setDragged(undefined);
      if (dragged && before !== dragged.id) move({ event: dragged, day, before });
    },
  });
  const cards = (day: number) =>
    (day ? plan.events.filter((e) => e.day === day) : ideasOf(plan.events)).map((e) => (
        <EventCard
          key={e.id}
          event={e}
          onEdit={() => onEdit(e)}
          draggable={plan.canEdit}
          onDragStart={(d) => {
            d.dataTransfer.effectAllowed = "move";
            d.dataTransfer.setData("text/plain", e.title); // Firefox drags nothing without data
            setDragged(e);
          }}
          onDragEnd={() => (setDragged(undefined), setOver(""))}
          {...(day > 0 && drop(e.id, day, e.id))} // ideas are in the order they are wanted
          className={cn(plan.canEdit && "cursor-grab", dragged?.id === e.id && "opacity-50", over === e.id && dragged?.id !== e.id && "border-t-primary shadow-[0_-2px_0] shadow-primary")}
        />
      ));
  return (
    <PageBody className="max-w-none">
      {plan.canEdit && <p className="text-sm text-muted-foreground">{t("plan.dragHint")}</p>}
      <div className="-m-1 flex items-stretch gap-3 overflow-x-auto p-1">
        {Array.from({ length: days }, (_, i) => i + 1).map((n) => (
          <section
            key={n}
            aria-label={dayName(n)}
            {...drop(`day ${n}`, n)}
            className={cn("min-h-96 min-w-48 flex-1 space-y-3 rounded-xl border p-3", n === today && "border-foreground/50", over === `day ${n}` && "bg-muted")}
          >
            <ColumnTitle title={dayName(n)} add={t("plan.addOn", { day: dayName(n) })} onAdd={() => onEdit({ day: n })} />
            <ul className="space-y-2">{cards(n)}</ul>
          </section>
        ))}
        {/* In sight however many days there are, to drag from. */}
        <section aria-label={t("plan.ideas")} {...drop("ideas", 0)} className={cn("sticky right-0 w-52 shrink-0 space-y-3 rounded-xl border bg-muted p-3", over === "ideas" && "border-foreground/50")}>
          <IdeasTitle onEdit={onEdit} />
          <ul className="space-y-2">{cards(0)}</ul>
          {cards(0).length === 0 && <p className="text-sm text-muted-foreground">{t("plan.noIdeas")}</p>}
        </section>
      </div>
    </PageBody>
  );
}

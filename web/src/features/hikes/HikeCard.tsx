import { Route as RouteIcon } from "lucide-react";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { Button } from "@kipit-labs/kipitidy/button";
import { Section } from "@kipit-labs/kipitidy/section";

import { useDayName } from "@/features/plan/useDayName";
import { usePlan } from "@/features/trips/useTrip";
import type { HikeEvent } from "@/lib/api";
import { clock, phase } from "@/lib/dates";
import { useNow } from "@/lib/useDates";

import { Profile } from "./Drawing";
import { Fact, GpxButton, HikeMap, RouteSheet } from "./Route";
import { isHike, useHikeFacts } from "./useHikes";
import { backAt, darkAt, dateOf, nextHike, timeOf } from "./walk";

/** Opens an event's route. */
export function RouteButton({ event, full }: { event: HikeEvent; full?: boolean }) {
  const { t } = useTranslation();
  const [open, setOpen] = useState(false);
  return (
    <>
      <Button variant="outline" size={full ? "default" : "sm"} aria-label={full ? undefined : t("hikes.routeOf", { name: event.title })} onClick={() => setOpen(true)}>
        <RouteIcon data-icon="inline-start" aria-hidden />
        {t(full ? "hikes.see" : "hikes.route")}
      </Button>
      {open && <RouteSheet event={event} onClose={() => setOpen(false)} />}
    </>
  );
}

/** What a card of the plan says of its hike. */
export function HikeLines({ event }: { event: HikeEvent }) {
  const facts = useHikeFacts();
  return (
    <div className="space-y-2">
      <p className="text-sm text-muted-foreground">{facts.line(event.hike)}</p>
      <Profile hike={event.hike} className="h-10" />
      <RouteButton event={event} />
    </div>
  );
}

/** The trip's next hike, on its page. */
export function NextHike() {
  const { t } = useTranslation();
  const plan = usePlan();
  const dayName = useDayName();
  const at = phase(plan, useNow(plan.timeZone).date);
  const event = at?.is === "after" ? undefined : nextHike(plan.events, at?.is === "during" ? at.day : 1);
  const facts = useHikeFacts();
  if (!event || !isHike(event)) return null;
  const title = plan.starts ? t("hikes.on", { day: dayName(event.day, { weekday: "long" }) }) : t("hikes.hike");
  return (
    <Section role="region" aria-label={title} title={title}>
      <Profile hike={event.hike} className="h-20" />
      <div>
        <p className="font-medium break-words">{event.title}</p>
        <p className="text-sm text-muted-foreground">{[[event.starts, event.ends].filter(Boolean).map(clock).join(" – "), facts.line(event.hike)].filter(Boolean).join(", ")}</p>
      </div>
      <RouteButton event={event} />
    </Section>
  );
}

/** The hike people are on. */
export function OnTheWay({ event }: { event: HikeEvent }) {
  const { t } = useTranslation();
  const plan = usePlan();
  const facts = useHikeFacts();
  const dark = darkAt(event.hike.near, dateOf(plan, event.day), plan.timeZone);
  const back = event.ends || timeOf(backAt(event.hike, event.starts));
  return (
    <div className="space-y-3">
      <p className="text-muted-foreground">{facts.line(event.hike)}</p>
      <HikeMap event={event} still className="h-44" />
      <dl className="grid grid-cols-2 gap-3">
        <Fact label={t("hikes.backAbout")}>{clock(back)}</Fact>
        {dark !== undefined && <Fact label={t("hikes.darkAt")}>{clock(timeOf(dark))}</Fact>}
      </dl>
      <div className="flex flex-wrap gap-2">
        <RouteButton event={event} full />
        <GpxButton event={event} />
      </div>
    </div>
  );
}

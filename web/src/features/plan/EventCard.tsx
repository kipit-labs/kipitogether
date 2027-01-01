import { MapPin, Pencil, ThumbsUp } from "lucide-react";
import type { ComponentProps, ReactNode } from "react";
import { useTranslation } from "react-i18next";
import { Button } from "@kipit-labs/kipitidy/button";
import { Toggle } from "@kipit-labs/kipitidy/toggle";
import { cn } from "cn";

import { HikeLines } from "@/features/hikes/HikeCard";
import { isHike } from "@/features/hikes/useHikes";
import { PaperLink } from "@/features/papers/Papers";
import { usePapers } from "@/features/papers/usePapers";
import { useChange, usePlan } from "@/features/trips/useTrip";
import { api, type TripEvent } from "@/lib/api";
import { useMe } from "@/lib/auth";
import { clock } from "@/lib/dates";

/** Where an event is, on a map. */
export const Place = ({ place }: { place: string }) => (
  <a
    href={`https://www.openstreetmap.org/search?${new URLSearchParams({ query: place })}`}
    target="_blank"
    rel="noreferrer"
    className="inline-flex max-w-full items-center gap-1 text-sm text-muted-foreground underline-offset-4 hover:text-foreground hover:underline"
  >
    <MapPin className="size-3.5 shrink-0" aria-hidden />
    <span className="truncate">{place}</span>
  </a>
);

/** An event of the plan, or an idea with how many want it; an editor's has a pencil, and action beside it. */
export function EventCard({ event, onEdit, action, className, ...props }: ComponentProps<"li"> & { event: TripEvent; onEdit: () => void; action?: ReactNode }) {
  const { t } = useTranslation();
  const { canEdit } = usePlan();
  const papers = usePapers().data;
  return (
    <li {...props} className={cn("rounded-lg border bg-card p-3", className)}>
      <div className="flex items-start gap-2">
        <div className="min-w-0 flex-1 space-y-0.5">
          {event.starts && event.day > 0 && <p className="text-sm text-muted-foreground tabular-nums">{[event.starts, event.ends].filter(Boolean).map(clock).join(" – ")}</p>}
          <p className="font-medium break-words">{event.title}</p>
          {event.note && <p className="text-sm whitespace-pre-line text-muted-foreground break-words">{event.note}</p>}
          {event.place && <Place place={event.place} />}
          {isHike(event) && <HikeLines event={event} />}
          {event.paper && papers && (
            <div>
              <PaperLink url={papers.url} id={event.paper} label={t("papers.ticket")} />
            </div>
          )}
          {event.day === 0 && <Want event={event} />}
        </div>
        {action}
        {canEdit && (
          <Button variant="ghost" size="icon-sm" className="-mt-1 -mr-1 text-muted-foreground" aria-label={t("common.edit", { name: event.title })} onClick={onEdit}>
            <Pencil />
          </Button>
        )}
      </div>
    </li>
  );
}

function Want({ event }: { event: TripEvent }) {
  const { t } = useTranslation();
  const me = useMe();
  const { id, members } = usePlan();
  const want = useChange((v: boolean) => api.wantEvent(id, event.id, v));
  const wanted = want.isPending ? want.variables : event.votes.includes(me.id);
  return (
    <div className="flex items-center gap-1.5 pt-1 text-sm text-muted-foreground">
      <Toggle
        size="sm"
        variant="outline"
        pressed={wanted}
        disabled={want.isPending}
        onPressedChange={(v) => want.mutate(v)}
        aria-label={t("plan.want", { name: event.title })}
        tooltip={false}
        className="aria-pressed:bg-primary aria-pressed:text-primary-foreground"
      >
        <ThumbsUp />
      </Toggle>
      {t("plan.votes", { n: event.votes.length, count: members.length })}
    </div>
  );
}

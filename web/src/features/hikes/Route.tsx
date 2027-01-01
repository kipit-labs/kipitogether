import { useQuery } from "@tanstack/react-query";
import { Download, ExternalLink, Trash2 } from "lucide-react";
import { Component, lazy, type ReactNode, Suspense } from "react";
import { useTranslation } from "react-i18next";
import { Button } from "@kipit-labs/kipitidy/button";
import { ConfirmDialog } from "@kipit-labs/kipitidy/confirm-dialog";
import { ResponsiveSheet, ResponsiveSheetContent, ResponsiveSheetDescription, ResponsiveSheetHeader, ResponsiveSheetTitle } from "@kipit-labs/kipitidy/responsive-sheet";
import { cn } from "cn";

import { useDayName } from "@/features/plan/useDayName";
import { nameOf } from "@/features/trips/names";
import { useChange, usePlan } from "@/features/trips/useTrip";
import { api, type HikeEvent } from "@/lib/api";
import { useMe } from "@/lib/auth";
import { clock } from "@/lib/dates";

import { Outline, Profile } from "./Drawing";
import type { Pins } from "./RouteMap";
import { routeOf, useHikeFacts } from "./useHikes";

const RouteMap = lazy(() => import("./RouteMap"));

/** Shows nothing for what can't load: the map's code, without signal. */
class OrNothing extends Component<{ children: ReactNode }, { failed: boolean }> {
  state = { failed: false };
  static getDerivedStateFromError = () => ({ failed: true });
  render = () => (this.state.failed ? null : this.props.children);
}

/** Where a hike goes, for everyone in the trip; still is a picture, which a finger scrolls past. */
export function HikeMap({ event, still, className }: { event: HikeEvent; still?: boolean; className?: string }) {
  const { id } = usePlan();
  return <TrackMap name={event.title} track={useQuery(routeOf(id, event.id)).data?.track} still={still} className={className} />;
}

/** A track on a map, with what pins mark along it. */
export function TrackMap({ name, track, still, className, ...pins }: { name: string; track?: number[][][]; still?: boolean; className?: string } & Pins) {
  const { t } = useTranslation();
  return (
    <div role={still ? "img" : "region"} aria-label={t("hikes.map", { name })} data-vaul-no-drag className={cn("relative overflow-hidden rounded-lg border bg-muted", className)}>
      {track && (
        <>
          <Outline track={track} />
          <OrNothing>
            <Suspense>
              <RouteMap track={track} still={still} {...pins} />
            </Suspense>
          </OrNothing>
        </>
      )}
    </div>
  );
}

/** Puts the route in a file for a watch or a phone's map. */
export function GpxButton({ event }: { event: HikeEvent }) {
  const { id } = usePlan();
  return (
    <Button asChild variant="outline">
      <a href={`/api/trips/${id}/events/${event.id}/hike.gpx`} download>
        <Download data-icon="inline-start" aria-hidden />
        GPX
      </a>
    </Button>
  );
}

/** A hike of the plan: its map, its heights, and what it is. */
export function RouteSheet({ event, onClose }: { event: HikeEvent; onClose: () => void }) {
  const { t } = useTranslation();
  const me = useMe();
  const plan = usePlan();
  const dayName = useDayName();
  const facts = useHikeFacts();
  const hike = useQuery(routeOf(plan.id, event.id)).data ?? event.hike;
  const remove = useChange(() => api.deleteEvent(plan.id, event.id), onClose);
  const mine = hike.owner === me.id;
  const highest = facts.highest(hike);
  const when = [event.day ? dayName(event.day) : t("plan.ideas"), [event.starts, event.ends].filter(Boolean).map(clock).join(" – ")].filter(Boolean).join(", ");
  return (
    <ResponsiveSheet open onOpenChange={(open) => !open && onClose()}>
      <ResponsiveSheetContent closeLabel={t("common.close")}>
        <ResponsiveSheetHeader>
          <ResponsiveSheetTitle>{event.title}</ResponsiveSheetTitle>
          <ResponsiveSheetDescription>{when}</ResponsiveSheetDescription>
        </ResponsiveSheetHeader>
        <div className="space-y-4 px-4 pb-6">
          <HikeMap event={event} className="h-64" />
          <Profile hike={hike} className="h-16" />
          <dl className="grid grid-cols-2 gap-3 sm:grid-cols-4">
            <Fact label={t("hikes.distance")}>{facts.length(hike)}</Fact>
            {hike.profile && <Fact label={t("hikes.up")}>{facts.up(hike)}</Fact>}
            <Fact label={t("hikes.walking")}>{facts.walk(hike)}</Fact>
            {highest && <Fact label={t("hikes.highest")}>{highest}</Fact>}
          </dl>
          <p className="text-sm text-muted-foreground">{t(mine ? "hikes.yours" : "hikes.theirs", { name: nameOf(plan.members, hike.owner ?? "") ?? t("polls.someone") })}</p>
          <div className="flex flex-wrap gap-2">
            {mine && (
              <Button asChild variant="outline">
                <a href={hike.url} target="_blank" rel="noreferrer">
                  <ExternalLink data-icon="inline-start" aria-hidden />
                  {t("hikes.open")}
                </a>
              </Button>
            )}
            <GpxButton event={event} />
            {plan.canEdit && (
              <ConfirmDialog
                trigger={
                  <Button variant="outline" loading={remove.isPending}>
                    <Trash2 data-icon="inline-start" aria-hidden />
                    {t("hikes.remove")}
                  </Button>
                }
                title={t("hikes.removeTitle", { name: event.title })}
                description={t("hikes.removeHint")}
                confirmLabel={t("hikes.remove")}
                cancelLabel={t("common.cancel")}
                onConfirm={() => remove.mutate()}
              />
            )}
          </div>
        </div>
      </ResponsiveSheetContent>
    </ResponsiveSheet>
  );
}

export const Fact = ({ label, children }: { label: string; children: ReactNode }) => (
  <div className="flex flex-col">
    <dt className="text-sm text-muted-foreground">{label}</dt>
    <dd className="-order-1 font-medium tabular-nums">{children}</dd>
  </div>
);

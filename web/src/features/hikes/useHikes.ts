import { queryOptions, useQuery } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";

import { usePlan } from "@/features/trips/useTrip";
import { ApiError, api, type Hike, type HikeEvent, type TripEvent } from "@/lib/api";
import { kept } from "@/lib/kept";

import { walkMinutes } from "./walk";

/** The person's own planned hikes, null without a kipitrek they may use. */
export function usePlannedHikes() {
  const { id, canEdit } = usePlan();
  return useQuery({ queryKey: ["hikes", id], queryFn: ({ signal }) => api.hikes(id, signal), staleTime: 60_000, retry: false, enabled: canEdit });
}

export const isHike = (e: TripEvent): e is HikeEvent => !!e.hike;

/** Whether to offer a hike: there is a kipitrek, or one that isn't answering, which the sheet then says. */
export function useCanAddHike() {
  const { canEdit } = usePlan();
  const { data, error } = usePlannedHikes();
  return canEdit && (!!data || (error instanceof ApiError && ["app_away", "kipitid_session_over"].includes(error.code ?? "")));
}

/** An event's route, kept on the device to walk without signal. */
export const routeOf = (trip: string, event: string) =>
  queryOptions({
    queryKey: ["hikes", trip, event],
    queryFn: () => kept(`trip:${trip}:hike:${event}`, (signal) => api.hike(trip, event, signal)),
    staleTime: 60_000,
    retry: false,
  });

/** What a hike is, in words: "14.2 km", "1,050 m", "6 h 15". */
export function useHikeFacts() {
  const { t, i18n } = useTranslation();
  const n = (value: number, digits = 0) => value.toLocaleString(i18n.language === "fr" ? "fr-FR" : "en-GB", { maximumFractionDigits: digits });
  const distance = (meters: number) => `${n(meters / 1000, 1)} km`;
  const length = (h: Hike) => distance(h.distanceM);
  const up = (h: Pick<Hike, "elevationGainM">) => `${n(h.elevationGainM)} m`;
  const walk = (h: Hike) => {
    const total = walkMinutes(h);
    return total < 60 ? `${total} min` : `${Math.floor(total / 60)} h${total % 60 ? ` ${String(total % 60).padStart(2, "0")}` : ""}`;
  };
  return {
    distance,
    length,
    up,
    walk,
    highest: (h: Hike) => (h.maxEleM === undefined ? undefined : `${n(h.maxEleM)} m`),
    /** All in one line. */
    line: (h: Hike) => t(h.profile ? "hikes.facts" : "hikes.factsFlat", { length: length(h), up: up(h), walk: walk(h) }),
  };
}

import { useQuery } from "@tanstack/react-query";

import { usePlan } from "@/features/trips/useTrip";
import { api, type Photo, type Walk } from "@/lib/api";
import { whereItIs } from "@/lib/dates";

/** The hikes shown to the trip, without their tracks. */
export function useWalks() {
  const { id } = usePlan();
  return useQuery({ queryKey: ["walks", id], queryFn: ({ signal }) => api.walks(id, signal), staleTime: 60_000 });
}

/** One of them, with its track. */
export function useWalk(walk: string) {
  const { id } = usePlan();
  return useQuery({ queryKey: ["walks", id, walk], queryFn: ({ signal }) => api.walk(id, walk, signal), staleTime: Infinity });
}

/** The hikes the person recorded during the trip that they may show it. */
export function useMyWalks() {
  const { id, canEdit, starts } = usePlan();
  return useQuery({ queryKey: ["walks", id, "mine"], queryFn: ({ signal }) => api.myWalks(id, signal), staleTime: 60_000, retry: false, enabled: canEdit && !!starts });
}

const wall = (time: string) => Date.parse(`${time}Z`) / 1000;

/** When a walk started, on the clock on the wall where the trip is: 2027-06-12T09:00:07. */
function startOf(walk: Walk, timeZone: string) {
  const { date, time } = whereItIs(timeZone, new Date(walk.startedAt));
  return `${date}T${time}:${walk.startedAt.slice(17, 19)}`; // zones are whole minutes apart
}

/** The day a walk was on, where the trip is. */
export const dayOf = (walk: Walk, timeZone: string) => startOf(walk, timeZone).slice(0, 10);

/** How many seconds into a walk a clock said takenAt, undefined when that isn't during it. */
export function secondsInto(takenAt: string, walk: Walk, timeZone: string) {
  const s = takenAt ? wall(takenAt) - wall(startOf(walk, timeZone)) : -1;
  return s >= 0 && s <= walk.durationS ? s : undefined;
}

/** Where the walker was after some seconds, as [lon, lat, meters from the start]: between two points, on the line. */
export function placeAt(track: NonNullable<Walk["track"]>, seconds: number): [number, number, number] {
  const points = track.flat();
  const i = points.findIndex((p) => p[2] >= seconds);
  const b = points[i < 0 ? points.length - 1 : i];
  const a = i > 0 ? points[i - 1] : b;
  const part = b[2] > a[2] && i >= 0 ? (seconds - a[2]) / (b[2] - a[2]) : 1;
  const mix = (k: 0 | 1 | 3) => a[k] + (b[k] - a[k]) * part;
  return [mix(0), mix(1), mix(3)];
}

export type Placed = { photo: Photo; at: [number, number, number] };

/** The photos taken during a walk, as they were, each where its time says the walker was. */
export const placed = (photos: Photo[], walk: Walk, timeZone: string): Placed[] =>
  photos
    .toSorted((a, b) => a.takenAt.localeCompare(b.takenAt))
    .flatMap((photo) => {
      const s = secondsInto(photo.takenAt, walk, timeZone);
      return s === undefined || !walk.track ? [] : [{ photo, at: placeAt(walk.track, s) }];
    });

/** A clock's time moved by some minutes: 2027-06-12T12:48:00. */
export const moved = (takenAt: string, minutes: number) => new Date((wall(takenAt) + minutes * 60) * 1000).toISOString().slice(0, 19);

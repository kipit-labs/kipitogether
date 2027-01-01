import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useLocation, useOutletContext } from "react-router";

import { api, type Person, type Plan, type Role } from "@/lib/api";
import { forget, forgetUnder, kept } from "@/lib/kept";

const LAST = "trip";

/** The person's trips. Those left or deleted are no longer kept on this device. */
export const useTrips = () =>
  useQuery({
    queryKey: ["trips"],
    queryFn: async () => {
      const trips = await kept("trips", api.trips);
      forget("auth", "trips", ...trips.map((t) => `trip:${t.id}`));
      return trips;
    },
  });

/** A trip whole, read again while it is on screen: the others change it too. A hike taken out of it isn't kept either. */
export const useTripPlan = (id: string) =>
  useQuery({
    queryKey: ["trips", id],
    queryFn: async () => {
      const plan = await kept(`trip:${id}`, (signal) => api.trip(id, signal));
      forgetUnder(`trip:${id}:hike`, ...plan.events.filter((e) => e.hike).map((e) => `trip:${id}:hike:${e.id}`));
      return plan;
    },
    refetchInterval: 30_000,
  });

/** What changing something of a trip does: the pages then show it as the server has it. A refusal too: someone may have
 * changed it meanwhile. */
export function useChange<V = void, R = unknown>(change: (v: V) => Promise<R>, onSuccess?: (made: R) => unknown) {
  const client = useQueryClient();
  return useMutation({ mutationFn: change, onSuccess, onSettled: () => client.invalidateQueries({ queryKey: ["trips"] }) });
}

/** The trip a page is of, and what the person may do there. people are its members, then its guests. */
export type PlanContext = Plan & { people: { person: Person }[]; base: string; canEdit: boolean; owns: boolean };

export function contextOf(plan: Plan): PlanContext {
  const { guests = [], packing = [] } = plan; // one kept on this device before there were any
  const people = [...plan.members, ...guests.map(({ id, name }) => ({ person: { id, name, guest: true } }))];
  return { ...plan, guests, packing, people, base: `/trips/${plan.id}`, canEdit: can(plan.role), owns: plan.role === "owner" };
}

const can = (role: Role) => role !== "viewer";

/** The trip of the page, on the pages under TripPage. */
export const usePlan = () => useOutletContext<PlanContext>();

export function rememberTrip(id: string) {
  try {
    localStorage.setItem(LAST, id);
  } catch {
    // Storage blocked.
  }
}

/** The trip the nav is about: the page's, else the last opened, else the next one. */
export function useCurrentTrip() {
  const trips = useTrips().data;
  const { pathname } = useLocation();
  let last: string | null = null;
  try {
    last = localStorage.getItem(LAST);
  } catch {
    // Storage blocked.
  }
  const id = pathname.match(/^\/trips\/(\w+)/)?.[1];
  return trips?.find((t) => t.id === id) ?? trips?.find((t) => t.id === last) ?? trips?.[0];
}

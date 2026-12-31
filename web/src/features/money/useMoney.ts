import { useQuery } from "@tanstack/react-query";

import { usePlan } from "@/features/trips/useTrip";
import { api } from "@/lib/api";

/** The trip's money, null when there is none to show. Under the trip's key, so a change of the trip reads it again. */
export function useMoney() {
  const { id } = usePlan();
  return useQuery({ queryKey: ["trips", id, "money"], queryFn: ({ signal }) => api.money(id, signal), refetchInterval: 60_000, retry: false });
}

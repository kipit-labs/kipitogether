import { useQuery } from "@tanstack/react-query";

import { usePlan } from "@/features/trips/useTrip";
import { api } from "@/lib/api";

/** What kipitdocs takes as a ticket. */
export const ACCEPT = "application/pdf,image/jpeg,image/png";
export const MAX_BYTES = 50 * 2 ** 20;

/** The trip's papers, null when there are none to show. Under the trip's key, so a change of the trip reads them again. */
export function usePapers() {
  const { id } = usePlan();
  return useQuery({ queryKey: ["trips", id, "papers"], queryFn: ({ signal }) => api.papers(id, signal), staleTime: 60_000, retry: false });
}

import { useQuery, type QueryClient } from "@tanstack/react-query";

import { api, type Photo, type Photos } from "@/lib/api";

/** What kipitdocs takes as a photo; an iPhone gives its own as JPEG when asked for that. */
export const ACCEPT = "image/jpeg,image/png";

const key = (trip?: string) => ["photos", trip];

/** A trip's photos, null when there are none to show: no kipitdocs, or none the person may use. */
export const usePhotos = (trip?: string) =>
  useQuery({ queryKey: key(trip), queryFn: ({ signal }) => api.photos(trip!, signal), enabled: !!trip, staleTime: 60_000, retry: false });

/** Puts a photo just added, or as it is now, in what is on screen: a long album isn't read again for one. */
export const putPhoto = (queries: QueryClient, trip: string, photo: Photo) =>
  queries.setQueryData<Photos | null>(key(trip), (all) => all && { ...all, photos: [...all.photos.filter((p) => p.id !== photo.id), photo] });

export const dropPhoto = (queries: QueryClient, trip: string, id: string) =>
  queries.setQueryData<Photos | null>(key(trip), (all) => all && { ...all, photos: all.photos.filter((p) => p.id !== id) });

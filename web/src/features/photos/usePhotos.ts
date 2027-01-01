import { useQuery, type QueryClient } from "@tanstack/react-query";

import { api, type Photo, type Photos } from "@/lib/api";

const PHOTOS = ["image/jpeg", "image/png"];
/** An iPhone's own format, which kipitdocs makes a JPEG of. */
const HEIC = ["image/heic", "image/heif", ".heic", ".heif"];

/** Whether kipitdocs takes it as a photo; by its name too, as not every system knows what a HEIC is. */
export const isPhoto = ({ type, name }: File) => [...PHOTOS, ...HEIC].some((p) => type === p || (p.startsWith(".") && name.toLowerCase().endsWith(p)));

/** An iPhone, or an iPad, which says it is a Mac: asked for JPEG, it makes its photos that by itself. */
const makesJpeg = /iPhone|iPad|Macintosh/.test(navigator.userAgent) && navigator.maxTouchPoints > 1;

/** What to offer as photos when picking some. */
export const ACCEPT = (makesJpeg ? PHOTOS : [...PHOTOS, ...HEIC]).join();

/** And as a video, when it keeps them: as a phone films it, never converted. */
export const VIDEOS = "video/mp4,video/quicktime";

const key = (trip?: string) => ["photos", trip];

/** A trip's photos, null when there are none to show: no kipitdocs, or none the person may use. */
export const usePhotos = (trip?: string) =>
  useQuery({ queryKey: key(trip), queryFn: ({ signal }) => api.photos(trip!, signal), enabled: !!trip, staleTime: 60_000, retry: false });

/** Puts a photo just added, or as it is now, in what is on screen: a long album isn't read again for one. */
export const putPhoto = (queries: QueryClient, trip: string, photo: Photo) =>
  queries.setQueryData<Photos | null>(key(trip), (all) => all && { ...all, photos: [...all.photos.filter((p) => p.id !== photo.id), photo], uploads: without(all.uploads, photo.id) });

/** A video whole keeps the id it had on its way. */
const without = (uploads: Photos["uploads"], id: string) => uploads && uploads.filter((u) => u.id !== id);

export const dropUpload = (queries: QueryClient, trip: string, id: string) =>
  queries.setQueryData<Photos | null>(key(trip), (all) => all && { ...all, uploads: without(all.uploads, id) });

export const dropPhoto = (queries: QueryClient, trip: string, id: string) =>
  queries.setQueryData<Photos | null>(key(trip), (all) => all && { ...all, photos: all.photos.filter((p) => p.id !== id) });

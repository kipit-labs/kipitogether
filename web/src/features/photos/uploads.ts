import { useSyncExternalStore } from "react";

import { ApiError, api, type Photo } from "@/lib/api";

import { pictureOf } from "./picture";
import { ACCEPT, VIDEOS } from "./usePhotos";

// The photos and videos being added, apart from the page: they go on while the person looks at another one.

const MAX_BYTES = 50 * 2 ** 20;
const MAX_VIDEO_BYTES = 2 * 2 ** 30;
/** A piece of a video: what a lost signal may lose. Small enough for any proxy, and for a slow connection to end it. */
const PIECE = 8 * 2 ** 20;
/** How long until a lost signal is tried again: twice as long each time, up to the last. */
const AGAIN_MS = [1000, 30_000];

export type Upload = {
  key: string;
  trip: string;
  file: File;
  /** lost is a video whose signal went: it goes on by itself. */
  state: "waiting" | "sending" | "lost" | "paused" | "failed" | "done";
  video: boolean;
  /** Of a video: its id and how many of its bytes are safe, once it started. */
  id?: string;
  sent: number;
  /** Whether its picture was sent, or there is none. */
  pictured?: boolean;
  /** What it became, once done. */
  photo?: Photo;
  error?: unknown;
  onAdded: (photo: Photo) => void;
};

let uploads: Upload[] = [];
let made = 0;
let going = false;
/** Ends the request, or the wait, of the video being sent. */
let stop = new AbortController();
const listeners = new Set<() => void>();

function set(next: Upload[]) {
  uploads = next;
  for (const changed of listeners) changed();
}
const change = (key: string, to: Partial<Upload>) => set(uploads.map((u) => (u.key === key ? { ...u, ...to } : u)));
const stateOf = (key: string) => uploads.find((u) => u.key === key)?.state;

/** Every upload, the trip's or another's. */
export const useUploads = () =>
  useSyncExternalStore(
    (changed) => {
      listeners.add(changed);
      return () => listeners.delete(changed);
    },
    () => uploads,
  );

/** Whether it hasn't ended, well or not. */
export const pending = (u: Upload) => u.state !== "done" && u.state !== "failed";

/** Closing the page would lose those not sent yet: the browser asks first. */
const stay = (e: BeforeUnloadEvent) => e.preventDefault();

/** Sends those waiting one after the other, photos first: one that fails doesn't stop the rest. */
async function send() {
  if (going) return;
  going = true;
  window.addEventListener("beforeunload", stay);
  const waiting = () => uploads.filter((u) => u.state === "waiting");
  for (let next; (next = waiting().find((u) => !u.video) ?? waiting()[0]); ) {
    change(next.key, { state: "sending", error: undefined });
    try {
      const photo = await (next.video ? sendVideo(next) : sendPhoto(next));
      if (!photo) continue; // paused, or after a photo
      next.onAdded(photo);
      change(next.key, { state: "done", photo });
    } catch (error) {
      change(next.key, { state: "failed", error });
    }
  }
  window.removeEventListener("beforeunload", stay);
  going = false;
}

function sendPhoto({ trip, file }: Upload) {
  if (file.size > MAX_BYTES || !ACCEPT.split(",").includes(file.type)) throw new ApiError(400, "not a photo", "photo_refused");
  return api.addPhoto(trip, file);
}

/** Sends a video from where it is, piece by piece: nothing when it was paused, or left for a photo added since. */
async function sendVideo({ key, trip, file, pictured }: Upload): Promise<Photo | undefined> {
  if (file.size > MAX_VIDEO_BYTES) throw new ApiError(400, "too large", "video_refused");
  stop = new AbortController();
  const { signal } = stop;
  const { id, sent } = await still(key, signal, () => api.startVideo(trip, file)) ?? {};
  if (id === undefined || sent === undefined) return;
  change(key, { id, sent });
  // Drawn while the pieces go, as it may take a while; kipitdocs wants it before the last one.
  let drawn = pictured ? undefined : pictureOf(file);
  for (let at = sent; stateOf(key) === "sending"; ) {
    if (drawn && at + PIECE >= file.size) {
      const picture = await drawn;
      drawn = undefined;
      if (picture) await still(key, signal, () => api.pictureVideo(trip, id, picture).catch(unlessLost));
      if (signal.aborted) return;
      change(key, { pictured: true });
    }
    const got = await still(key, signal, () => api.sendVideo(trip, id, at, file.slice(at, at + PIECE), signal));
    if (got?.photo) return got.photo;
    if (!got) return;
    at = got.sent;
    change(key, { sent: at });
    if (stateOf(key) === "sending" && uploads.some((u) => u.state === "waiting" && !u.video)) change(key, { state: "waiting" });
  }
}

/** Whether it may work in a moment: no signal, or the app behind isn't answering. */
const isLost = (error: unknown) => !(error instanceof ApiError) || (error.status >= 502 && error.status <= 599);

/** A video goes without its picture, when it is that which is refused. */
function unlessLost(error: unknown) {
  if (isLost(error)) throw error;
}

/** What ask answers, asked again for as long as the signal is lost; undefined once the video is paused. */
async function still<T>(key: string, signal: AbortSignal, ask: () => Promise<T>): Promise<T | undefined> {
  for (let wait = AGAIN_MS[0]; !signal.aborted; wait = Math.min(wait * 2, AGAIN_MS[1])) {
    try {
      const got = await ask();
      if (!signal.aborted) change(key, { state: "sending" });
      return got;
    } catch (error) {
      if (signal.aborted) return;
      if (!isLost(error)) throw error;
      change(key, { state: "lost" });
      await new Promise<void>((resolve) => {
        const go = () => {
          clearTimeout(timer);
          window.removeEventListener("online", go);
          signal.removeEventListener("abort", go);
          resolve();
        };
        const timer = setTimeout(go, wait);
        window.addEventListener("online", go);
        signal.addEventListener("abort", go);
      });
    }
  }
}

/** Adds files to the trip's photos; videos are refused unless the album takes them. */
export function addPhotos(trip: string, files: File[], videos: boolean, onAdded: (photo: Photo) => void) {
  // Once all are sent, those added before are no longer counted.
  const old = uploads.some((u) => u.trip === trip && pending(u)) ? uploads : uploads.filter((u) => u.trip !== trip || u.state !== "done");
  const isVideo = (f: File) => videos && VIDEOS.split(",").includes(f.type);
  // A video picked again while it is there, paused or failed, goes on.
  const again = (f: File) => old.find((u) => u.video && u.trip === trip && u.state !== "done" && u.file.name === f.name && u.file.size === f.size);
  const back = new Set(files.map((f) => again(f)?.key));
  set([
    ...old.map((u) => (back.has(u.key) && (u.state === "paused" || u.state === "failed") ? { ...u, state: "waiting" as const } : u)),
    ...files.filter((f) => !again(f)).map((file) => ({ key: String(++made), trip, file, state: "waiting" as const, video: isVideo(file), sent: 0, onAdded })),
  ]);
  void send();
}

export function pauseVideo(key: string) {
  const { state } = uploads.find((u) => u.key === key)!;
  change(key, { state: "paused" });
  if (state !== "waiting") stop.abort();
}

export function resumeVideo(key: string) {
  change(key, { state: "waiting" });
  void send();
}

/** Whether sending it again may work: not when it isn't a photo or a video. */
export const mayRetry = (u: Upload) => u.state === "failed" && !(u.error instanceof ApiError && ["photo_refused", "video_refused"].includes(u.error.code!));

export function retryPhotos(trip: string) {
  set(uploads.map((u) => (u.trip === trip && mayRetry(u) ? { ...u, state: "waiting" } : u)));
  void send();
}

/** Forgets the trip's that ended, well or not. */
export const clearPhotos = (trip: string) => set(uploads.filter((u) => u.trip !== trip || pending(u)));

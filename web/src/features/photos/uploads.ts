import { useSyncExternalStore } from "react";

import { ApiError, api, type Photo } from "@/lib/api";

import { ACCEPT } from "./usePhotos";

// The photos being added, apart from the page: they go on while the person looks at another one.

const MAX_BYTES = 50 * 2 ** 20;

export type Upload = {
  key: string;
  trip: string;
  file: File;
  state: "waiting" | "sending" | "failed" | "done";
  /** What it became, once done. */
  photo?: Photo;
  error?: unknown;
  onAdded: (photo: Photo) => void;
};

let uploads: Upload[] = [];
let made = 0;
let going = false;
const listeners = new Set<() => void>();

function set(next: Upload[]) {
  uploads = next;
  for (const changed of listeners) changed();
}
const change = (key: string, to: Partial<Upload>) => set(uploads.map((u) => (u.key === key ? { ...u, ...to } : u)));

/** Every upload, the trip's or another's. */
export const useUploads = () =>
  useSyncExternalStore(
    (changed) => {
      listeners.add(changed);
      return () => listeners.delete(changed);
    },
    () => uploads,
  );

const pending = (u: Upload) => u.state === "waiting" || u.state === "sending";

/** Closing the page would lose those not sent yet: the browser asks first. */
const stay = (e: BeforeUnloadEvent) => e.preventDefault();

/** Sends those waiting, one after the other: one that fails doesn't stop the rest. */
async function send() {
  if (going) return;
  going = true;
  window.addEventListener("beforeunload", stay);
  for (let next; (next = uploads.find((u) => u.state === "waiting")); ) {
    const { key, trip, file, onAdded } = next;
    change(key, { state: "sending", error: undefined });
    try {
      if (file.size > MAX_BYTES || !ACCEPT.split(",").includes(file.type)) throw new ApiError(400, "not a photo", "photo_refused");
      const photo = await api.addPhoto(trip, file);
      onAdded(photo);
      change(key, { state: "done", photo });
    } catch (error) {
      change(key, { state: "failed", error });
    }
  }
  window.removeEventListener("beforeunload", stay);
  going = false;
}

export function addPhotos(trip: string, files: File[], onAdded: (photo: Photo) => void) {
  // Once all are sent, those added before are no longer counted.
  const old = uploads.some((u) => u.trip === trip && pending(u)) ? uploads : uploads.filter((u) => u.trip !== trip || u.state !== "done");
  set([...old, ...files.map((file) => ({ key: String(++made), trip, file, state: "waiting" as const, onAdded }))]);
  void send();
}

/** Whether sending it again may work: not when it isn't a photo. */
export const mayRetry = (u: Upload) => u.state === "failed" && !(u.error instanceof ApiError && u.error.code === "photo_refused");

export function retryPhotos(trip: string) {
  set(uploads.map((u) => (u.trip === trip && mayRetry(u) ? { ...u, state: "waiting" } : u)));
  void send();
}

/** Forgets the trip's that ended, well or not. */
export const clearPhotos = (trip: string) => set(uploads.filter((u) => u.trip !== trip || pending(u)));

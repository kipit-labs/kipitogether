import { useSyncExternalStore } from "react";

import { ApiError } from "./api";

// What was last read, kept on this device so a trip opens with no signal: the account, the list of trips, and each trip
// opened. Signing out erases it (App.tsx). Not in the demo, whose server is in the page.

const PREFIX = "kept:";
const on = import.meta.env.MODE !== "demo";

type Kept<T> = { at: string; value: T };

let since: string | undefined;
const listeners = new Set<() => void>();

function setSince(at: string | undefined) {
  if (at === since) return;
  since = at;
  for (const changed of listeners) changed();
}

/** When what is on screen was saved, once the server can't be reached; undefined while it can. */
export const useKeptSince = () =>
  useSyncExternalStore(
    (changed) => {
      listeners.add(changed);
      return () => listeners.delete(changed);
    },
    () => since,
  );

function read<T>(name: string): Kept<T> | undefined {
  try {
    const text = on && localStorage.getItem(PREFIX + name);
    return text ? (JSON.parse(text) as Kept<T>) : undefined;
  } catch {
    return undefined; // storage blocked
  }
}

/** Grows as everything is erased: what was asked for before isn't kept when it comes after. */
let erased = 0;

/** load's answer, kept under name if it is worth it; when the server doesn't answer, what was kept last. */
export async function kept<T>(name: string, load: (signal: AbortSignal) => Promise<T>, worth: (value: T) => boolean = () => true): Promise<T> {
  const asked = erased;
  const old = read<T>(name);
  let value: T;
  try {
    value = await load(AbortSignal.timeout(old ? 5_000 : 15_000)); // one bar of signal can hang for minutes
  } catch (err) {
    if (!old || (err instanceof ApiError && err.status < 500)) throw err;
    setSince(old.at);
    return old.value;
  }
  setSince(undefined);
  try {
    if (on && asked === erased && worth(value)) localStorage.setItem(PREFIX + name, JSON.stringify({ at: new Date().toISOString(), value } satisfies Kept<T>));
  } catch {
    // Storage blocked or full: nothing is kept.
  }
  return value;
}

/** Erases what is kept, all but the names given and what is under them ("trip:1:hike:2" is under "trip:1"). */
export function forget(...but: string[]) {
  if (but.length === 0) erased++;
  try {
    for (const key of Object.keys(localStorage)) if (key.startsWith(PREFIX) && !but.some((b) => `${key.slice(PREFIX.length)}:`.startsWith(`${b}:`))) localStorage.removeItem(key);
  } catch {
    // Storage blocked.
  }
}

/** Erases what is kept under a name, all but the names given. */
export function forgetUnder(name: string, ...but: string[]) {
  try {
    for (const key of Object.keys(localStorage)) if (key.startsWith(`${PREFIX}${name}:`) && !but.includes(key.slice(PREFIX.length))) localStorage.removeItem(key);
  } catch {
    // Storage blocked.
  }
}

import { beforeEach, expect, test, vi } from "vitest";

import { ApiError } from "./api";
import { forget, forgetUnder, kept } from "./kept";

const store: Record<string, string> = {};
beforeEach(() => {
  for (const k of Object.keys(store)) delete store[k];
  const methods = {
    getItem: (k: string) => store[k] ?? null,
    setItem: (k: string, v: string) => void (store[k] = v),
    removeItem: (k: string) => void delete store[k],
  };
  vi.stubGlobal("localStorage", new Proxy(store, { get: (_, k) => methods[k as keyof typeof methods] ?? store[k as string] }));
});

const down = () => Promise.reject(new TypeError("Failed to fetch"));

test("what was read last shows when the server can't be reached", async () => {
  await expect(kept("trips", down)).rejects.toThrow("Failed to fetch");
  expect(await kept("trips", async () => ["a"])).toEqual(["a"]);
  expect(await kept("trips", down)).toEqual(["a"]);
  expect(await kept("trips", () => Promise.reject(new ApiError(502, "Bad gateway")))).toEqual(["a"]);
});

test("a refusal is not a lost signal", async () => {
  await kept("trip", async () => "plan");
  await expect(kept("trip", () => Promise.reject(new ApiError(404, "gone")))).rejects.toThrow("gone");
});

test("what isn't worth it, or was asked for before all was erased, isn't kept", async () => {
  expect(await kept("auth", async () => "signed out", () => false)).toBe("signed out");
  let answer: (plan: string) => void;
  const slow = kept("trip", () => new Promise<string>((resolve) => (answer = resolve)));
  forget();
  answer!("plan");
  expect(await slow).toBe("plan");
  expect(Object.keys(store)).toEqual([]);
});

test("forgetting erases only what was kept, but for the names given", async () => {
  await kept("a", async () => 1);
  await kept("b", async () => 2);
  store.lang = "fr";
  forget("b");
  expect(Object.keys(store)).toEqual(["kept:b", "lang"]);
});

test("what is under a name goes with it, or on its own", async () => {
  for (const name of ["trip:1", "trip:1:hike:a", "trip:1:hike:b", "trip:12", "trip:12:hike:c"]) await kept(name, async () => name);
  forget("trip:1");
  expect(Object.keys(store)).toEqual(["kept:trip:1", "kept:trip:1:hike:a", "kept:trip:1:hike:b"]);
  forgetUnder("trip:1:hike", "trip:1:hike:b");
  expect(Object.keys(store)).toEqual(["kept:trip:1", "kept:trip:1:hike:b"]);
});

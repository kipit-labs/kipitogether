import { afterEach, beforeEach, expect, test, vi } from "vitest";

import { ApiError, api, type Photo } from "@/lib/api";

import { addPhotos, clearPhotos, pauseVideo, resumeVideo, retryPhotos, useUploads, type Upload } from "./uploads";

// Outside a component: what the hook reads is all that is needed.
vi.mock("react", () => ({ useSyncExternalStore: (_: unknown, get: () => unknown) => get() }));
vi.mock("./picture", () => ({ pictureOf: async () => new Blob(["small"]) }));

const MB = 2 ** 20;
const video = (name: string, mb: number) => ({ name, size: mb * MB, type: "video/mp4", slice: (from: number, to: number) => ({ size: Math.min(to, mb * MB) - from }) }) as unknown as File;
const photo = (name: string) => ({ name, size: 9, type: "image/png" }) as File;

const row = (name: string): Upload => (useUploads as unknown as () => Upload[])().find((u) => u.file.name === name)!;
let asked: string[];
/** What kipitdocs has of each video, by its name, which is its id too. */
let kept: Record<string, number>;
let fail: (() => unknown) | undefined;

beforeEach(() => {
  vi.stubGlobal("window", new EventTarget());
  vi.useFakeTimers();
  asked = [];
  kept = {};
  fail = undefined;
  const answer = <T>(what: string, value: () => T) => {
    asked.push(what);
    const error = fail?.();
    return error ? Promise.reject(error) : Promise.resolve(value());
  };
  const sizes: Record<string, number> = {};
  vi.spyOn(api, "addPhoto").mockImplementation((_, f) => answer(`photo ${f.name}`, () => ({ id: f.name }) as Photo));
  vi.spyOn(api, "startVideo").mockImplementation((_, f) => {
    sizes[f.name] = f.size;
    return answer(`start ${f.name}`, () => ({ id: f.name, name: f.name, size: f.size, sent: kept[f.name] ?? 0 }));
  });
  vi.spyOn(api, "pictureVideo").mockImplementation((_, id) => answer(`picture ${id}`, () => undefined));
  vi.spyOn(api, "sendVideo").mockImplementation((_, id, at, piece) =>
    answer(`${id} ${at / MB}+${piece.size / MB}`, () => {
      if (at === (kept[id] ?? 0)) kept[id] = at + piece.size;
      return kept[id] === sizes[id] ? { sent: kept[id], photo: { id } as Photo } : { sent: kept[id] ?? 0 };
    }),
  );
});

afterEach(() => {
  clearPhotos("t");
  vi.useRealTimers();
});

test("an iPhone's photo goes, known by its name when the system says nothing of it", async () => {
  const file = (name: string, type: string) => ({ name, type, size: 9 }) as File;
  addPhotos("t", [file("a.heic", "image/heic"), file("IMG_1.HEIC", ""), file("notes.txt", ""), file("heic", "")], true, () => {});
  await vi.runAllTimersAsync();
  expect(asked).toEqual(["photo a.heic", "photo IMG_1.HEIC"]);
  expect(row("notes.txt").error).toMatchObject({ code: "photo_refused" });
});

test("photos first, then each video in pieces", async () => {
  const added: string[] = [];
  addPhotos("t", [video("a.mp4", 20), photo("1.png"), video("b.mp4", 3)], true, (p) => added.push(p.id));
  await vi.runAllTimersAsync();
  expect(asked).toEqual(["photo 1.png", "start a.mp4", "a.mp4 0+8", "a.mp4 8+8", "picture a.mp4", "a.mp4 16+4", "start b.mp4", "picture b.mp4", "b.mp4 0+3"]);
  expect(added).toEqual(["1.png", "a.mp4", "b.mp4"]);
  expect(row("a.mp4").state).toBe("done");
});

test("a lost signal is tried again by itself, from what came", async () => {
  let lost = 3;
  fail = () => (asked.at(-1) === "a.mp4 8+8" && lost-- > 0 ? new TypeError("no network") : undefined);
  addPhotos("t", [video("a.mp4", 20)], true, () => {});
  await vi.advanceTimersByTimeAsync(0);
  expect(row("a.mp4")).toMatchObject({ state: "lost", sent: 8 * MB });
  kept["a.mp4"] = 12 * MB; // a part of the piece came
  await vi.advanceTimersByTimeAsync(3000);
  expect(row("a.mp4").state).toBe("lost");
  window.dispatchEvent(new Event("online")); // sooner than the next try
  await vi.advanceTimersByTimeAsync(0);
  expect(row("a.mp4").state).toBe("done");
  expect(asked.slice(-3)).toEqual(["a.mp4 8+8", "picture a.mp4", "a.mp4 12+8"]);
});

test("paused, it stays where it is until it goes on", async () => {
  fail = () => (asked.at(-1) === "a.mp4 8+8" ? new ApiError(503, "away", "app_away") : undefined);
  addPhotos("t", [video("a.mp4", 20), video("b.mp4", 1)], true, () => {});
  await vi.advanceTimersByTimeAsync(0);
  pauseVideo(row("a.mp4").key);
  fail = undefined;
  await vi.runAllTimersAsync();
  expect([row("a.mp4").state, row("b.mp4").state]).toEqual(["paused", "done"]); // the next one goes meanwhile
  resumeVideo(row("a.mp4").key);
  await vi.runAllTimersAsync();
  expect(row("a.mp4").state).toBe("done");
  expect(asked.filter((a) => a === "picture a.mp4")).toHaveLength(1);
});

test("a photo added since goes before the rest of a video", async () => {
  fail = () => {
    if (asked.at(-1) === "a.mp4 0+8") addPhotos("t", [photo("1.png")], true, () => {});
    return undefined;
  };
  addPhotos("t", [video("a.mp4", 20)], true, () => {});
  await vi.runAllTimersAsync();
  expect(asked).toEqual(["start a.mp4", "a.mp4 0+8", "photo 1.png", "start a.mp4", "a.mp4 8+8", "picture a.mp4", "a.mp4 16+4"]);
});

test("refused, it isn't tried again; failed, it is when asked, and picked again it is the same", async () => {
  fail = () => new ApiError(400, "no video", "video_refused");
  addPhotos("t", [video("a.mp4", 1)], true, () => {});
  await vi.runAllTimersAsync();
  retryPhotos("t");
  expect(row("a.mp4").state).toBe("failed");
  fail = () => new ApiError(500, "no");
  addPhotos("t", [video("a.mp4", 1)], true, () => {});
  await vi.runAllTimersAsync();
  expect((useUploads as unknown as () => Upload[])()).toHaveLength(1);
  fail = undefined;
  retryPhotos("t");
  await vi.runAllTimersAsync();
  expect(row("a.mp4").state).toBe("done");
});

test("over 2 GB, or where the album keeps none, nothing is asked", async () => {
  addPhotos("t", [video("big.mp4", 2049)], true, () => {});
  addPhotos("t", [video("no.mp4", 1)], false, () => {});
  await vi.runAllTimersAsync();
  expect(asked).toEqual([]);
  expect([row("big.mp4").error, row("no.mp4").error]).toMatchObject([{ code: "video_refused" }, { code: "photo_refused" }]);
});

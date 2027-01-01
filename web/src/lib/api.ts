import type { Account, AuthState as AccountsState } from "@kipit-labs/accounts";
import type { AppTheme } from "@kipit-labs/kipitidy/app-theme";

export { isAdmin } from "@kipit-labs/accounts";

export class ApiError extends Error {
  readonly status: number;
  /** Names the error for the UI, which shows errors.<code> in its language. */
  readonly code?: string;
  /** Values the message for code is built from, e.g. a length limit. */
  readonly params?: Record<string, string | number>;

  constructor(status: number, message: string, code?: string, params?: Record<string, string | number>) {
    super(message);
    this.status = status;
    this.code = code;
    this.params = params;
  }
}

/** A request to the API, path under /api; a failure throws ApiError. */
export async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  const headers = new Headers(init.headers);
  if (typeof init.body === "string") headers.set("Content-Type", "application/json");
  const res = await fetch(`/api${path}`, { ...init, headers, credentials: "same-origin" });
  if (!res.ok) {
    let body: { error?: string; code?: string; params?: Record<string, string | number> } = {};
    try {
      body = await res.json();
    } catch {
      // Non-JSON error body.
    }
    throw new ApiError(res.status, body.error ?? res.statusText, body.code, body.params);
  }
  return res.status === 204 ? (undefined as T) : ((await res.json()) as T);
}

/** The accounts package's requests, made by request so they throw ApiError: url is the full path, /api included. */
export const fetcher = <T>(url: string, init: RequestInit) => request<T>(url.replace(/^\/api/, ""), init);

/** The account of the accounts module, with the version of their picture at kipitid and their id there, for the
 * generated avatar. */
export type User = Account & { picture?: string; avatarId?: string };

/** The accounts module's state; oidc is the provider's issuer, when there is one, account its account page when it is
 * kipitid. */
export type AuthState = AccountsState<User> & { oidc?: string; account?: string; /** The look kipitid's admin has the app take, unset for its own. */ theme?: AppTheme };

/** Where a person's picture is, kipitid's served by the API; undefined without one, for the generated avatar. */
export const pictureOf = (p: { id: string; picture?: string }) =>
  p.picture ? `/api/social/people/${encodeURIComponent(p.id)}/picture?v=${encodeURIComponent(p.picture)}` : undefined;

export type Person = { id: string; name: string; picture?: string; avatarId?: string; /** Someone on a trip without an account. */ guest?: boolean };

/** An owner runs a trip; an editor changes what is in it; a viewer sees it, votes, answers and ticks off their own to-dos. */
export type Role = "owner" | "editor" | "viewer";

/** Its days count from 1, the first being starts; starts and ends are YYYY-MM-DD, "" before there are dates. */
export type Trip = { id: string; name: string; starts: string; ends: string; /** IANA name, "" for none. */ timeZone: string; archivedAt?: string; role: Role };

export type Member = { person: Person; role: Role };

/** Something on a day of the trip, or an idea for one: day 0. Times are HH:MM in the trip's time zone, "" for none. */
export type TripEvent = {
  id: string;
  day: number;
  title: string;
  note: string;
  place: string;
  starts: string;
  ends: string;
  /** The ticket it was made from, by its id in kipitdocs, "" for none. */
  paper: string;
  /** The hike it is, without its track. */
  hike?: Hike;
  /** The ids of those who want it, guests too. */
  votes: string[];
  /** What a save is made over: an older one is refused (changed_since). */
  version: number;
};

/** An event that is a hike. */
export type HikeEvent = TripEvent & { hike: Hike };

/** A hike planned in kipitrek. In a plan it is a copy everyone in the trip sees. */
export type Hike = {
  id: string;
  /** Its page in kipitrek, its owner's alone. */
  url: string;
  /** Whose it is, only in a plan. */
  owner?: string;
  name: string;
  distanceM: number;
  elevationGainM: number;
  elevationLossM: number;
  maxEleM?: number;
  /** The time to walk it at its owner's pace, without breaks. */
  walkS: number;
  /** The middle of where it goes, [lon, lat]. */
  near: [number, number];
  /** [distance, height] in meters, absent when the heights aren't known. */
  profile?: [number, number][];
  /** Its segments, as [lon, lat] or [lon, lat, height], only in one read by itself. */
  track?: number[][][];
};

/** An event as saved: without a paper it keeps the one it has; before is the event of its day it goes before, "" for last, absent to leave it where it is; tell
 * tells the others its new day, time or place. */
export type EventEdit = Omit<TripEvent, "id" | "votes" | "paper" | "hike"> & { paper?: string; before?: string; tell?: boolean };

/** person is who does it, "" for nobody yet; due is YYYY-MM-DD, "" for none. */
/** Something to bring: one for the group when shared, by person ("" for nobody yet), else one each. packed is who has it in
 * their bag. */
export type Thing = { id: string; text: string; shared: boolean; person: string; packed: string[] };

export type Todo = { id: string; text: string; person: string; due: string; done: boolean; version: number };

export type Answer = "yes" | "maybe" | "no";

/** A range of days of a date poll, a text of one of choices, or a yes / no question's only option; answers are by the
 * members' and guests' ids. */
export type Option = { id: string; text: string; starts: string; ends: string; answers: Record<string, Answer> };

export type Poll = {
  id: string;
  question: string;
  dates: boolean;
  by: string;
  options: Option[];
  closed: boolean;
  /** The option a poll of dates or choices was closed with, "" for none. */
  chosen: string;
  nudgedAt?: string;
};

/** Someone on the trip without an account, until a last day (YYYY-MM-DD); seenAt is when they last opened their link. */
export type Guest = { id: string; name: string; until: string; seenAt?: string };

/** A guest's secret link, given when it is made only. */
export type GuestLink = { id: string; link: string };

/** A trip as a guest sees it: how many want or say what, and themselves. */
export type GuestView = {
  id: string;
  name: string;
  /** Who invited them, "" once that account is gone. */
  by: string;
  until: string;
  trip: Pick<Trip, "name" | "starts" | "ends" | "timeZone">;
  people: { name: string; guest: boolean }[];
  events: GuestEvent[];
  todos: GuestTodo[];
  packing: GuestThing[];
  polls: GuestPoll[];
};
export type GuestEvent = Pick<TripEvent, "id" | "day" | "title" | "note" | "place" | "starts" | "ends"> & {
  hike?: Pick<Hike, "distanceM" | "elevationGainM">;
  votes: number;
  mine: boolean;
};
export type GuestTodo = Pick<Todo, "id" | "text" | "due" | "done">;
/** by is the name of who brings what is shared, "" for nobody yet; count is how many have theirs packed. */
export type GuestThing = Pick<Thing, "id" | "text" | "shared"> & { by: string; mine: boolean; packed: boolean; count: number };
export type GuestPoll = Pick<Poll, "id" | "question" | "by" | "dates"> & {
  options: (Pick<Option, "id" | "text" | "starts" | "ends"> & { yes: number; maybe: number; no: number; mine: Answer | "" })[];
};

/** A trip whole. */
export type Plan = Trip & { members: Member[]; guests: Guest[]; events: TripEvent[]; todos: Todo[]; packing: Thing[]; polls: Poll[] };

/** A trip's money in kipitspend: amounts are in minor units of currency, budget 0 for none. */
export type Money = {
  /** Its page there. */
  url: string;
  currency: string;
  budget: number;
  spent: number;
  canAdd: boolean;
  /** By their id there; a balance below zero is what they owe. */
  members: { id: string; name: string; me?: boolean; balance: number }[];
  /** spent is 0 for all of them from a kipitspend that doesn't say. */
  categories: { id: string; name: string; spent?: number }[];
};

/** key is a ULID: sent again with it, the expense is added once. */
export type Expense = { date: string; amount: number; categoryId: string; note: string; paidBy: string; key: string };

/** A trip's papers in kipitdocs; more is whether there are others there. */
export type Papers = {
  /** Their page there; a paper's is url/documents/id. */
  url: string;
  canAdd: boolean;
  documents: Paper[];
  more: boolean;
};

/** kind is what it seems to be once it is read, "" for none of these; ticket and receipt what it says as each. */
export type Paper = {
  id: string;
  title: string;
  status: "waiting" | "read" | "failed";
  kind?: "" | "receipt" | "ticket";
  ticket?: Ticket;
  receipt?: Receipt;
};

/** What a receipt seems to say, each "" when not found; unsure are the fields that were a guess. */
export type Receipt = {
  shop: string;
  /** YYYY-MM-DD. */
  date: string;
  /** In minor units of currency, 0 for none. */
  total: number;
  /** "" when it doesn't say. */
  currency: string;
  unsure: ("date" | "total")[];
};

/** What a ticket seems to say, each "" when not found; unsure are the fields that were a guess. */
export type Ticket = {
  /** "" for none of these. */
  kind: "" | "train" | "flight" | "bus" | "ferry" | "stay";
  /** Both or neither. */
  from: string;
  to: string;
  place: string;
  /** YYYY-MM-DD. */
  date: string;
  /** HH:MM. */
  starts: string;
  ends: string;
  /** In minor units of currency, 0 for none. */
  price: number;
  currency: string;
  unsure: ("date" | "starts" | "price")[];
};

/** One of a trip's photos, by its id in kipitdocs. */
export type Photo = {
  id: string;
  /** Who added it, by their id at kipitid; unset once they are gone. */
  by?: { kipitid: string; name: string };
  /** What the camera's clock said, 2027-06-12T12:48:00, "" when it didn't. */
  takenAt: string;
  /** The minutes takenAt was moved by, for a camera whose clock was wrong. */
  shift: number;
  addedAt: string;
  width: number;
  height: number;
  likes: number;
  liked: boolean;
  canDelete: boolean;
  /** Set on a video: how long it lasts, 0 when it doesn't say, and its bytes. */
  video?: { seconds: number; size: number };
};

export type Photos = {
  canAdd: boolean;
  canLike: boolean;
  photos: Photo[];
  /** Whether the first added are left out. */
  more: boolean;
  /** The videos the person didn't finish sending; null when they may send none, or kipitdocs keeps none yet. */
  uploads: VideoUpload[] | null;
};

/** A video on its way: sent of its size came. */
export type VideoUpload = { id: string; name: string; size: number; sent: number };

/** A hike someone recorded in kipitrek, by its id there. */
export type Walk = {
  id: string;
  /** Whose it is, "" in the person's own ones to show. */
  owner: string;
  name: string;
  startedAt: string;
  durationS: number;
  distanceM: number;
  elevationGainM: number;
  /** Segments of [lon, lat, seconds since startedAt, meters from the start], only in one asked for by itself. */
  track?: [number, number, number, number][][];
};

export type NewTrip = Pick<Trip, "name" | "starts" | "ends" | "timeZone">;

/** A trip made from another: what comes along. */
export type Again = Pick<Trip, "name" | "timeZone"> & { people: boolean; todos: boolean; ideas: boolean; packing: boolean; plan: boolean };

export type PushDevice = { endpoint: string; name: string };

const send = <T = void>(method: string, path: string, body?: unknown) =>
  request<T>(path, { method, ...(body !== undefined && { body: JSON.stringify(body) }) });

type Made = { id: string };

export const api = {
  authState: (signal?: AbortSignal) => request<AuthState>("/auth/state", { signal }),
  /** The next to leave first, then those without dates, then the past ones. */
  trips: (signal?: AbortSignal) => request<Trip[]>("/trips", { signal }),
  trip: (id: string, signal?: AbortSignal) => request<Plan>(`/trips/${id}`, { signal }),
  addTrip: (trip: NewTrip) => send<Made>("POST", "/trips", trip),
  /** Makes a trip from another; without are the names of those who couldn't be added. */
  again: (trip: string, again: Again) => send<Made & { without: string[] }>("POST", `/trips/${trip}/again`, again),
  editTrip: (id: string, change: Partial<NewTrip> & { archived?: boolean }) => send("PATCH", `/trips/${id}`, change),
  deleteTrip: (id: string) => send("DELETE", `/trips/${id}`),
  /** Adds a friend, or changes a member's role. */
  putMember: (trip: string, person: string, role: Role) => send("PUT", `/trips/${trip}/members/${person}`, { role }),
  removeMember: (trip: string, person: string) => send("DELETE", `/trips/${trip}/members/${person}`),
  inviteGuest: (trip: string, name: string) => send<GuestLink>("POST", `/trips/${trip}/guests`, { name }),
  /** Another link for a guest: the last stops working. */
  renewGuest: (trip: string, guest: string) => send<GuestLink>("POST", `/trips/${trip}/guests/${guest}/link`),
  removeGuest: (trip: string, guest: string) => send("DELETE", `/trips/${trip}/guests/${guest}`),
  addEvent: (trip: string, event: EventEdit) => send<Made>("POST", `/trips/${trip}/events`, event),
  editEvent: (trip: string, id: string, event: EventEdit) => send("PUT", `/trips/${trip}/events/${id}`, event),
  deleteEvent: (trip: string, id: string) => send("DELETE", `/trips/${trip}/events/${id}`),
  wantEvent: (trip: string, id: string, want: boolean) => send(want ? "PUT" : "DELETE", `/trips/${trip}/events/${id}/vote`),
  addTodo: (trip: string, todo: Omit<Todo, "id" | "done">) => send<Made>("POST", `/trips/${trip}/todos`, todo),
  editTodo: (trip: string, id: string, todo: Omit<Todo, "id" | "done">) => send("PUT", `/trips/${trip}/todos/${id}`, todo),
  setTodoDone: (trip: string, id: string, done: boolean) => send("PUT", `/trips/${trip}/todos/${id}/done`, { done }),
  deleteTodo: (trip: string, id: string) => send("DELETE", `/trips/${trip}/todos/${id}`),
  addThing: (trip: string, thing: Pick<Thing, "text" | "shared">) => send<Made>("POST", `/trips/${trip}/packing`, thing),
  giveThing: (trip: string, id: string, person: string) => send("PUT", `/trips/${trip}/packing/${id}/person`, { person }),
  bringThing: (trip: string, id: string, mine: boolean) => send("PUT", `/trips/${trip}/packing/${id}/mine`, { mine }),
  packThing: (trip: string, id: string, packed: boolean) => send("PUT", `/trips/${trip}/packing/${id}/packed`, { packed }),
  deleteThing: (trip: string, id: string) => send("DELETE", `/trips/${trip}/packing/${id}`),
  /** A yes / no question without dates. */
  /** Of dates or of choices, else of yes or no. */
  ask: (trip: string, question: string, of: { dates?: { starts: string; ends: string }[]; choices?: string[] } = {}) => send<Made>("POST", `/trips/${trip}/polls`, { question, ...of }),
  answer: (trip: string, poll: string, answers: Record<string, Answer>) => send("PUT", `/trips/${trip}/polls/${poll}/answers`, answers),
  /** choice is the option picked, "" for none: dates become the trip's. */
  closePoll: (trip: string, poll: string, choice: string) => send("POST", `/trips/${trip}/polls/${poll}/close`, { choice }),
  nudge: (trip: string, poll: string) => send("POST", `/trips/${trip}/polls/${poll}/nudge`),
  deletePoll: (trip: string, poll: string) => send("DELETE", `/trips/${trip}/polls/${poll}`),
  /** null when there is none to show: no kipitspend, or none the person may use. */
  money: (trip: string, signal?: AbortSignal) => request<Money | null>(`/trips/${trip}/money`, { signal }),
  addExpense: (trip: string, expense: Expense) => send("POST", `/trips/${trip}/expenses`, expense),
  /** null when there are none to show: no kipitdocs, or none the person may use. */
  papers: (trip: string, signal?: AbortSignal) => request<Papers | null>(`/trips/${trip}/papers`, { signal }),
  /** The same file sent again is the same paper. */
  addPaper: (trip: string, file: File, signal?: AbortSignal) =>
    request<Paper>(`/trips/${trip}/papers?${new URLSearchParams({ name: file.name })}`, { method: "POST", body: file, signal }),
  paper: (trip: string, id: string, signal?: AbortSignal) => request<Paper>(`/trips/${trip}/papers/${id}`, { signal }),
  /** null when there are none to show: no kipitdocs, or none the person may use. */
  photos: (trip: string, signal?: AbortSignal) => request<Photos | null>(`/trips/${trip}/photos`, { signal }),
  /** The same file sent again is the same photo. */
  addPhoto: (trip: string, file: File) => request<Photo>(`/trips/${trip}/photos`, { method: "POST", body: file }),
  /** Starts a video, or goes on with the person's own of that name and size. */
  startVideo: (trip: string, file: File) => send<VideoUpload>("POST", `/trips/${trip}/videos`, { name: file.name, size: file.size }),
  /** Says what it looks like, before its last piece. */
  pictureVideo: (trip: string, id: string, picture: Blob) => request<void>(`/trips/${trip}/videos/${id}/thumb`, { method: "PUT", body: picture }),
  /** Adds what comes after its first at bytes. Where it isn't there, nothing is added: sent says where to go on from. */
  sendVideo: (trip: string, id: string, at: number, piece: Blob, signal: AbortSignal) =>
    request<{ sent: number; photo?: Photo }>(`/trips/${trip}/videos/${id}?at=${at}`, { method: "PATCH", body: piece, signal }),
  dropVideo: (trip: string, id: string) => send("DELETE", `/trips/${trip}/videos/${id}`),
  /** Makes a paper just added a photo. */
  paperPhoto: (trip: string, paper: string) => send<Photo>("POST", `/trips/${trip}/papers/${paper}/photo`),
  /** Where the photo is as it came, or small. */
  photoURL: (trip: string, photo: string, what: "file" | "thumb") => `/api/trips/${trip}/photos/${photo}/${what}`,
  likePhoto: (trip: string, photo: string, like: boolean) => send(like ? "PUT" : "DELETE", `/trips/${trip}/photos/${photo}/like`),
  deletePhoto: (trip: string, photo: string) => send("DELETE", `/trips/${trip}/photos/${photo}`),
  /** Moves the times of someone's photos by minutes from what their camera said; kipitid is their id there. */
  setClock: (trip: string, kipitid: string, minutes: number) => send("PUT", `/trips/${trip}/photo-clocks/${encodeURIComponent(kipitid)}`, { minutes }),
  /** The recorded hikes shown to the trip, without their tracks. */
  walks: (trip: string, signal?: AbortSignal) => request<Walk[]>(`/trips/${trip}/walks`, { signal }),
  walk: (trip: string, walk: string, signal?: AbortSignal) => request<Walk>(`/trips/${trip}/walks/${walk}`, { signal }),
  /** The person's own of the trip's days; null without a kipitrek they may use, or dates. */
  myWalks: (trip: string, signal?: AbortSignal) => request<Walk[] | null>(`/trips/${trip}/my-walks`, { signal }),
  showWalk: (trip: string, walk: string) => send("PUT", `/trips/${trip}/walks/${walk}`),
  hideWalk: (trip: string, walk: string) => send("DELETE", `/trips/${trip}/walks/${walk}`),
  /** The person's own planned hikes, url being where they plan another; null without a kipitrek they may use. */
  hikes: (trip: string, signal?: AbortSignal) => request<{ url: string; hikes: Hike[] } | null>(`/trips/${trip}/hikes`, { signal }),
  addHike: (trip: string, hike: { hike: string; day: number; starts: string; ends: string }) => send<Made>("POST", `/trips/${trip}/hikes`, hike),
  hike: (trip: string, event: string, signal?: AbortSignal) => request<Hike>(`/trips/${trip}/events/${event}/hike`, { signal }),
  push: () => request<{ publicKey: string; devices: PushDevice[] }>("/push"),
  subscribePush: (name: string, subscription: PushSubscriptionJSON) => send("PUT", "/push/subscription", { name, ...subscription }),
  unsubscribePush: (endpoint: string) => send("DELETE", "/push/subscription", { endpoint }),
  /** The person's calendar link, "" for none. */
  calendar: () => request<{ link: string }>("/me/calendar"),
  /** Makes one; the last stops working. */
  makeCalendar: () => send<{ link: string }>("POST", "/me/calendar"),
  removeCalendar: () => send("DELETE", "/me/calendar"),
};

/** What a guest asks, with the secret of their link. */
export const guestApi = (token: string) => {
  const ask = <T = void>(method: string, path: string, body?: unknown, signal?: AbortSignal) =>
    request<T>(`/guest${path}`, { method, signal, headers: { Authorization: `Bearer ${token}` }, ...(body !== undefined && { body: JSON.stringify(body) }) });
  return {
    see: (signal?: AbortSignal) => ask<GuestView>("GET", "", undefined, signal),
    want: (event: string, want: boolean) => ask(want ? "PUT" : "DELETE", `/events/${event}/vote`),
    setDone: (todo: string, done: boolean) => ask("PUT", `/todos/${todo}/done`, { done }),
    bring: (thing: string, mine: boolean) => ask("PUT", `/packing/${thing}/mine`, { mine }),
    pack: (thing: string, packed: boolean) => ask("PUT", `/packing/${thing}/packed`, { packed }),
    answer: (poll: string, answers: Record<string, Answer>) => ask("PUT", `/polls/${poll}/answers`, answers),
  };
};

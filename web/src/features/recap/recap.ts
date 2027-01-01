import { addedBy } from "@/features/photos/album";
import type { Money, Person, Photo, Plan, Walk } from "@/lib/api";

const start = (w: Walk) => Date.parse(w.startedAt);
const end = (w: Walk) => start(w) + w.durationS * 1000;

/** The hikes walked, the longest first. Friends who each recorded the same one walked it once: those at the same time are one. */
export function outings(walks: Walk[]): Walk[] {
  const out: Walk[] = [];
  for (const w of walks.toSorted((a, b) => b.distanceM - a.distanceM)) {
    if (!out.some((o) => start(w) < end(o) && start(o) < end(w))) out.push(w);
  }
  return out;
}

const total = (walks: Walk[], what: "distanceM" | "elevationGainM") => walks.reduce((sum, w) => sum + w[what], 0);

/** The most liked photos and videos first, as they were taken among those liked as much. */
export const byLikes = (photos: Photo[]) => photos.toSorted((a, b) => b.likes - a.likes || (a.takenAt || "9").localeCompare(b.takenAt || "9"));

export type Did = { person: Person; todos: number; photos: number; videos: number; walks: number };

/** What each member did that the trip knows of, by name: never the most first, it is no contest. */
export const whoDid = ({ members, todos }: Plan, photos: Photo[], walks: Walk[]): Did[] =>
  members
    .map(({ person }) => ({ person, added: photos.filter((p) => addedBy(p, members)?.id === person.id) }))
    .map(({ person, added }) => ({
      person,
      todos: todos.filter((x) => x.done && x.person === person.id).length,
      photos: added.filter((p) => !p.video).length,
      videos: added.filter((p) => p.video).length,
      walks: walks.filter((w) => w.owner === person.id).length,
    }))
    .filter((d) => d.todos + d.photos + d.videos + d.walks > 0)
    .sort((a, b) => a.person.name.localeCompare(b.person.name));

/** What each category spent, the most first, the last being what is in none of them: id "". Nothing when kipitspend doesn't say. */
export function spending({ categories, spent }: Money): { id: string; name: string; spent: number }[] {
  const some = categories.flatMap((c) => (c.spent ? [{ id: c.id, name: c.name, spent: c.spent }] : [])).sort((a, b) => b.spent - a.spent);
  const shown = some.slice(0, some.length > 5 ? 4 : 5);
  const rest = spent - shown.reduce((sum, c) => sum + c.spent, 0);
  return shown.length && rest > 0 ? [...shown, { id: "", name: "", spent: rest }] : shown;
}

/** What each of them costs on average, in minor units: who owes what is in the balances. */
export const perPerson = ({ spent, members }: Money) => Math.round(spent / members.length);

export type Card =
  | { is: "trip"; photo?: Photo }
  | { is: "walked"; walks: Walk[]; distanceM: number; elevationGainM: number }
  | { is: "liked"; photo: Photo }
  | { is: "who"; did: Did[] }
  | { is: "cost"; money: Money }
  | { is: "end"; photos: Photo[] };

/** A trip's cards: one only when there is something to say. */
export function cardsOf(plan: Plan, photos: Photo[], walks: Walk[], money?: Money | null): Card[] {
  const walked = outings(walks);
  const best = byLikes(photos); // and videos
  const stills = best.filter((p) => !p.video);
  const did = whoDid(plan, photos, walks);
  return [
    // Not the liked one, which has its card.
    { is: "trip", photo: stills.find((p) => p !== best[0]) ?? stills[0] },
    ...(walked.length ? [{ is: "walked" as const, walks: walked, distanceM: total(walked, "distanceM"), elevationGainM: total(walked, "elevationGainM") }] : []),
    ...(best[0]?.likes ? [{ is: "liked" as const, photo: best[0] }] : []),
    ...(plan.members.length > 1 && did.length ? [{ is: "who" as const, did }] : []),
    ...(money && money.spent > 0 ? [{ is: "cost" as const, money }] : []),
    { is: "end", photos: best.slice(0, 9) },
  ];
}

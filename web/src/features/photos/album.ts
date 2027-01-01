import type { Member, Person, Photo } from "@/lib/api";

/** When a photo was taken, as its camera's clock said, else ""; date YYYY-MM-DD, time HH:MM. */
export const taken = (photo: Photo) => ({ date: photo.takenAt.slice(0, 10), time: photo.takenAt.slice(11, 16) });

/** How long a video lasts: 0:42. */
export const lasts = (seconds: number) => `${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, "0")}`;

/** Bytes as the MB people are told, 1 at least. */
export const megabytes = (bytes: number) => Math.max(1, Math.round(bytes / 1e6));

const order = (p: Photo) => p.takenAt || `9999${p.addedAt}`; // no date: last

/** The photos as they were taken, those that don't say when last, by day: "" for those. */
export function byDay(photos: Photo[]): { date: string; photos: Photo[] }[] {
  const days = new Map<string, Photo[]>();
  for (const p of photos.toSorted((a, b) => order(a).localeCompare(order(b)))) {
    const { date } = taken(p);
    days.set(date, [...(days.get(date) ?? []), p]);
  }
  return [...days].map(([date, photos]) => ({ date, photos }));
}

/** Who added a photo: the trip's member, else who they are in kipitdocs, undefined once they are gone. */
export function addedBy({ by }: Photo, members: Member[]): Person | undefined {
  return by && (members.find((m) => m.person.avatarId === by.kipitid)?.person ?? { id: by.kipitid, name: by.name, avatarId: by.kipitid });
}

/** Everyone who added some, once each, by name. */
export function peopleOf(photos: Photo[], members: Member[]): Person[] {
  const people = new Map<string, Person>();
  for (const p of photos) {
    const person = addedBy(p, members);
    if (person) people.set(person.id, person);
  }
  return [...people.values()].sort((a, b) => a.name.localeCompare(b.name));
}

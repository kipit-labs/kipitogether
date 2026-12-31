import type { Person, Trip } from "@/lib/api";
import { phase } from "@/lib/dates";

/** Where a trip opens: on the day while it is on. */
export const tripLink = (trip: Trip, today: string) => `/trips/${trip.id}${phase(trip, today)?.is === "during" ? "/today" : ""}`;

/** A member's name; undefined once they left. */
export const nameOf = (members: { person: Person }[], id: string) => members.find((m) => m.person.id === id)?.person.name;

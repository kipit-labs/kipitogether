import type { Option, Person, Poll } from "@/lib/api";

type People = { person: Person }[];

/** Those of people who left an option of the poll without an answer. */
export const missing = (poll: Poll, people: People) => people.filter((m) => poll.options.some((o) => !o.answers[m.person.id])).map((m) => m.person);

/** How many of them say so; those who left the trip don't count. */
export const count = (option: Option, answer: string, people: People) => people.filter((m) => option.answers[m.person.id] === answer).length;

/** The options most can make: the most yes, then the most maybe; none before anyone said yes. */
export function best(poll: Poll, people: People) {
  const score = (o: Option) => count(o, "yes", people) * 1000 + count(o, "maybe", people);
  const top = Math.max(...poll.options.map(score));
  return top < 1000 ? [] : poll.options.filter((o) => score(o) === top).map((o) => o.id);
}

const DAY = 86_400_000;
/** Whether those who haven't answered can be reminded: once a day. */
export const canNudge = (poll: Poll, now = Date.now()) => !poll.nudgedAt || now - Date.parse(poll.nudgedAt) >= DAY;

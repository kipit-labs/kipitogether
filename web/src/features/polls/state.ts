import type { Answer, Option, Person, Poll } from "@/lib/api";

type People = { person: Person }[];

/** Those of people who left an option of the poll without an answer. */
export const missing = (poll: Poll, people: People) => people.filter((m) => poll.options.some((o) => !o.answers[m.person.id])).map((m) => m.person);

/** Whether its options are some to pick from, rather than days or yes and no. */
export const ofChoices = (poll: { options: Pick<Option, "text">[] }) => !!poll.options[0]?.text;

/** What to send when someone picks the option id, or no more: those they said nothing of don't suit them. */
export const picking = (options: { id: string; mine?: Answer | "" }[], id: string, on: boolean): Record<string, Answer> => ({
  ...Object.fromEntries(options.filter((o) => !o.mine).map((o) => [o.id, "no" as const])),
  [id]: on ? "yes" : "no",
});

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

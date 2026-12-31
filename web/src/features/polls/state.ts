import type { Member, Option, Poll } from "@/lib/api";

/** The members who left an option of the poll without an answer. */
export const missing = (poll: Poll, members: Member[]) => members.filter((m) => poll.options.some((o) => !o.answers[m.person.id])).map((m) => m.person);

/** How many of the members say so; those who left the trip don't count. */
export const count = (option: Option, answer: string, members: Member[]) => members.filter((m) => option.answers[m.person.id] === answer).length;

/** The options most can make: the most yes, then the most maybe; none before anyone said yes. */
export function best(poll: Poll, members: Member[]) {
  const score = (o: Option) => count(o, "yes", members) * 1000 + count(o, "maybe", members);
  const top = Math.max(...poll.options.map(score));
  return top < 1000 ? [] : poll.options.filter((o) => score(o) === top).map((o) => o.id);
}

const DAY = 86_400_000;
/** Whether those who haven't answered can be reminded: once a day. */
export const canNudge = (poll: Poll, now = Date.now()) => !poll.nudgedAt || now - Date.parse(poll.nudgedAt) >= DAY;

// The demo's made-up trips, added through the app's own requests. The others in them never sign in: they, and what they
// say, go straight in the database (cmd/kipitrip/demo_js.go).
import i18n, { isLanguage } from "@/i18n";
import { type Answer, api, request } from "@/lib/api";
import { addDays, whereItIs } from "@/lib/dates";

import { texts } from "./texts";

const post = <T>(path: string, body: unknown) => request<T>(path, { method: "POST", body: JSON.stringify(body) });

type Statement = [query: string, ...args: (string | number)[]];
const sql = (...statements: Statement[]) => post("/demo/sql", statements.map(([query, ...args]) => ({ query, args })));

const others = { lea: "Léa", tom: "Tom", ines: "Inès" };

export async function seed() {
  const language = isLanguage(i18n.language) ? i18n.language : "en";
  const t = texts[language];
  // Made up on each visit, for an account that goes with the tab: no one could use it.
  await post("/auth/setup", { setupToken: "demo", email: "alex@example.com", name: "Alex", password: crypto.randomUUID() });
  const me = await request<{ id: string }>("/me", { method: "PATCH", body: JSON.stringify({ language }) });
  const id = (who: string) => (who === "alex" ? me.id : who);
  await sql(...Object.entries(others).map(([key, name]): Statement => ["INSERT INTO users (id, name, password_hash, created_at) VALUES (?, ?, '', datetime())", key, name]));

  const timeZone = Intl.DateTimeFormat().resolvedOptions().timeZone;
  const today = whereItIs(timeZone).date;
  const join = (trip: string, ...who: string[]) =>
    sql(...who.map((w, i): Statement => ["INSERT INTO trip_members (trip_id, user_id, role, position) VALUES (?, ?, 'editor', ?)", trip, w, i + 1]));
  const event = (trip: string, day: number, title: string, rest: { starts?: string; ends?: string; note?: string; place?: string } = {}) =>
    api.addEvent(trip, { day, title, starts: "", ends: "", note: "", place: "", version: 0, ...rest });
  const idea = async (trip: string, title: string, wanted: string[]) => {
    const made = await event(trip, 0, title);
    await sql(...wanted.map((w): Statement => ["INSERT INTO event_votes (event_id, user_id) VALUES (?, ?)", made.id, id(w)]));
  };
  /** Asks something as someone, with what each says of each option in order. */
  const poll = async (trip: string, by: string, question: string, of: Parameters<typeof api.ask>[2], answers: Record<string, Answer[]>) => {
    const made = await api.ask(trip, question, of);
    const { options } = (await api.trip(trip)).polls.find((p) => p.id === made.id)!;
    await sql(
      ["UPDATE polls SET created_by = ? WHERE id = ?", id(by), made.id],
      ...Object.entries(answers).flatMap(([who, said]) =>
        said.map((a, i): Statement => ["INSERT INTO poll_votes (option_id, user_id, answer) VALUES (?, ?, ?)", options[i].id, id(who), a]),
      ),
    );
    return { id: made.id, options };
  };
  const weekend = (from: number) => ({ starts: addDays(today, from), ends: addDays(today, from + 2) });

  const { id: trip } = await api.addTrip({ name: t.weekend, starts: "", ends: "", timeZone });
  await join(trip, "lea", "tom", "ines");
  const dates = await poll(trip, "alex", t.whichWeekend, { dates: [weekend(-15), weekend(-8), weekend(-1)] }, {
    alex: ["yes", "yes", "yes"],
    lea: ["no", "yes", "yes"],
    tom: ["yes", "maybe", "yes"],
    ines: ["no", "yes", "maybe"],
  });
  await api.closePoll(trip, dates.id, dates.options[2].id); // the trip's dates
  for (const [day, starts, ends, title, note, place] of t.events) await event(trip, day as number, title as string, { starts, ends, note, place } as object);
  for (const [title, wanted] of t.ideas) await idea(trip, title as string, wanted as string[]);
  for (const [text, who, due, done] of t.todos) {
    const made = await api.addTodo(trip, { text: text as string, person: who ? id(who as string) : "", due: addDays(today, due as number), version: 0 });
    if (done) await api.setTodoDone(trip, made.id, true);
  }
  for (const [text, shared, who, ...packed] of t.packing) {
    const made = await api.addThing(trip, { text, shared });
    if (who) await api.giveThing(trip, made.id, id(who));
    await sql(...packed.map((w): Statement => ["INSERT INTO packed (thing_id, user_id) VALUES (?, ?)", made.id, id(w)]));
  }
  await poll(trip, "lea", t.sunrise, {}, { lea: ["yes"], tom: ["yes"] });

  const { id: lisbon } = await api.addTrip({ name: t.lisbon, starts: "", ends: "", timeZone: "Europe/Lisbon" });
  await join(lisbon, "lea", "tom");
  for (const [title, wanted] of t.lisbonIdeas) await idea(lisbon, title as string, wanted as string[]);
  await api.addTodo(lisbon, { text: t.lisbonTodo, person: "tom", due: "", version: 0 });
  await poll(lisbon, "alex", t.lisbonDates, { dates: [weekend(90), weekend(97), weekend(111)] }, { alex: ["yes", "maybe", "yes"], lea: ["yes", "yes", "yes"] });
  await poll(lisbon, "lea", t.lisbonStay, { choices: [...t.lisbonStays] }, { lea: ["yes", "no", "yes"], tom: ["no", "no", "yes"] });
}

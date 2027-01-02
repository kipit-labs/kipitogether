# kipitrip design

What kipitrip is, what it keeps and why. What it does, and its API, are in the [README](../README.md).

## Decisions

| Question | Decision |
|---|---|
| What a trip is | a group of kipitid's, with a plan: one trip, one group. Any group can have one, dates or not |
| Who owns groups | kipitid, sent to every app by the sync they have. Their name, dates and people are changed there alone |
| Screens | kipitworld's, as every app's |
| Money, papers, photos, hikes | Spend's, Docs' and Trek's. The page asks each of them as the person, so each shows what they could open there |
| What is kept of them | the ids, and [copies of hikes](#hikes) |
| Who can join | friends with an account, and [guests](#guests) without one, by a link |
| Stack | as the other apps: one Go binary, SQLite |

**Why no server asks another.** kipitrip used to fetch the trip's money, papers and photos for its own page. Its server could
then act in Spend, Docs and Trek as anyone signed in, and each answer went through two servers. With one page for every app, the
page asks who has it. What needs two apps (a ticket read by Docs becomes an event here) is two requests of the page.

## What kipitrip stores

| Table | What |
|---|---|
| `groups`, `group_members` | what kipitid says of each group: name, dates, who is in it with what role; and its time zone, kipitrip's own |
| `events`, `event_votes` | day, start, end, title, note, place, position in the day; ideas are those on day 0 |
| `event_hikes` | the hike an event is: a copy of its route, and whose it is |
| `group_walks` | the recorded hikes shown to the trip: a copy of the track, and whose it is |
| `photo_clocks` | what to add to the times of a person's photos |
| `polls`, `poll_options`, `poll_votes` | polls of dates, of choices, and yes / no questions |
| `todos` | text, person, due day, done |
| `packing`, `packed`, `guest_packed` | what to bring: one for the group, and who brings it, or one each; who has it in their bag |
| `calendar_links` | the secret in each person's calendar link |
| `guests`, `guest_event_votes`, `guest_poll_votes`, `guest_todos` | people without an account: their name, the hash of their link's secret, what they want, answer and do |

- **Days are numbers.** An event is on day 2, not on 13 June: moving the trip moves its plan. When a trip gets shorter,
  events past its end stay, and show.
- **Times are the clock on the wall** (`09:00`) in the trip's time zone: "9:00" stays 9:00 whatever phone reads it. An
  event with a zone of its own, for a flight, may come later.
- **An idea is an event without a day**, so putting it on a day keeps its votes and note.
- **Links to the other apps** hold an id, never a copy, but for a hike. If the thing is gone or not the reader's to see, the page
  says so without its title.
- Events of a day go by time; one without a time stays where people put it. New ones go last.
- Someone who leaves keeps what they added there, without a name once their account is gone; their hikes go with the account.

## Two people editing at once

Each event, idea and to-do is saved on its own, with the version it was read at. A save over a newer version is refused
and shows the new one, keeping what was typed. Live editing is not needed for a trip of ten people.

## Polls

- A date poll has 2 to 10 ranges, each answered yes, maybe or no. A yes / no question has one answer.
- A poll of choices has 2 to 10 texts. Everyone picks all that suit them, so the group finds what most accept: a yes to
  those, a no to the others. What is chosen can then be put in the plan.
- Everyone sees who answered what. Answers can change until an editor closes the poll. A closed one can't be opened again.
- The dates picked become the group's at kipitid, which the page changes before it closes the poll: closed first, a failure
  would leave the trip without them, and nothing to press again.

## Notices

Sent for: a time or place changed when the person editing chooses to tell the others, a new poll, a nudge, a to-do due
tomorrow, a trip starting tomorrow. Never for each edit. A poll nudges once a day at most. Reminders go from
9:00 the day before, in the trip's time zone. kipitid keeps them, in everyone's one list, and rings those who want it.

## Guests

Someone without an account is on a trip through a secret link, made by an owner.

- **One link per guest**, named by the owner, not one per trip where people pick a name: one can be ended without the
  others, and nobody votes as someone else. It works on any device, so there is nothing to sign in to.
- **The secret is after the `#`**, which browsers send to no server: it is in no log, proxy or link preview. The page sends
  it as a bearer token. The database has its hash only, so the link is shown once.
- **It ends a week after the trip**, wherever its dates go, or 30 days after it was made without dates. There is no setting.
  Every link that doesn't work gets the same answer, whatever the reason.
- **What they get is a list** (`guests.View`): days, events with their places and notes, ideas, open polls with how many say
  what, their own to-dos, what to bring and who brings it, everyone's name. Not money, papers, photos or routes, nor who the
  members are elsewhere.
- **They aren't accounts**, and have tables of their own beside the members': removing one takes their votes and answers along.
  Their to-dos and what they bring stay, nobody's.
- They get no notification, and a nudge doesn't reach them.

## The calendar link

Google's and Apple's calendars read a link without signing in, so the link itself is the secret: one per person, made on
request, replaced or ended by them. It gives the trips they are in at the time it is read, and nothing once they are banned.

## Hikes

A person puts one of **their own planned hikes** of Trek's on a day. The page reads it there and sends it here.

- **The plan keeps a copy**: the route with its heights, the facts, the time to walk it at its owner's pace. Trek shows a hike to
  its owner, and some of a trip don't use Trek; the copy is for everyone in the trip, and the page says so before it is added.
- **It ends with its event**, or with its owner's account. Leaving the trip leaves it there, as everything one added.
- **Its owner brings it up to date** by opening the route: only they can read it in Trek. Walked or deleted there, it stays as it was.
- **It is what the browser sent.** kipitrip checks its shape and size, and that only its owner changes it, but doesn't ask Trek if
  it is real: a made-up one fools only the friends of who made it up.
- **A recorded hike is shown by whoever recorded it**, one at a time and after being told what the others will see: it says where
  they were, minute by minute. It must be of the trip's days. It goes when its owner stops it, leaves the trip or deletes their
  account.

## Photos

They are Docs', in the group. kipitrip keeps one thing of them: how far off each person's camera was. Its time often has no
time zone, so a wrong clock is fixed for all of one person's photos at once, those to come too. Docs keeps the camera's time, so it
can be undone. Photos are placed on a recorded hike by their time, in the page.

## Another trip

"Plan another trip" makes a group at kipitid, then fills it in one go (`usecase/plan/again.go`), once, while it is empty. Dates,
votes, tickets and routes stay behind: they are about that trip, and some are someone else's.

## Tickets and receipts

Docs reads the text of a PDF or photo. kipitrip looks for a date, times, places and a price in it (`usecase/papers`: rules in Go,
no model, nothing sent elsewhere), and the page **always** asks a person to check before making an event or an expense.
A date of the trip counts before any other in the text, and a guess between several is said to be one.

Each kind has its words (a total, VAT, a card, a till; or a seat, a booking, nights): a receipt has a total, at least two signs of
one and more than of a ticket, and a date that isn't to come. The person sees the guess as a choice, and changes it in one tap.

It was written against 8 made-up tickets and 11 made-up papers, then tried once on as many others: 52 of 56 fields of the tickets,
11 of 11 kinds, 7 of 8 shops and 7 of 8 totals, the wrong one said to be a guess. How often it is right on real ones is unknown.

# kipitrip design

Status: version 1 is built: trips, the plan, polls, to-dos, notifications, the calendar link. The rest is planned. What each version contains is in [ROADMAP.md](../ROADMAP.md).

## Decisions

| Question | Decision |
|---|---|
| Name | kipitrip ("keep it, trip"), kipitogether up to 0.12.0: too close to what all the apps do together |
| Colour | light grey `#e5e5ea`, slot 9, the last free one; near black on a light page |
| What a trip is | a shared space of kind `trip`: one trip, one space |
| Who owns spaces | kipitid, sent to the apps by the sync they already have |
| How apps reach each other | server to server, as the person, with a short pass from kipitid |
| Who can join | friends with a kipit account, and [guests](#guests) without one, by a link |
| Everyday actions | done in kipitrip; the app that owns the data stores it |
| Stack | as the other apps: one Go binary, SQLite, React with kipitidy, PWA, English and French |

## Shared spaces

### Why kipitid

kipitspend and kipitdocs each have shared spaces, with the same three roles (owner, editor, viewer) and nothing between
them. A space made twice drifts: someone is added in one and forgotten in the other. kipitid already holds people,
friendships and blocks and sends them to every first-party app, so spaces take the same road.

A new table `spaces` (id, name, kind, starts, ends, archived_at) and `space_members` (space, person, role). Kinds are
kipitspend's: `couple`, `flat`, `trip`, `other`. kipitid holds nothing else of a space: no plan, no money, no paper.

### How apps receive them

- Two events: `space.upserted`, carrying the whole space with all its members, and `space.deleted`. Whole, so applying
  one twice or late gives the right result. The snapshot gets `spaces` and the ids of the deleted ones.
- A restricted app gets a space only with the members who may sign in to it.
- An app says it knows spaces with a parameter of its own (`&spaces=1`), not a longer `with`: today's kipitid compares
  `with` to exactly `blocks`, so `with=blocks,spaces` would turn blocks off on a kipitid not upgraded yet. As for
  blocks, knowing spaces is part of the epoch, so an app that upgrades takes a snapshot.
- Writes go to kipitid with the acting person, then the app pulls before it answers, as friendships do.

### Rules

- An owner adds their own friends, never someone blocked either way. Anyone may leave.
- The last owner names another before leaving. If their account is deleted, the oldest editor becomes owner, then the
  oldest viewer.
- **Archiving** folds a space away everywhere and can be undone.
- **Deleting never deletes content.** On `space.deleted` each app keeps its part as a space of its own, with the members
  it had. Money and papers are deleted in their own app, on purpose, one app at a time.
- A space missing from a snapshot is kept: only the ids listed as deleted count. Restoring an old kipitid backup must
  not empty the apps.
- Someone removed loses access in each app at its next sync: seconds with the poke, five minutes at worst. In kipitspend
  they stay as a guest by name, so balances still add up.

### In each app

Each app keeps its own space id and gets a nullable, unique `kipitid_space`. Existing spaces stay as they are; an owner
can connect one, which creates it at kipitid with the same members. Two spaces that already exist in two apps are not
merged automatically: which entry belongs where is a person's decision.

An app without kipitid keeps its local spaces. That holds for kipitrip too: alone, it plans trips and shows no cards.

A new space appears in an app's switcher only once it is used there, so a trip nobody spends on doesn't clutter
kipitspend. kipitspend takes the currency of whoever created the space, changeable until the first entry.

## Apps asking each other

kipitrip shows money left, tickets and hikes. It must show each person only what they could open themselves.

1. A person opens a trip. kipitrip's server asks kipitid for a pass: this person, for kipitspend, to read.
2. kipitid checks that kipitrip may call kipitspend, that the person may use kipitspend and isn't banned, and that the
   kipitid session they signed in to kipitrip with is still alive.
3. It answers with a signed token (5 minutes, for kipitspend only, naming the person and kipitrip) and kipitspend's
   address, so there is no address to configure twice.
4. kipitspend checks the signature, then answers through the same use cases and space rules as its own pages.

- **Only a few routes accept a pass**, under `/api/world/v1/`, separate from the app's own API, which can go on changing.
  They are thin, like the MCP tools.
- **Read and write are separate scopes**, granted per pair of apps by whoever runs the server.
- A pass has its own type and audience, so it can't be used as an ID token, nor the other way round.
- Passes live in memory only.
- **kipitrip answers them too** (`delivery/http/world.go`, `usecase/cards`): the trips of a person, a trip's card and a
  hike's, for kipitchat to show under a link to one; a poll's, and the person's answers to it, the only thing another app
  may change. Asking, closing and nudging stay here. A trip the person isn't in is a 404, as on its own pages.

**Alternatives.** The browser calling each app directly: other sites' cookies are blocked more and more, and every app
would open to cross-site calls. One shared secret between apps: any app could then be anyone, anywhere, with nothing
naming who called. MCP tokens: they need a person's consent per agent and are made for reading by an AI.

**The risk.** If kipitrip's server is taken over, it can act as the people signed in to it, in the apps and scopes it
was granted. That is wider than today, where an app's secret reaches friendships only. The limits: scopes per pair, a
live session, five minutes, and each write recorded with the calling app. This part gets a security review before any
release.

## What kipitrip stores

| Table | What |
|---|---|
| `trips`, `trip_members` | the space (its id at kipitid, if it is there), its dates and time zone, who is in it |
| `events`, `event_votes` | day, start, end, title, note, place, position in the day; ideas are those on day 0 |
| `event_hikes` | the hike an event is: a copy of its route, and whose it is |
| `trip_walks` | the recorded hikes shown to the trip: a copy of the track, and whose it is |
| `photo_clocks` | what to add to the times of a person's photos |
| `polls`, `poll_options`, `poll_votes` | polls of dates, of choices, and yes / no questions |
| `todos` | text, person, due day, done |
| `packing`, `packed`, `guest_packed` | what to bring: one for the group, and who brings it, or one each; who has it in their bag |
| `push_subscriptions` | for notifications, as kipitfit and kipitchat |
| `calendar_links` | the secret in each person's calendar link |
| `guests`, `guest_event_votes`, `guest_poll_votes`, `guest_todos` | people without an account: their name, the hash of their link's secret, what they want, answer and do |

- **A trip has its own id**, and a nullable `kipitid_space`. One made while connected, by someone linked to kipitid, is
  kipitid's: its name, dates and members are written there, then pulled. Any other is the app's own, under the same rules
  (the `spaces` package). When kipitrip leaves kipitid, all of them become its own; coming back doesn't link them again.
- **Days are numbers.** An event is on day 2, not on 13 June: moving the trip moves its plan. When a trip gets shorter,
  events past its end stay, and show.
- **Times are the clock on the wall** (`09:00`) in the trip's time zone: "9:00" stays 9:00 whatever phone reads it. An
  event with a zone of its own, for a flight, comes later.
- **An idea is an event without a day**, so dragging one to a day keeps its votes and note.
- **Links to the other apps** hold an id, never a copy, but for a [hike](#hikes). The title and amount are asked for when shown. If
  the thing is gone or not visible to the reader, the link says so without its title.
- Events of a day go by time; one without a time stays where people put it. New ones go last.
- Roles: a viewer reads, votes and ticks their own to-dos and says what they bring, an editor changes the plan, an owner runs the trip.
- Deleting a trip deletes its space at kipitid and its plan here. One deleted in another app stays here, as a trip of
  kipitrip's own, with the members it had.

### Two people editing at once

Each event, idea and to-do is saved on its own, with the version it was read at. A save over a newer version is refused
and shows the new one, keeping what was typed. An open page refreshes when it regains focus and every 30 seconds. Live editing is not needed
for a trip of ten people.

### Polls

- A date poll has 2 to 10 ranges, each answered yes, maybe or no. A yes / no question has one answer.
- A poll of choices has 2 to 10 texts. Everyone picks all that suit them, so the group finds what most accept: a yes to
  those, a no to the others. What is chosen can then be put in the plan. Other apps don't get these polls yet: a kipitchat
  that doesn't know them would show the question many times.
- Everyone sees who answered what. Answers can change until an owner or editor closes the poll.
- Closing a date poll sets the trip's dates at kipitid, for every app. Events already on a day keep their place in the
  trip: day 2 stays day 2. A closed poll can't be opened again: ask a new one.

### Notifications

Sent for: a time or place changed when the person editing chooses to tell the others, a new poll, a nudge, a to-do due
tomorrow, a trip starting tomorrow. Never for each edit. A poll nudges once a day at most. Reminders go from
9:00 the day before, in the trip's time zone. Each browser turns notifications on for itself; there is no setting per kind.

### Without signal

The app keeps the list of trips and each plan opened, in the browser's storage, and shows when they were saved. It turns to
them when the server doesn't answer within 5 seconds, or answers with an error of its own. Version 1 only reads without
signal; it says so instead of pretending to save. Signing out erases it all.

### Guests

Someone without an account is on a trip through a secret link, made by an owner.

- **One link per guest**, named by the owner, not one per trip where people pick a name: one can be ended without the
  others, and nobody votes as someone else. It works on any device, so there is nothing to sign in to.
- **The secret is after the `#`**, which browsers send to no server: it is in no log, proxy or link preview. The page sends
  it as a bearer token. The database has its hash only, so the link is shown once.
- **It ends a week after the trip**, wherever its dates go, or 30 days after it was made without dates. There is no setting.
  Every link that doesn't work gets the same answer, whatever the reason.
- **What they get is a list** (`guests.View`): days, events with their places and notes, ideas, open polls with how many say
  what, their own to-dos, what to bring and who brings it, everyone's name. Not money, papers, photos or routes, nor who the members are elsewhere.
- **They aren't accounts**, and have tables of their own beside the members': no account page, sync or admin list knows
  them, and removing one takes their votes and answers along. Their to-dos and what they bring stay, nobody's.
- They get no notification, and a nudge doesn't reach them.

### The calendar link

Google's and Apple's calendars read a link without signing in, so the link itself is the secret: one per person, made on
request, replaced or ended by them. It gives the trips they are in at the time it is read, and nothing once they are banned.


### Cards

Each card loads on its own, with a 2 second limit. An app that is down, slow or not installed shows a short line or
nothing; the plan never waits for it.

The budget is the first (`internal/infrastructure/apps`, `usecase/money`). Whoever runs kipitid picks the apps' client ids, so
each app kipitrip may call says which it is (`GET /api/world/v1/app`). Nothing shows without kipitspend, for a trip of
kipitrip's own, or for someone who may not use it; one line does when it doesn't answer, or when kipitid no longer vouches
for the person, who signs in again. An expense gets 10 seconds rather than 2, and a key, so trying again never adds it twice.

## Photos and the hike

- kipitdocs stores them, in the trip's space, apart from papers: not read for text, not in "to sort". The album is here
  (`usecase/photos`, `features/photos`); kipitdocs has no page of it yet.
- kipitchat adds to it too, straight to kipitdocs: it gets the trip's space from here (`/api/world/v1/trips`).
- "Add a photo or file" can't know a plain picture before it is read, so it is a paper first. Said to be a photo, kipitdocs makes
  it one without it being sent again, and bins the paper.
- The page sends them one after the other, from `uploads.ts` rather than a component: they go on on other pages.
- They are sent through kipitrip's server as a stream, never held whole in memory. So are videos, in pieces of 8 MB that
  kipitdocs puts together (`usecase/photos/videos.go`, `uploads.ts`): straight to kipitdocs, a browser would need a sign-in there.
  The sender's browser asks where a video is and goes on from there, so a lost signal, a pause or a closed app costs one piece.
- **A video is never converted**: ffmpeg takes more memory than all the apps together. The sender's browser draws its picture, and
  one that can't play it offers the download. Playing asks for parts of the file (`Range`), passed on to kipitdocs.
- kipitdocs reads the time taken and place from each photo. **Place on a hike comes from the time**: the track in
  kipitrek says where the walker was. GPS is used only when there is no track.
- **A recorded hike is shown by whoever recorded it** (`usecase/hikes/walks.go`, kipitrek's `/api/world/v1/walks`), one at a
  time and after being told what the others will see: it says where they were, minute by minute. Only hikes started on the
  trip's days are offered. It is a copy, as a planned hike's, since the others can't ask kipitrek for it; it goes when its
  owner stops it, leaves the trip or deletes their account.
- The photos are placed in the browser (`features/photos/walks.ts`), between the two points around their time; one taken
  before the start or after the end isn't on the hike.
- A photo's time often has no time zone; the trip's is used. A wrong clock is fixed for all of one person's photos at
  once, those to come too. kipitrip keeps the difference and kipitdocs the camera's time, so it can be undone.
- Members see places. Shared copies and downloads by link have them removed.

## The recap

- **Nothing of it is kept**: the cards are worked out in the browser (`features/recap/recap.ts`) from what the trip's pages
  already read, so they follow what is added late, such as photos.
- Only what the apps know for sure is said. A planned hike isn't counted as walked, and who added an event or paid an expense
  isn't known here. What each did is in the order of the names: it is no contest.
- Two friends who recorded the same hike walked it once: of hikes at the same time, the longest counts.
- **The picture is drawn in the browser** (`picture.ts`) and sent nowhere. It is made for strangers, so what says who, where or how
  much is off at first, and its file isn't named after the trip.
- **Another trip** is a copy made in one go by the server (`usecase/plan/again.go`). Dates, votes, tickets and routes stay behind:
  they are about that trip, and some are someone else's. Its owners come as editors.

## Hikes

A person puts one of **their own planned hikes** of kipitrek on a day (`usecase/hikes`, kipitrek's `/api/world/v1/hikes`).
Nobody can add someone else's, nor one already walked.

- **The plan keeps a copy**: the route with its heights, the facts, the time to walk it at its owner's pace. A pass is for one
  person who uses kipitrek, and some of a trip don't; the copy is for everyone in the trip, and the sheet says so before
  it is added. It also shows when kipitrek is down, and on a phone without signal.
- **It ends with its event**, or with its owner's account. Leaving the trip leaves it there, as everything one added.
- **Its owner brings it up to date** by opening the route: only they can be asked for. Walked or deleted in kipitrek, it stays
  as it was.
- The end of the walk is its start and that time, without breaks, and the dark is the end of civil twilight where the hike
  is. Both are worked out in the browser.
- **The map's background comes from CARTO**, as in kipitrek: it sees the address of who looks, and about where. It is the
  only other site the pages ask. Without it, the route's shape shows.

## Tickets

kipitdocs already reads the text of a PDF or photo. kipitrip looks for a date, times, places and a price in it, and
**always** asks a person to check before making an event (`usecase/papers`: rules in Go, no model, nothing sent elsewhere).
A date of the trip counts before any other in the text, and a guess between several is said to be one.

It was written against 8 made-up tickets, then tried once on 8 others: 6 were wholly right, and 52 of 56 fields. How
often it is right on real ones is unknown.

Receipts are read the same way, from the same button (`usecase/papers/receipt.go`). Each kind has its words (a total, VAT, a card,
a till; or a seat, a booking, nights): a receipt has a total, at least two signs of one and more than of a ticket, and a date
that isn't to come. The person sees the guess as a choice, and changes it in one tap. Against 11 made-up papers, then once on 11
others: 11 kinds, 8 of 8 dates, 7 of 8 shops and 7 of 8 totals, the wrong one said to be a guess. Real ones are untested. If
that isn't enough, a model asked with the operator's own key may be an option, off by default.

One paper makes one expense at most: its key is the same as an expense or as a ticket's price.

The event keeps the id of its paper, which only kipitdocs can open: someone who may not see it there gets no link. The
price goes in the budget first, with a key, then the event in the plan: trying again adds neither twice.

## Order of the work

Each step can be released alone and is useful alone.

| # | Repo | Work |
|---|---|---|
| 1 | kipitdocs | record who added each document |
| 2 | kipitid | spaces: tables, events, snapshot, writes, `client`, fake kipitid for tests |
| 3 | kipitrip | version 1 |
| 4 | kipitid | passes between apps, with a security review |
| 5 | kipitspend, kipitdocs | take kipitid's spaces, then the `/api/world/v1/` routes |
| 6 | kipitrip | budget, expense and paper cards |
| 7 | kipitdocs, kipitrek, kipitrip | photos, the hike, the recap |

**Why kipitrip takes spaces before kipitspend and kipitdocs:** it is new and has no data to lose. A mistake in the
spaces is found there, not on people's money and papers.

## How it is tested

- The rules of spaces live once in the kipitid repo, with a test suite each app's storage must pass, as friendships and
  blocks have.
- kipitid's `clienttest` fake gains spaces and passes, so each app tests without a real kipitid.
- One end-to-end test runs a real kipitid with kipitrip and kipitspend: make a trip, add someone, remove them, check
  both apps refuse them.
- Passes: wrong app, wrong scope, expired, banned person, ended session, ID token used as a pass. All refused.
- Every spaces migration in kipitspend and kipitdocs is tried on a copy of a real database before release.

## To settle before building

1. **How long a kipitid session lasts compared to an app's.** If it ends first, cards stop working until the person signs
   in again; the instant redirect may hide this. To try in step 4.
2. **Can kipitrip's server reach the other apps by their public address** from inside a home network? If not, a setting
   gives the internal one. Without HTTPS, that is only for a private network the hoster trusts.
3. **Chat.** One community per trip is too heavy. A group conversation tied to the space fits better, and kipitchat has
   only one-to-one ones today.

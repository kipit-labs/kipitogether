<p align="center"><img src="docs/icon.svg" alt="" width="96"></p>

<h1 align="center">kipitrip</h1>

<p align="center">
  <b>The days, the ideas, who does what: the Trip of kipit.</b>
</p>

One Go binary with SQLite. It has no screens: people use it in kipitworld, which is every kipit app's, and sign in at
[kipitid](https://github.com/kipit-labs/kipitid), which has everyone's account, friends and groups. Part of
[kipit-labs](https://github.com/kipit-labs). The image is `ghcr.io/kipit-labs/kipitrip`.

- **The plan** of a group's trip, day by day, and ideas to vote on and put on a day. Move the trip and day 2 stays day 2.
- **Polls**: dates (yes, maybe, no), choices (all those that suit one) or a yes / no question.
- **To-dos** with a person and a day, and **the packing list**: what one brings for everyone, and what each brings.
- **Tickets and receipts**: it says what a paper Docs has read is, and what to put in the plan or in Spend from it.
- **Hikes** of Trek's in the plan, and those recorded during the trip, for everyone on it to see.
- **Guests** without an account, each with a link of their own: they see the plan, vote, answer and say what they bring.
- **A calendar link** for Google Calendar, Apple Calendar and the others.
- **Notices** for what can't wait only: a changed time, a new poll, a nudge, what is tomorrow.

[docs/design.md](docs/design.md) says why it is built so.

## Quick start

kipitrip runs with kipitid. Give it a client there (kipitid's README, "Clients"), with `<kipitrip's address>/api/kipitid/poke`
as its poke URL, let kipitworld do everything in it (Sign-in › Manage apps › "Use other apps", *Everything*), and run the image
with the client's id and secret (`docker-compose.yml`). Only kipitworld and kipitid need to reach it: don't put it on the
internet.

## Configuration

Environment variables:

| Variable | Default | What |
|---|---|---|
| `KIPITRIP_ADDR` | `:8080` | Listen address. |
| `KIPITRIP_DATA_DIR` | `/data` | Holds `kipitrip.db`. Local disk only, never NFS/SMB. [Back it up](#backups). |
| `KIPITRIP_LOG_LEVEL` | `info` | `debug`, `info`, `warn` or `error`. |
| `KIPITRIP_OIDC_ISSUER` | required | kipitid, e.g. `https://id.example.com`. |
| `KIPITRIP_OIDC_CLIENT_ID`, `KIPITRIP_OIDC_CLIENT_SECRET` | required | kipitrip's client there. |

## Who sees what

A trip is a group of kipitid's, and its members' alone: a *viewer* reads, votes, answers, ticks their own to-dos and says what
they bring, an *editor* changes the plan, an *owner* also invites guests. Who is in it is kipitid's to say: kipitrip follows
within a second. A group deleted at kipitid is deleted here **with its whole plan**.

**A guest's link** works without signing in, so whoever has it is that guest: they see the trip's plan, with its places and
notes, vote, answer, tick off their own to-dos, and say what they bring and have packed. Never money, papers, photos, routes, or
the members' accounts. An owner makes one per guest, which ends a week after the trip (30 days after it was made, without
dates), when a new one is made, or when the guest is removed, with their votes and answers.

**The calendar link** works without signing in too: whoever has it reads that person's trips. A new one ends the one before. A
calendar service reads it from its own servers: kipitworld must be reachable from the internet for Google's.

**A hike** put in the plan is a copy of its owner's in Trek, for everyone on the trip, until it is taken out. A hike recorded
during the trip shows **where that person was at each time**: only they can show it, and they or an owner stop it.

## Upgrading from 0.x

kipitrip had accounts and pages of its own before 1.0. The first start of 1.0 gives every person and trip the id they have at
kipitid, makes there the trips that were kipitrip's alone, and deletes passwords, sessions, invites and the audit log. Someone who
never linked their account to kipitid has no way in any more; what they added to trips stays. The links of guests and calendars
made before don't open any more: make new ones. **Back up first**: it can't be undone, but for the copy it leaves beside the
database (`kipitrip.db.pre-migrate-…`).

Until 0.12 it was kipitogether. Its database, `kipitogether.db`, is renamed on the first start; its `KIPITOGETHER_*` settings don't
count any more: name them `KIPITRIP_*`.

## Backups

Everything is in one file, `kipitrip.db` in `KIPITRIP_DATA_DIR`. Copy it while it runs with
`sqlite3 kipitrip.db "VACUUM INTO 'copy.db'"`. It holds the calendar links: keep the copies private.

## Architecture

Clean architecture: dependencies point inward, `domain` has no framework imports. depguard in `.golangci.yml`
enforces the layers.

```
cmd/kipitrip/              composition root: wire(), the HTTP server
internal/
  domain/                  entities, repository ports, coded errors, the clock
  usecase/trips/           a trip: its plan as a whole, its time zone, the cameras that are off
  usecase/plan/            events, ideas, votes, to-dos, the packing list, polls
  usecase/hikes/           the hikes of the plan, and those recorded during the trip
  usecase/papers/          what a ticket or a receipt says
  usecase/guests/          people on a trip without an account, and what they get of it
  usecase/calendar/        each person's calendar link
  usecase/cards/           a trip, a hike or a poll in a few words
  usecase/reminders/       what is told the day before
  infrastructure/
    sqlite/                bun models, repositories, goose migrations
    kipitid/               what kipitid is told
  delivery/http/           handlers
  config/                  KIPITRIP_* settings
  ids/                     ULIDs
```

What every kipit app is the same in, its people, friends, groups and who asks, is `client/backend` of kipitid.

## API

JSON over HTTP, as a person: with a pass kipitid signed for kipitworld. Ids of people and groups are kipitid's; `{group}` is the
trip. One the person isn't in answers `404 not_found`; what one's role there doesn't allow, `403 forbidden_role`. Saving over a
newer version is `409 changed_since`. Days are `YYYY-MM-DD`, times `HH:MM` on the clock on the wall there. Errors are
`{"error", "code", "params"}`.

| Method | Path | Least role | Does |
|---|---|---|---|
| GET | `/api/groups/{group}` | viewer | The whole trip: `{id, name, starts, ends, timeZone, archivedAt?, role, members, guests, events, todos, packing, polls}`. |
| PATCH | `/api/groups/{group}` | editor | `{timeZone}`. Its name, dates and people are changed at kipitid. |
| POST | `/api/groups/{group}/again` | editor | Fills a new trip from another one: `{from, todos, ideas, packing, plan}`. `409 trip_not_new` once it has something in it. |
| POST | `/api/groups/{group}/events` | editor | Adds an event, or an idea on day 0; `paper` is the ticket it comes from. |
| PUT DELETE | `/api/groups/{group}/events/{id}` | editor | Changes or moves it, telling the others with `tell`; deletes it. |
| PUT DELETE | `/api/groups/{group}/events/{id}/vote` | viewer | Votes for an idea; takes the vote back. |
| POST | `/api/groups/{group}/todos` | editor | Adds a to-do. |
| PUT DELETE | `/api/groups/{group}/todos/{id}` | editor | Changes it; deletes it. |
| PUT | `/api/groups/{group}/todos/{id}/done` | editor, or its person | Ticks it: `{done}`. |
| POST | `/api/groups/{group}/packing` | editor | Adds something to bring: `{text, shared}`, one for the group when shared, else one each. |
| DELETE | `/api/groups/{group}/packing/{id}` | editor | Deletes it. |
| PUT | `/api/groups/{group}/packing/{id}/person` | editor | Says who brings what is shared: `{person}`, empty for nobody. It is then in no bag. |
| PUT | `/api/groups/{group}/packing/{id}/mine` | viewer | Brings it oneself, or no more: `{mine}`. `409 thing_taken` when someone else does. |
| PUT | `/api/groups/{group}/packing/{id}/packed` | viewer | Says it is in one's bag: `{packed}`; an editor, in the bag of who brings it. |
| POST | `/api/groups/{group}/polls` | editor | Asks: a `{question}` of yes or no, or with 2 to 10 `dates`, ranges of days, or `choices`, texts. |
| PUT | `/api/groups/{group}/polls/{id}/answers` | viewer | One's answers, `{<option>: "yes" \| "maybe" \| "no" \| ""}`, `""` to take one back. `409 poll_closed`. |
| POST | `/api/groups/{group}/polls/{id}/close` | editor | Closes it, with the option picked as `{choice}`, if any. The trip's dates are changed at kipitid, before. |
| POST | `/api/groups/{group}/polls/{id}/nudge` | editor | Tells those who haven't answered again, once a day. |
| DELETE | `/api/groups/{group}/polls/{id}` | editor | Deletes it. |
| GET | `/api/groups/{group}/card` | viewer | The trip in a few words: who is in it, what is next, its hikes, the polls still open. |
| GET | `/api/groups/{group}/hikes/{event}/card` | viewer | A hike of the plan, with its `outline`, its track thinned to draw small. |
| GET | `/api/groups/{group}/polls/{id}/card` | viewer | A poll as that person sees it: how many say what, their own answers, and the names of who is `waiting`ed for. |
| POST | `/api/groups/{group}/papers/read` | viewer | `{text}`, as Docs read it: the `kind` it seems to be (`receipt`, `ticket`, or none for anything else) and what it says as each: `ticket` `{kind, from, to, place, date, starts, ends, price, currency, unsure}`, `receipt` `{shop, date, total, currency, unsure}`. Nothing is kept. |
| POST | `/api/groups/{group}/hikes` | editor | `{hike, day, starts, ends}`: puts one of the person's in the plan. `hike` is Trek's, with its `track`, segments of `[lon, lat, height?]`. |
| GET PUT | `/api/groups/{group}/events/{id}/hike` | viewer; its owner | An event's hike; brings it up to date. |
| GET | `/api/groups/{group}/events/{id}/hike.gpx` | viewer | The same, as a GPX file. |
| GET | `/api/groups/{group}/walks` | viewer | The recorded hikes shown to the trip. |
| GET | `/api/groups/{group}/walks/{id}` | viewer | One of them with its `track`, segments of `[lon, lat, seconds since the start, meters from the start]`. |
| PUT DELETE | `/api/groups/{group}/walks/{id}` | editor; its person, or an owner | Shows one's own to the trip, as Trek gives it; stops. `walk_not_during`, `walks_full`. |
| GET | `/api/groups/{group}/photo-clocks` | viewer | `{<person>: minutes}` to add to the times of each one's photos. |
| PUT | `/api/groups/{group}/photo-clocks/{person}` | that person, or an owner | `{minutes}`, a day at most either way (`invalid_clock`). |
| POST | `/api/groups/{group}/guests` | owner | Adds a guest `{name}`: `{id, token}`, the secret of their link, given this once. `guest_trip_over` a week after the trip. |
| POST | `/api/groups/{group}/guests/{id}/link` | owner | Another one for them, the same way; the one before stops working. |
| DELETE | `/api/groups/{group}/guests/{id}` | owner | Removes them, with their votes and answers. |
| GET POST DELETE | `/api/me/calendar` | | One's calendar link `{token}`, `""` for none; a new one; none. |

Without a pass, for who has the secret:

| Method | Path | Does |
|---|---|---|
| GET | `/api/public/guest` | The trip as that guest sees it. The secret goes as `Authorization: Bearer`. `404 guest_link_over` for any that doesn't work. |
| PUT DELETE | `/api/public/guest/events/{id}/vote` | Votes for an idea; takes the vote back. |
| PUT | `/api/public/guest/todos/{id}/done` | Ticks a to-do of theirs: `{done}`. |
| PUT | `/api/public/guest/packing/{id}/mine` `…/packed` | As a member's, for what they bring. |
| PUT | `/api/public/guest/polls/{id}/answers` | Their answers, by option. |
| GET | `/api/public/calendar/{token}.ics` | The trips of whose link it is. |

And those of every kipit app's: `/api/health` (204 when up), `/api/kipitid/poke`, `/api/world/v1/app` (`{app: "kipitrip"}`).

## Development

`make test`, `make lint`, `make build` (binary in `bin/`), `make docker`. `make cover` runs every Go test with the race
detector and fails under `COVERAGE_FLOOR`. Its screens, and the browser tests of both, are in kipitworld. Rules for contributors
(and coding agents) are in [AGENTS.md](AGENTS.md).

## License

MIT.

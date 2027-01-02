<p align="center"><img src="web/public/icon.svg" alt="" width="96"></p>

<h1 align="center">kipitrip</h1>

<p align="center">
  <b>Keep the trip together.</b><br>
  Plan a trip with friends in one place: the dates, the days, the ideas, who does what.
</p>

<p align="center">
  <a href="https://kipit-labs.github.io/kipitrip/">Website</a> ·
  <a href="https://kipit-labs.github.io/kipitrip/demo/">Demo</a> ·
  <a href="#quick-start">Quick start</a> ·
  <a href="docs/design.md">Design</a> ·
  <a href="ROADMAP.md">Roadmap</a>
</p>

One Go binary with SQLite and the React app embedded, self-hosted, installed as a PWA on phones and desktops. Invite-only
unless you open registration, English and French.

**Status: version 1 is built**, and kipitspend's budget, kipitdocs's tickets, receipts and photos and kipitrek's hikes are in the trip, with the photos where they were taken, and a recap once it is over. Next: the recap of the year. See the [roadmap](ROADMAP.md).

- **Trips**, with dates or without them yet. Members are owners, editors or viewers.
- **Polls**: dates (yes, maybe, no), choices (all those that suit one) or a yes / no question. Closing a date poll sets the trip's dates.
- **The plan**, day by day, and ideas to vote on and drag onto a day. Move the trip and day 2 stays day 2.
- **To-dos** with a person and a day.
- **The packing list**: what one brings for the group, with who, and what everyone brings, each ticking their own.
- **Today**: what is on now and what is next, readable without signal.
- **The budget**, with [kipitspend](https://github.com/kipit-labs/kipitspend): what is left, what you owe, and an expense added without leaving the trip.
- **Notifications** for what can't wait only: a changed time, a new poll, a nudge, what is tomorrow.
- **Guests** without an account, each with a link of their own: they see the plan, vote, answer and say what they bring.
- **A calendar link** for Google Calendar, Apple Calendar and the others.

## Screenshots

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/desktop-dark.png">
  <img alt="A trip's plan on a desktop: three days side by side, and the ideas with their votes beside them" src="docs/screenshots/desktop-light.png">
</picture>

<table>
  <tr>
    <td width="25%"><picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/today-dark.png">
  <img alt="Today on a phone: what is on now, then the day hour by hour" src="docs/screenshots/today-light.png">
</picture></td>
    <td width="25%"><picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/plan-dark.png">
  <img alt="The plan on a phone: a day's events, with the ideas under them" src="docs/screenshots/plan-light.png">
</picture></td>
    <td width="25%"><picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/poll-dark.png">
  <img alt="A date poll: each range of days with who said yes, maybe or no" src="docs/screenshots/poll-light.png">
</picture></td>
    <td width="25%"><picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/to-dos-dark.png">
  <img alt="The to-dos, each with its person and its day" src="docs/screenshots/to-dos-light.png">
</picture></td>
  </tr>
  <tr>
    <td align="center"><sub>Today: now, and what is next</sub></td>
    <td align="center"><sub>The plan, day by day</sub></td>
    <td align="center"><sub>Find the dates together</sub></td>
    <td align="center"><sub>Who does what, and by when</sub></td>
  </tr>
</table>

## Quick start

```sh
docker compose up --build
docker compose logs kipitrip | grep setup_token
```

Open http://localhost:8080, paste the setup token and create the admin account. Admin pages need a second factor:
set `KIPITRIP_SECRET_KEY` for authenticator apps, or use a passkey. Invite people from **People**, in the admin's menu:
each invite is a link that works once, for 7 days. Set `KIPITRIP_REGISTRATION_ENABLED=true` to let anyone sign up.

**Planning with others needs [kipitid](https://github.com/kipit-labs/kipitid)**, which keeps who is friends with whom: an
owner adds their friends to a trip. Without it, kipitrip plans trips for one person.

For development, run `make dev-api` and `make dev-web` side by side, then open http://localhost:5173 (Vite proxies `/api`
to the Go server on :8080). The setup token is in the `make dev-api` output.

## Configuration

Environment variables, all optional:

| Variable | Default | What |
|---|---|---|
| `KIPITRIP_ADDR` | `:8080` | Listen address for the app and API. |
| `KIPITRIP_DATA_DIR` | `/data` | Holds `kipitrip.db`. Local disk only, never NFS/SMB. [Back it up](#backups). |
| `KIPITRIP_LOG_LEVEL` | `info` | `debug`, `info`, `warn` or `error`. |
| `KIPITRIP_APP_URL` | `http://localhost:<port>` | Public URL, used in invite links. Passkeys are bound to its host name: they need HTTPS (or localhost). |
| `KIPITRIP_COOKIE_SECURE` | `true` with an `https://` app URL | Secure `__Host-` session cookie and HSTS. Set `false` only to test over plain HTTP. |
| `KIPITRIP_REGISTRATION_ENABLED` | `false` | `true` lets anyone create an account once the admin exists; invites work either way. |
| `KIPITRIP_SETUP_TOKEN` | random | Token required to create the first admin, instead of the one printed in the logs. |
| `KIPITRIP_SECRET_KEY` | none | Any long random string, sealing the authenticator apps' keys in the database. Keep it: changing it breaks the authenticator apps turned on. |
| `KIPITRIP_ADMIN_MFA` | `true` | `false` lets admins without a second factor use the admin pages; admins with one still pass it. Logged at start. Weaker: the password of an admin without one is then all an attacker needs. Signing in with kipitid, `KIPITID_ADMIN_MFA` there says whether an admin without one is an admin here at all, so the stricter of the two holds. |
| `KIPITRIP_AUDIT_RETENTION_DAYS` | `365` | How many days the audit log is kept. Older events are deleted for good, once a day, but each account's last sign-in. `0` keeps it for ever. `leave-kipitid` follows it too: run it with the same setting. |
| `KIPITRIP_REAL_IP_HEADER` | none | Header a reverse proxy puts the client IP in (`CF-Connecting-IP`, `X-Forwarded-For`). Needs `KIPITRIP_TRUSTED_PROXIES`. |
| `KIPITRIP_TRUSTED_PROXIES` | none | Comma-separated CIDRs or IPs allowed to set that header. |
| `KIPITRIP_SMTP_HOST` | none | The SMTP server: invites are emailed, "Forgot password?" mails a reset link, and a new email address is confirmed by a link sent to it. Unset, no email at all: a new address is taken at once. |
| `KIPITRIP_SMTP_PORT`, `KIPITRIP_SMTP_SECURITY` | `587`, `starttls` | `starttls`, `tls` or `none` (a relay on the same network, never with a password). |
| `KIPITRIP_SMTP_USERNAME`, `KIPITRIP_SMTP_PASSWORD` | none | The sign-in, if the server wants one. |
| `KIPITRIP_SMTP_FROM` | none | The sender, e.g. `kipitrip <trips@example.com>`; required with a host. |
| `KIPITRIP_OIDC_ISSUER` | none | An OpenID Connect provider to sign in at, e.g. kipitid's `https://id.example.com`. |
| `KIPITRIP_OIDC_CLIENT_ID`, `KIPITRIP_OIDC_CLIENT_SECRET` | none | kipitrip's client at the provider. Register `<APP_URL>/api/auth/oidc/callback` as its redirect URI, `<APP_URL>/` as its post-logout one and, at kipitid, `<APP_URL>/api/kipitid/poke` as its poke URL. |
| `KIPITRIP_LOCAL_LOGIN` | `true` | `false` makes the provider the only way in. Needs an issuer. |

**Push** needs no setting: its keys are made on first use and kept in the database. Browsers allow it over HTTPS (or
localhost); on iPhone, in the app added to the home screen. Each person turns it on per browser, on their account page.
Only the push services of Apple, Google, Mozilla and Microsoft are accepted. They carry each notification encrypted.

**The calendar link** works without signing in, so whoever has it reads that person's trips. A new link ends the one
before. A calendar service reads it from its own servers: kipitrip must be reachable from the internet for Google's.

**A guest's link** works without signing in, so whoever has it is that guest: they see the trip's plan, with its places and
notes, vote, answer, tick off their own to-dos, and say what they bring and have packed. Never money, papers, photos, routes, or the members' accounts. An owner
makes one per guest, which ends a week after the trip (30 days after it was made, without dates), when a new one is made,
or when the guest is removed, with their votes and answers.

**Without signal**, the trips opened before stay readable in the browser that opened them, until sign-out.

## Accounts

Sign-in, invites, passkeys, authenticator apps, sessions, members and the audit log are kipitid's shared accounts module,
as in every kipit app. The People page leads to the audit log: the sign-ins, failures and admin actions of the last year
(`KIPITRIP_AUDIT_RETENTION_DAYS`), to filter.

**With kipitid.** When the issuer is kipitid, a person's name, language, picture, bans, sign-outs and deletion come from
it, and so do friends and blocks: kipitrip pulls its changes at start, every 5 minutes and when kipitid pokes it.
Whoever signs in there has their password, second factors and admin rights there. Unfriending or blocking someone doesn't
take either of you off the trips you share.

**A trip is a shared space of kipitid's**: its name, dates and members are kept there, so the other kipit apps can use the
same ones later. This needs kipitid 0.15.0 or later. The plan, polls and to-dos stay in kipitrip. Deleting a
trip here deletes its space at kipitid; one deleted there keeps its plan here.

kipitid tells the others of a trip kept there of a poll to answer, and again on a nudge, in the one list of notifications it
keeps for every kipit app (kipitworld shows it), until it is closed. It rings those who turned that on in kipitworld, and
kipitrip's own pushes go to the others only; those of a changed time, a to-do due tomorrow and a trip starting tomorrow stay
kipitrip's.

kipitrip can wear kipitid's theme (0.12.0 or later): "Use this server's theme" on kipitrip, in Admin › Apps at
kipitid. Off, or alone, it has its own.

Once kipitid's sync wrote its database, kipitrip starts connected to kipitid only, until it leaves it.

### The budget

A trip kept at kipitid shows its money in kipitspend, once an admin of kipitid lets it: Sign-in › Manage apps › kipitrip ›
"Use other apps", kipitspend: *See*, or *See and change* to add expenses too. Nothing is set here. Each person sees what they
could open in kipitspend, and what is there stays there. Needs a kipitid and a kipitspend that know
[passes](https://github.com/kipit-labs/kipitid#passes).

### Tickets and receipts

A trip kept at kipitid shows its papers in kipitdocs the same way: "Use other apps", kipitdocs: *See and change* to add
some too. A photo or file (PDF, JPEG or PNG, 50 MB at most) goes through kipitrip to kipitdocs, which keeps it and reads its
text. kipitrip then tells what it is: a receipt makes an expense of its shop, date and total, a ticket an event of its day,
times, places and price, and anything else is only kept. A person checks it, or says it is something else, before it counts.
Expenses need [kipitspend](#the-budget).
A proxy in front of kipitrip must let bodies of 50 MB through.

### Photos

With the same "Use other apps", kipitdocs: *See and change*, a trip has an album: everyone's photos by day, with who added each
and likes. Many can be added at once (JPEG or PNG, or an iPhone's HEIC with kipitdocs 0.11, 50 MB each at most). They go through kipitrip to kipitdocs, which keeps
them full size. Everyone on the trip sees them, and where they were taken if the file says it. Who can edit the trip adds
some; whoever added a photo deletes it, or an owner of the trip. Needs a kipitdocs that keeps photos.

Videos go in the same album, with a kipitdocs that keeps them: MP4 or MOV, 2 GB each at most, as they were filmed. A browser that
can't play one offers its download. They go in pieces of 8 MB, so a proxy's limit on bodies isn't met by them, and a lost signal
or a closed app doesn't start one over: picked again within 7 days, it goes on.

A camera with the wrong time is put right for all of a person's photos at once, by them or an owner of the trip. Only
kipitrip shows the new times: the files and kipitdocs keep the camera's.

### Hikes

With "Use other apps", kipitrek: *See*, a person adds a hike they planned there to a day of the plan. Everyone in the trip then
has its route, map and GPX file, with or without a kipitrek account, until it is taken out of the plan: kipitrip keeps a
copy, brought up to date when that person opens the route again. Nobody else's hikes, and none already walked, can be added. The
map's background comes from CARTO (`basemaps.cartocdn.com`), asked by the browser of whoever looks at a route; without it, the
route's shape shows.

With kipitrek at *See* too, whoever recorded a hike during the trip can show it there, from the album. Everyone in the trip
then sees the route, **where that person was at each time**, and the trip's photos and videos along it, each placed by the time it was
taken: no GPS needed. Nothing is shown until they say so. They, or an owner of the trip, stop it at any time, and it goes when
they leave the trip. Needs a kipitrek that gives recorded hikes.

### The recap

Once a trip is over, its overview opens with it in a few cards over the whole screen: the distance walked on the recorded hikes
shown to it, the most liked photo or video, who did what, and what it cost. A card shows only when there is something to say. The cost by
category needs kipitspend 0.23. "Share a picture" makes one for people outside of the trip, in the browser: the trip's name, who was
there and the cost are left out until turned on, and the photo's own data, such as where it was taken, never goes with it.

"Plan another trip" starts one from it, with the people, the to-dos, the packing list and the ideas, and the plan if wanted. Whoever makes it owns
it and brings their own friends only.

**In kipitworld**, the app that shows every kipit app in one, people use kipitrip without opening it. An admin lets it at
kipitid: Sign-in › Manage apps › "Use other apps", *Everything*. It then uses kipitrip's own API as the person signed in there.
Their account, sign-in and the admin pages stay out of its reach.

### Leaving kipitid

One command takes kipitrip off kipitid and keeps everyone's account with their trips. It asks kipitid nothing, so it works once
kipitid is gone.

1. Stop kipitrip and back up its database (`kipitrip.db` in the data folder, and `kipitrip.db-wal` if there is
   one).
2. With the `KIPITRIP_OIDC_*` settings still there, run it with the email of the person who will be admin. They must
   have signed in to kipitrip before:

   ```sh
   docker compose run --rm kipitrip leave-kipitid ana@example.com
   ```

3. Remove `KIPITRIP_OIDC_ISSUER`, `KIPITRIP_OIDC_CLIENT_ID`, `KIPITRIP_OIDC_CLIENT_SECRET` and
   `KIPITRIP_LOCAL_LOGIN` from the settings, and start kipitrip. Started with them, it connects to kipitid again: run
   the command again.
4. The admin opens the link the command printed, within 24 hours, and chooses a password. Run again, the command gives a
   new link. The admin pages need a second factor made here: see `KIPITRIP_SECRET_KEY`.
5. On **People**, those marked *Pending* have no way in yet: *Password link* makes theirs. Someone who had never signed
   in here types their email with it. Everyone in kipitid is listed: give a link only to who should get in.

Everyone who signed in at kipitid is signed out. kipitid's other admins become members, and its bans are kipitrip's, for an admin to lift. A command
refused or interrupted changes nothing.

Every trip becomes kipitrip's own, with its members and plan; the other apps keep their part. Friends are kept too.

To come back, set the same issuer again and restart. Whoever has no password or passkey here signs in at kipitid as
before; the others are asked to link their account once. Profiles are kipitid's again; the trips stay kipitrip's own. A ban taken over when leaving stays
until an admin lifts it here too.

## It was called kipitogether

Up to 0.12.0. To move to kipitrip, change the image to `ghcr.io/kipit-labs/kipitrip` and keep everything else: the
`KIPITOGETHER_*` settings still count (a `KIPITRIP_*` one wins over its old name), the volume is the same, and
`kipitogether.db` stays the database, where it is. Wherever this page says `kipitrip.db`, read `kipitogether.db` then.
Keep the address and the client id at kipitid too: passkeys, links and permissions hang on them.

With kipitchat, update it first: one that doesn't know the new name shows no trips.

## Backups

Everything is in one file, `kipitrip.db` in `KIPITRIP_DATA_DIR`. Copy it while it runs with
`sqlite3 kipitrip.db "VACUUM INTO 'copy.db'"`. It holds the calendar links and the push keys: keep the copies private.

## Architecture

Clean architecture: dependencies point inward, `domain` has no framework imports. depguard in `.golangci.yml`
enforces the layers.

```
cmd/kipitrip/          composition root: wire(), the HTTP server, leave-kipitid
internal/
  domain/                  entities, repository ports, coded errors
  usecase/trips/           trips, their members and roles, at kipitid or here
  usecase/plan/            events, ideas, votes, to-dos, the packing list, polls
  usecase/push/            notifications and the reminders of tomorrow
  usecase/calendar/        each person's calendar link
  usecase/guests/          people on a trip without an account, and what they get of it
  usecase/cards/           a trip or a hike in a few words, for other apps
  usecase/users/           kipitrip's own profile rules
  infrastructure/
    sqlite/                bun models, repositories, goose migrations
    webpush/               Web Push: encryption and signing
    kipitid/               kipitid's world for the accounts module
  delivery/http/           handlers, the accounts module's routes (accountshttp), kipitid sign-in, security headers
  config/                  KIPITRIP_* settings
  ids/                     ULIDs
web/                       React app (src/features/<area>, src/lib); web/embed.go embeds web/dist
web/src/home/              the website, apart from the app
web/src/demo/              its demo: the server in the visitor's tab, and its made-up trips
```

## API

JSON over HTTP with a session cookie. Mutations from another origin are refused. A trip one isn't in answers
`404 not_found`, to admins too; what one's role there doesn't allow, `403`. Saving over a newer version is a `409`. Errors
are `{"error", "code", "params"}`.

| Method | Path | Auth | Does |
|---|---|---|---|
| GET | `/api/health` | none | 204 when up. |
| | `/api/auth/…`, `/api/me…`, `/api/admin/…` | | The accounts module's routes (`accountshttp`). |
| | `/api/social/…` | session | Friends, requests and blocks (`socialhttp`). |
| GET POST | `/api/trips` | session | One's trips; makes one: `{name, starts, ends, timeZone}`. |
| GET | `/api/trips/{trip}` | member | The whole trip: members, guests, events, ideas, polls, to-dos and packing list. |
| PATCH | `/api/trips/{trip}` | editor | Changes its dates or time zone; for an owner, its name too, or archives it. |
| DELETE | `/api/trips/{trip}` | owner | Deletes it for everyone. |
| PUT DELETE | `/api/trips/{trip}/members/{user}` | owner | Adds a friend or changes a `{role}`; removes a member. Anyone may leave. |
| POST | `/api/trips/{trip}/guests` | owner | Adds a guest `{name}`: `{id, link}`, the link being given this once. `guest_trip_over` a week after the trip. |
| POST | `/api/trips/{trip}/guests/{id}/link` | owner | Another link for them, the same way; the one before stops working. |
| DELETE | `/api/trips/{trip}/guests/{id}` | owner | Removes them, with their votes and answers. |
| GET | `/api/guest` | a guest's secret | The trip as that guest sees it. The secret, what follows the `#` in their link, goes as `Authorization: Bearer`. `404 guest_link_over` for any that doesn't work. |
| PUT DELETE | `/api/guest/events/{id}/vote` | a guest's secret | Votes for an idea; takes the vote back. |
| PUT | `/api/guest/todos/{id}/done` | a guest's secret | Ticks a to-do of theirs: `{done}`. |
| PUT | `/api/guest/packing/{id}/mine` `…/packed` | a guest's secret | As a member's, for what they bring. |
| PUT | `/api/guest/polls/{id}/answers` | a guest's secret | Their answers, by option. |
| POST | `/api/trips/{trip}/events` | editor | Adds an event, or an idea on day 0; `paper` is the ticket it comes from. |
| PUT DELETE | `/api/trips/{trip}/events/{id}` | editor | Changes or moves it, telling the others with `tell`; deletes it. |
| PUT DELETE | `/api/trips/{trip}/events/{id}/vote` | member | Votes for an idea; takes the vote back. |
| POST | `/api/trips/{trip}/todos` | editor | Adds a to-do. |
| PUT DELETE | `/api/trips/{trip}/todos/{id}` | editor | Changes it; deletes it. |
| PUT | `/api/trips/{trip}/todos/{id}/done` | editor, or its person | Ticks it: `{done}`. |
| POST | `/api/trips/{trip}/packing` | editor | Adds something to bring: `{text, shared}`, one for the group when shared, else one each. |
| DELETE | `/api/trips/{trip}/packing/{id}` | editor | Deletes it. |
| PUT | `/api/trips/{trip}/packing/{id}/person` | editor | Says who brings what is shared: `{person}`, empty for nobody. It is then in no bag. |
| PUT | `/api/trips/{trip}/packing/{id}/mine` | member | Brings it oneself, or no more: `{mine}`. `409 thing_taken` when someone else does. |
| PUT | `/api/trips/{trip}/packing/{id}/packed` | member | Says it is in one's bag: `{packed}`; an editor, in the bag of who brings it. |
| POST | `/api/trips/{trip}/polls` | editor | Asks: a `{question}` of yes or no, or with 2 to 10 `dates`, ranges of days, or `choices`, texts. |
| PUT | `/api/trips/{trip}/polls/{id}/answers` | member | One's answers, by option. |
| POST | `/api/trips/{trip}/polls/{id}/close` | editor | Closes it; with the option picked as `{choice}`, if any; dates become the trip's. |
| POST | `/api/trips/{trip}/polls/{id}/nudge` | editor | Reminds those who haven't answered, once a day. |
| DELETE | `/api/trips/{trip}/polls/{id}` | editor | Deletes it. |
| POST | `/api/trips/{trip}/again` | member | Makes the person [another trip](#the-recap) from this one: `{name, timeZone, people, todos, ideas, plan}` → `{id, without}`, `without` being the names of those who couldn't be added. |
| GET | `/api/trips/{trip}/money` | member | Its [money in kipitspend](#the-budget): `{url, currency, budget, spent, canAdd, members, categories}`, or `null` when there is none to show. `app_away` when kipitspend doesn't answer, `kipitid_session_over` when the person must sign in with kipitid again. |
| POST | `/api/trips/{trip}/expenses` | editor | Adds an expense there: `{date, amount, categoryId, note, paidBy, key}`, `amount` in minor units; once for a `key` (a ULID). |
| GET | `/api/trips/{trip}/hikes` | editor | The person's own [planned hikes in kipitrek](#hikes), to add one: `{url, hikes}`, or `null` without a kipitrek for them. Errors as for its money. |
| POST | `/api/trips/{trip}/hikes` | editor | `{hike, day, starts, ends}`: puts one in the plan, for everyone in the trip to see. |
| GET | `/api/trips/{trip}/events/{id}/hike` | member | An event's hike with its `track`, segments of `[lon, lat, height?]`. Asked by its owner, it is read from kipitrek again first. |
| GET | `/api/trips/{trip}/events/{id}/hike.gpx` | member | The same, as a GPX file. |
| GET | `/api/trips/{trip}/my-walks` | editor | The hikes the person [recorded in kipitrek](#hikes) during the trip, to show one: `[{id, name, owner, startedAt, durationS, distanceM, elevationGainM}]`, or `null` without a kipitrek for them, or dates. |
| GET | `/api/trips/{trip}/walks` | member | Those shown to the trip. |
| GET | `/api/trips/{trip}/walks/{id}` | member | One of them with its `track`, segments of `[lon, lat, seconds since the start, meters from the start]`. |
| PUT DELETE | `/api/trips/{trip}/walks/{id}` | editor, its own; its person or an owner | Shows it to the trip; stops. |
| POST | `/api/trips/{trip}/videos` | editor | Starts sending the [video](#photos) `{name, size}` to its photos, or goes on with one's own of that name and size: `{id, name, size, sent}`. |
| PATCH | `/api/trips/{trip}/videos/{id}?at=` | editor | Adds the body after its first `at` bytes: `{sent}`, with the `photo` it is once whole. When `at` isn't what came so far, nothing is added. |
| PUT | `/api/trips/{trip}/videos/{id}/thumb` | editor | What it looks like, a JPEG, before its last piece. |
| DELETE | `/api/trips/{trip}/videos/{id}` | editor | Forgets one's own, not whole yet. |
| PUT | `/api/trips/{trip}/photo-clocks/{kipitid}` | its person, or an owner | `{minutes}` to add to the times of someone's [photos](#photos), a day at most either way. |
| GET | `/api/trips/{trip}/papers` | member | Its [papers in kipitdocs](#tickets-and-receipts): `{url, canAdd, documents, more}`, or `null` when there are none to show. Errors as for its money. |
| POST | `/api/trips/{trip}/papers?name=` | editor | Adds the file in the body there: `{id, title, status}`. A file already there is that same paper. |
| GET | `/api/trips/{trip}/papers/{id}` | member | One of them, `status` `waiting`, `read` or `failed`; once read, with the `kind` it seems to be (`receipt`, `ticket`, or none for anything else) and what it says as each: `ticket` `{kind, from, to, place, date, starts, ends, price, currency, unsure}`, `receipt` `{shop, date, total, currency, unsure}`. |
| GET | `/api/push` | session | The key to subscribe with, and one's browsers. |
| PUT DELETE | `/api/push/subscription` | session | Turns this browser's notifications on; off. |
| GET POST DELETE | `/api/me/calendar` | session | One's calendar link; a new one; none. |
| GET | `/api/calendar/{token}.ics` | the link | The trips of whose link it is. |
| GET | `/api/world/v1/app` | none | `{app: "kipitrip"}`, for an app that knows this one only by its client id. |
| GET | `/api/world/v1/trips` | [pass](https://github.com/kipit-labs/kipitid#passes) | The trips of whose pass it is, but those archived: `[{id, name, starts, ends, space, canEdit}]`; `space` is its id at kipitid, which the other apps know it by, `""` for one of this app's own. |
| GET | `/api/world/v1/trips/{trip}` | pass | The trip in a few words: as above, and `{members: [{name, avatarId}], next: {title, date, starts}, hikes: [{id, name, date, distanceM, elevationGainM}], polls: [{id, question}]}`; `polls` are those still open, without those of choices, `next` is `null` without dates or once over, a hike's `id` its event's. |
| GET | `/api/world/v1/trips/{trip}/hikes/{id}` | pass | A hike of the plan: as in `hikes`, with `trip` and `outline`, its track thinned to draw small. |
| GET | `/api/world/v1/trips/{trip}/polls/{id}` | pass | A poll as that person sees it: `{id, question, trip, dates, options: [{id, starts, ends, yes, maybe, no, mine}], closed, chosen, waiting}`; `waiting` are the names of the others who haven't answered it all. `404` for a poll of choices. |
| PUT | `/api/world/v1/trips/{trip}/polls/{id}/answers` | pass to change things | Their answers, `{<option>: "yes" \| "maybe" \| "no" \| ""}`, `""` to take one back. `403 read_only_pass`, `409 poll_closed`. |

## Development

`make test`, `make lint`, `make build` (binary in `bin/`), `make docker`. `make cover` runs every Go test with the race
detector and fails under `COVERAGE_FLOOR`. `make e2e` runs the UI tests (`web/e2e`) with Playwright in Docker: WebKit at
iPhone size and desktop Chromium, on the real binary and a fresh database. Rules for contributors (and coding agents) are
in [AGENTS.md](AGENTS.md).

The [website](https://kipit-labs.github.io/kipitrip/) is `web/src/home`: `pnpm pages` in `web` writes it to
`web/pages`, and a merge to `main` publishes it. Its [demo](https://kipit-labs.github.io/kipitrip/demo/) is this same server built for
WebAssembly (`make demo`), running in the visitor's tab on an in-memory database with made-up trips (`web/src/demo`).
Nothing leaves the browser, and a reload starts it over. `make e2e-demo` checks it.

## License

MIT.

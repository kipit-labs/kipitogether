# kipitogether

Trips planned together: the days, ideas, polls and to-dos. `README.md` says what it does, `docs/design.md` why it is built
so, `ROADMAP.md` what comes next.

## Rules
- ONE process with one SQLite file: no Postgres/Redis/worker containers, no other program.
- A trip is a shared space (`github.com/kipit-labs/kipitid/social/spaces`), and its members' alone. A trip someone isn't in
  is `404 not_found`, admins included; what their role doesn't allow is `403` (`Trip.Can`: a viewer reads, votes, answers
  and ticks their own to-dos, an editor changes the plan, an owner runs the trip). Every repository method that reads or
  writes a plan takes the trip's id, and a use case checks the role first.
- A trip with a `kipitid_space` is kipitid's: its name, dates, members and end are written there (`client.Spaces`), then
  pulled, never written here first. The others are the app's own (`spaces.Service` on `sqlite.Store`). `trips.Service`
  picks; nothing else may.
- An event keeps the number of its day, not a date: day 2 stays day 2 when the trip moves. Day 0 is an idea. Times are the
  clock on the wall in the trip's zone (`09:00`), days `YYYY-MM-DD`; what the server records (created, nudged) is UTC.
- What two people can edit at once has a `version`: a save over a newer one is refused (`409`), and the page keeps what was
  typed.
- A notification is for what can't wait (a changed time the editor chose to tell, a new poll, a nudge, tomorrow), never for
  each edit, and never goes to whoever did it.
- What the phone keeps to read without signal (`web/src/lib/kept.ts`) is erased on sign-out.
- A calendar link is a secret: whoever has it reads that person's trips. Never log it.
- A guest has no account: the secret of their link is all they have, kept hashed. What they see is `guests.View`, field by
  field: never hand them a `domain.Plan`. They vote in tables of their own, never as a user.
- Small is the point: about 30 MB of RAM at rest. No dependency for a few lines, Go or web.
- Clean architecture, dependencies point inward: `internal/domain` (entities, ports, coded errors, rules several use
  cases share) has no framework imports; `internal/usecase/<area>` holds the logic, one `Service` per area; the
  accounts (sign-in, sessions, passkeys, second factors, invites, members, audit, the mailer, hashing and key sealing)
  come from `github.com/kipit-labs/kipitid/accounts`, mounted with `accountshttp`, and `usecase/users` holds only
  kipitogether's own profile rules; `internal/infrastructure` the adapters (SQLite, Web Push, kipitid's people sync);
  `internal/delivery/http` the handlers. Wiring only in `cmd/kipitogether/main.go` (`wire()`). Handlers never touch SQL.
  depguard in `.golangci.yml` enforces it: never `//nolint` it, fix the dependency.
- Interfaces only where the code meets the outside (database, password hashing, mail, clock), declared as ports in
  `domain`. A use case that needs another takes its `*Service`: no interface for code with one implementation inside
  the app.
- Files stay under 500 lines (revive, oxlint); split by concern, not by size.
- Persistence only through the `domain` repositories, all implemented by `sqlite.Store`, which maps its own bun models
  (`models.go`) to the entities; keep SQL portable. STRICT tables, TEXT ULID ids (`internal/ids`), times as UTC TEXT,
  goose migrations in `internal/infrastructure/sqlite/migrations` (never edit a released one, add the next).
- User-facing errors are `domain.Error` values with a stable `code` (`domain.Coded(...)`, declared by the use case that
  returns them, or in `domain` when several do); the API adds its own in `apiCodes`
  (`internal/delivery/http/api.go`). Every code of kipitogether's needs `errors.<code>` in both
  `web/src/locales/en.json` and `fr.json` — a Go test fails otherwise; the accounts module's codes are translated by
  `@kipit-labs/accounts`.
- Every UI string goes through i18next, in both catalogs. French plurals need `_one`, `_many` and `_other`; the vitest
  catalog test fails on a missing key or a variable mismatch. Dates are formatted with `Intl` in the
  person's language.
- UI primitives come from `@kipit-labs/kipitidy`, imported per file (`@kipit-labs/kipitidy/button`). Kit first: a
  component any app could use goes into the kipitidy repo (change, release, bump here), not into `web/src`. Icons are
  `lucide-react`. No emoji in the UI.
- Web pages and the logic only they use live in `web/src/features/<area>/`; `web/src/lib` holds what several features
  share (API client, errors).
- The website (`web/src/home`, `pnpm pages`) is not in the app: its texts are its own `en.json` and `fr.json`, and what it
  says kipitogether does must stay true.
- PWA for phones and desktops alike: every screen is designed for both (phone 390×844, desktop from 1024 px). Theme via kipitidy's `theme.css`; the only overrides are `--primary`
  and `--sidebar-primary` (kipitogether's kipit-labs colour is light grey, slot 9: near black on light, light grey on dark) in `web/src/index.css`. Connected, kipitid's theme may
  replace them (`features/layout/Theme.tsx`): a colour comes from a token, never written in a component.
- Account pages (sign-in, sign-up, account, sessions, passkeys, second factors, members, invites, audit log) come from
  `@kipit-labs/accounts`. Don't rebuild one in `web/src`: change the package in the kipitid repo.
- Connected to kipitid, its sync is the only writer of what kipitid owns: a linked account's name and language, bans,
  sign-outs, deletions, a linked trip's space. An account deleted leaves its trips to the members left; a trip of the app's
  own goes with its last one (`trip_members_left` in `00001_init.sql`).
- Sign-up is invite-only unless the hoster sets `KIPITOGETHER_REGISTRATION_ENABLED`. The first account always needs the
  setup token.
- The website's demo is this server built for WebAssembly (`cmd/kipitogether/demo_js.go`, `web/src/demo`): everything `wire()`
  reaches must build with `GOOS=js GOARCH=wasm` (`make demo`). Never fake a route for it: its made-up trips go in
  through the API (`web/src/demo/seed.ts`), but for the other people and what they answered, who can't sign in there:
  `POST /api/demo/sql`, which exists in the demo's build only (`demo_js.go`).

## Testing
The tests are the safety net that lets agents change code: a change is done when `make cover`, `make e2e` and
`make lint` pass, run, not assumed. Five layers, each one required for what it covers:

| Layer | Where | Covers |
|---|---|---|
| Unit | `internal/usecase/*/*_test.go` | business rules, edge cases |
| Adapter integration | `internal/infrastructure/sqlite/*_test.go` (real SQLite, `accountstest.Run`) | SQL |
| HTTP contract | `internal/delivery/http/*_test.go` (on the real SQLite store), `cmd/kipitogether/routes_test.go` (`routeAccess`) | status and error codes, cookies, who may call each route, owner-only data |
| API end to end | `cmd/kipitogether/journey*_test.go`: the real `wire()` over HTTP on SQLite | user journeys across every layer |
| UI end to end | `web/e2e/*.e2e.ts` (Playwright): the real binary on a fresh database, WebKit at iPhone size and desktop Chromium | user journeys in a browser, both layouts, uncaught page errors |

- A new route goes into `routeAccess`, and its test
  checks that a second account gets `404` on the first one's trip, and `403` under the least role it needs;
  a new user-facing flow adds or extends a journey in both end-to-end suites (API, and UI for what users tap).
- UI tests find elements by role and label, as users and screen readers do, never by CSS class or test id: an element
  a test cannot find by name is an accessibility bug. They wait on state or responses, never on timeouts. Any
  uncaught page error fails the test (`e2e/fixtures.ts`). Each test joins with its own account through an invite;
  each run starts on a fresh database.
- Write the test first and watch it fail for the right reason: a test that never failed proves nothing. For a bug,
  the failing test is the reproduction.
- Never weaken, skip or delete a test, add `//nolint`, or lower `COVERAGE_FLOOR` to get green. If a test is wrong,
  fix it in its own commit and say why in the PR.
- A refactor keeps the end-to-end, route and handler tests unchanged: editing one means behavior changed, and the
  PR says so.
- Tests are deterministic: no sleeps, no real network; dates through the `domain.Clock` port.
- `COVERAGE_FLOOR` only goes up: raise it when coverage does.
- Frontend logic gets vitest tests next to it.
- A new test runs repeated before it is trusted: `make e2e ARGS="--repeat-each 5"`. A flaky test is a bug, never
  retried away (`retries: 0`).

## Commands
`make dev-api` / `make dev-web` / `make demo` / `make e2e-demo` / `make test` / `make cover` / `make e2e` / `make lint` / `make build` / `make docker`.
`go:embed` needs `web/dist`; make targets stub it via `ui-stub`. Run oxlint with `--threads 1` if it runs out of
memory.

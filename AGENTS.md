# kipitrip

Trips planned together: the days, ideas, polls and to-dos: the Trip of kipit, without screens of its own (kipitworld has them).
`README.md` says what it does, `docs/design.md` why it is built so: read it before architectural changes.

## Rules
- ONE process with one SQLite file: no Postgres/Redis/worker containers, no other program. It asks no other app anything: what a
  trip shows of Spend, Docs and Trek, the page asks them for.
- People, friends and groups are kipitid's, by its ids: `client/backend` of kipitid keeps them (tables `users`, `friendships`,
  `blocks`), and says who asks (`backend.Person`). Nothing here writes them, makes an account or a group, or signs anyone in;
  `sqlite.Store` takes what kipitid says of a group, and deletes its plan when kipitid deletes it. In the code a `Trip` is a group
  with its plan.
- A trip is its members' alone. One the person isn't in is `404 not_found`; what their role doesn't allow is `403` (`Trip.Can`: a
  viewer reads, votes, answers, ticks their own to-dos and says what they bring, an editor changes the plan, an owner invites
  guests). Every repository method that reads or writes a plan takes the group's id, and a use case checks the role first.
- An event keeps the number of its day, not a date: day 2 stays day 2 when the trip moves. Day 0 is an idea. Times are the
  clock on the wall in the trip's zone (`09:00`), days `YYYY-MM-DD`; what the server records (created, nudged) is UTC.
- What two people can edit at once has a `version`: a save over a newer one is refused (`409`), and the page keeps what was
  typed.
- A notice (`domain.Notices`, kept and rung by kipitid) is for what can't wait (a changed time the editor chose to tell, a new
  poll, a nudge, tomorrow), never for each edit, and never goes to whoever did it.
- A calendar link is a secret: whoever has it reads that person's trips. Never log it.
- A guest has no account: the secret of their link is all they have, kept hashed. What they see is `guests.View`, field by
  field: never hand them a `domain.Plan`. They vote in tables of their own, never as a user.
- A hike here is a copy its owner's browser sent: checked for its shape, and said to be theirs, never taken from someone else.
- Small is the point: about 30 MB of RAM at rest. No dependency for a few lines.
- Clean architecture, dependencies point inward: `internal/domain` (entities, ports, coded errors, rules several use
  cases share) has no framework imports; `internal/usecase/<area>` holds the logic, one `Service` per area;
  `internal/infrastructure` the adapters (SQLite, what kipitid is told); `internal/delivery/http` the handlers. Wiring only in
  `cmd/kipitrip/main.go` (`wire()`). Handlers never touch SQL. depguard in `.golangci.yml` enforces it: never `//nolint` it, fix
  the dependency.
- Interfaces only where the code meets the outside (database, kipitid, clock), declared as ports in `domain`. A use case that
  needs another takes its `*Service`: no interface for code with one implementation inside the app.
- Files stay under 500 lines (revive); split by concern, not by size.
- Persistence only through the `domain` repositories, all implemented by `sqlite.Store`, which maps its own bun models
  to the entities; keep SQL portable. STRICT tables, TEXT ULID ids (`internal/ids`; people and groups have kipitid's), times as
  UTC TEXT, goose migrations in `internal/infrastructure/sqlite/migrations` (never edit a released one, add the next).
- User-facing errors are `domain.Error` values with a stable `code` (`domain.Coded(...)`, declared by the use case that
  returns them, or in `domain` when several do). Each needs its text in kipitworld, English and French
  (`web/src/parts/trip`), as each type of notice does.

## Testing
The tests are the safety net that lets agents change code: a change is done when `make cover` and `make lint` pass,
run, not assumed. A change a person sees is tested in kipitworld too, on this server.

| Layer | Where | Covers |
|---|---|---|
| Unit | `internal/usecase/*/*_test.go`; `internal/domain` | business rules, edge cases |
| Adapter integration | `internal/infrastructure/sqlite/*_test.go` (real SQLite) | SQL |
| API end to end | `cmd/kipitrip/*_test.go`: the real `wire()` over HTTP on SQLite and a made-up kipitid (`backendtest`) | journeys across every layer, status and error codes, who may call each route |

- A new route goes into `routeAccess` (`routes_test.go`), a trip's with the least role it needs, and its test checks that a
  second person gets `404` on the first one's data; a new flow adds or extends a journey.
- Write the test first and watch it fail for the right reason: a test that never failed proves nothing. For a bug,
  the failing test is the reproduction.
- Never weaken, skip or delete a test, add `//nolint`, or lower `COVERAGE_FLOOR` to get green. If a test is wrong,
  fix it in its own commit and say why in the PR.
- A refactor keeps the journeys and route tests unchanged: editing one means behavior changed, and the
  PR says so.
- Tests are deterministic: no sleeps, no real network; dates through the `domain.Clock` port.
- `COVERAGE_FLOOR` only goes up: raise it when coverage does.

## Commands
`make test` / `make cover` / `make lint` / `make build` / `make docker`.

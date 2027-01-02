---
name: feature
description: Build a kipitrip feature end to end — explore, plan and ask, implement, test for real in the app, report coverage in the PR. Use when the user asks for a new feature or invokes /feature <description>.
---

# Feature

Four phases, in order. Never skip the questions or the real-usage tests.

## 1. Explore and plan

- Read `AGENTS.md`, `README.md`, `docs/design.md` and the code it touches: migrations, `domain`, the use case, the SQLite adapter, the
  handlers in `delivery/http`.
- Write a plan: what changes where, the PR split (multi-step work = a `gh stack`, one `feat/...` branch per step),
  and the real-usage test list for phase 3.
- **Ask before implementing.** List every open question, ambiguity and contradiction (with AGENTS.md rules,
  existing behavior, or the request itself) with AskUserQuestion, wait for the answers, then start. A
  plan with zero questions is suspicious: say why nothing is unclear.

## 2. Implement

Follow AGENTS.md: a new goose migration (never edit a released one), the entity or port in `internal/domain`, repository
methods in `internal/infrastructure/sqlite` with tests on a temp SQLite, logic and its unit tests (fakes in
`fakes_test.go`) in `internal/usecase/<area>`, thin handlers in `internal/delivery/http`, a new route in `routeAccess`.
The screen, and the texts of coded errors, are in kipitworld. Update `README.md` (API table, configuration) when behavior changes.
`make cover` and `make lint` green before phase 3.

## 3. Test in real usage

- In kipitworld (its `make apps` runs every app on made-up data), with two people: at phone width (390×844) first, in light
  and dark, in English and French.

For each case record what you did, expected and actual. Failures are fixed and retested, not just reported.

## 4. Report

In the PR description (the last PR of a stack), under `## Testing`:

```markdown
## Testing

`make cover` / `make lint`: green.

| # | Case | How | Expected | Result |
|---|------|-----|----------|--------|
| 1 | Add an expense | POST /api/groups/{group}/entries with amount 0 | 400 invalid_amount | ✅ |

Not covered: <case> — <why>.
```

✅ works, ❌ broken, ⚠️ works with a caveat. In the final message, repeat only the counts, the ⚠️/❌ rows and the PR link.

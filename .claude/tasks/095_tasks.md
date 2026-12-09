# Task 095 — Tasks

**Status: part 1 done 2026-12-07, #221 (merged into staging), with store routines and the calendar. Parts 2 and 3 on hold: the backoffice first (the owner, 2026-12-08).**

## The goal

Tasks for everyone, as decided in [RFC: Tasks](https://app.notion.com/p/42795a715405819490abfdd38340042c) under the map in [RFC: Three apps](https://app.notion.com/p/42f95a71540581da8b1ffdfe03129430). A task is for a person, or for a store (anyone on shift); it repeats daily or weekly, or happens once. Tasks are made in the backoffice; everyone ticks. A day that passes unticked is left as it was. Three PRs.

## Part 1 — tables, API, the backoffice Tasks tab (this PR)

1. **Migration** `supabase migration new tasks`:
   - `tasks`: tenant, title, details (optional), `assignee_id` (a person's task), `store_id` (a store's task), `every_store` (one task, on every store's list), `starts_on` (a one-off's day, or when a repeat starts), `at` (time, optional), `repeat` (`none | daily | weekly`), `weekdays` (bits, Monday 1 … Sunday 64), `created_by`, `deleted_at`. Checks: a title; exactly one of a person, a store or every store; weekly has a day
   - `task_ticks`: tenant, task, `store_id` (which store, for a store's task), `on_date` (WIB), `done_by`, `done_at`; one per task, store and day. Unticking deletes the tick (an undo the same day, not business data)
2. **Due on a day** (SQL, one query): daily from `starts_on`; weekly on its weekdays from `starts_on`; a one-off on its day, and on today until ticked
3. **Routes** (`api/internal/contract/tasks.go`, `handler/tasks.go`), live kind `task` on the tenant topic:
   - `GET /tenants/{t}/tasks?view=mine|everyone&date=`: the tasks due that day with their ticks. Mine: mine, and my stores' (any app). Everyone: backoffice only
   - `GET /tenants/{t}/tasks/all`: every task, for editing (backoffice)
   - `GET /tenants/{t}/tasks/days?from=&to=`: per day, people's tasks due and done (the calendar's dots; backoffice)
   - `POST`, `PUT /{id}`, `DELETE /{id}` (soft): backoffice admins, `.Idempotent()` / `.Repeatable()`
   - `POST /tenants/{t}/tasks/{id}/ticks` (date, store), `DELETE …/ticks/{tick}`: whoever the task is for (it is mine, or a store's I work at), and backoffice admins
4. **Integration tests** (`tests/integration/tasks_test.go`): due days (daily, weekly, one-off carried), who sees what, who may tick, every store, soft delete
5. **Backoffice** (`apps/backoffice/src/tasks/`), as the owner shaped it on 2026-12-07:
   - **Tasks tab: people's tasks only** (office and Center). Search; a week strip on top (‹ ›, a dot on days with tasks), its month name opens the whole month; the picked day's list below, by time, ticked ones under Done, faded. Only today ticks; other days read only
   - The box ticks; the rest of the row opens the task (its page shows today's ticks: who, when). Manage tasks: every person's task, to change
   - **Store routines live in Store settings:** Routine for every store at the top of the list, and Routine on each store's settings; each a list to change, the + starts the form on that store. Every store means open stores only, never demo or closed ones
   - The form: title and details on top; Person or Store pills; a picker sheet (photo, or store icon and DEMO badge behind a switch); repeat (does not repeat, every day, some days), date and time as rows
   - Words in an area file (`areas/tasks.<lang>.json`); easy for older people (big rows, words on buttons, no swipe)
6. **What's new:** one line for the backoffice

## Part 2 — the seller's checklist (later; the owner, 2026-12-07)

- Manage gets Today at the top: the store's tasks and mine; ticked lines stay
- The list moves to `packages/shell/views` once two apps use it
- Open store and Close store tick themselves; a tick can open a screen (Close day); recording a value (litres)

## Part 3 — reminders

- The calendar moved into part 1 (the owner, 2026-12-07)
- A push at a task's time (the worker), to the person, or to whoever is on shift at the store

## Done when

- `pnpm format:check`, `pnpm lint`, `pnpm typecheck`, `pnpm test`, `pnpm build` and the integration tests pass
- The owner tries each part on staging

## Not in this task

- The Center's tasks at the top of Cook: with the Tea-Center app
- Tasks from a list (Claude making many at once): later, its own safe way in
- Photos on a tick

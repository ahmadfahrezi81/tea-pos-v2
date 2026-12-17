# Task 122 — Day totals match their orders (v1's old days, and a nightly check)

**Status: in progress 2026-12-17 (branch `feat/developer-channel`): the migration is written and checked; it runs on production with the next release.**

## Checked before the PR

- On a local database with the schema and fixtures: orders with no day get a closed day on their local date (UTC+7), a closed day with gone orders is counted again, counted cash, expected cash and variance stay, an open day is left alone, a second run changes nothing.
- On production, read only: 361 orders on 73 dates have no day (Aug 2025 to May 2026), 31 closed days differ from their orders; once both are fixed, no month of the two real stores differs between Orders and Analytics.
- Expected cash and variance are kept as they were (the owner: money may be slightly off), so no day gets a made-up variance.
- The nightly check is the `developer` job of task 123 (08:00 WIB, the past 7 days).

## The goal

On production, some months show different numbers on a store's Orders screen and its Analytics. Orders adds up the orders; Analytics adds up each day's saved totals (`store_daily_summaries`). Every month of both stores was checked: 8 months differ, all from v1 (Aug 2025 to Apr 2026); May 2026 to now match. The investigation, with each month's numbers, is on the Notion card [Orders and Analytics show different totals for some months](https://app.notion.com/p/43995a71540581c097f5d42dfa7f2051).

Three causes, all v1's:

1. **Orders with no day:** v1 saved an order even when the store had no open day, with no day attached. Analytics never sees them.
2. **Orders gone from a closed day:** in Dec 2025 and Jan 2026, an old shared login's orders were removed when the logins were replaced in April 2026. The days' saved totals (and the cash counted) still include them.
3. **An order after closing:** one, on 19 Apr 2026, saved minutes after its day closed; the day's totals miss it.

The fix: one migration makes every old day agree with its orders, so both screens show the same orders and cups. Analytics keeps reading the saved totals (one row per day, cheaper than counting orders). A nightly check makes sure a new mismatch is noticed the next morning.

```
 Pagelaran · Orders    Pagelaran · Analytics          after the fix
 2248 orders  5877     2247 orders  5876       ->     2248 / 5877 on both
```

## The plan

### 1. The migration (`supabase migration new day_totals_match_orders`)

A general rule over every tenant and store, no dates written in; running it twice changes nothing.

1. **A day for orders that have none:** for each store and local date (UTC+7) with orders not soft deleted and no `daily_summary_id`, and no day row for that date: insert a closed day. `opened_by` and `closed_by` = the person of that date's first order; `opened`/`closed` at the first and last order's time; opening balance 0; `notes` = "Added by task 122: orders with no day".
2. **Link them:** every order with no `daily_summary_id` gets the day of its store and local date.
3. **Count the totals again**, for every closed day whose saved `total_orders`, `total_cups` or `total_sales` differ from its orders (not soft deleted): set the three from the orders, then `expected_cash` with the close's formula (opening + sales − expenses) and `variance` = counted cash − expected. **Counted cash (`actual_cash`) is never changed:** it is what was in the drawer. Where orders are gone, the day then shows more cash than sales; the owner accepted that money may be off.
4. Open days are left alone (v2 keeps them right as it goes).
5. No activity log rows (they need a person); the migration and this task are the record.

The PR's migration dry run (`pr.yml`) shows the statements; on staging it changes nothing (staging lacks these old rows); on production it runs with the release, after the owner's Approve. Never by hand.

### 2. The check, before and after

A read-only query (kept in this file once written, run with the Supabase plugin on production): for each store and month, the orders and cups counted from orders next to the sums of the day totals.

- Before: the 8 months on the Notion card differ.
- After the release: no month differs, for any store.

### 3. The nightly check (worker)

- `api/db/queries/days.sql`: `MismatchedDays`: closed days of the last 7 days whose saved orders, cups or sales differ from their orders (not soft deleted), and orders of those days with no day.
- `internal/jobs`: a job `day_totals_check`, one line in `jobs.Schedules`: production daily at 06:00 WIB, staging the same.
- Each mismatch: an error to PostHog (`telemetry`, with store, date, saved and counted) and one line in the owner's Developer channel (task 123, only the owner sees it and gets the push). Task 123 comes first.
- Integration test: a day whose totals are off is found; a correct day is not.

### 4. Already guarded in v2 (no change, listed for the review)

- An order needs an open day (`store_not_open`); a closed day refuses one (`day_closed`); the order locks its day row, so a close and a sale can't overlap.
- Each sale adds to the totals in the database (`total_orders = total_orders + 1`); closing counts them again from the orders; a day correction (task 106) counts them again.
- Orders are only soft deleted; a person who has orders can't be deleted (`store_orders.user_id` has no cascade).


## Done when

- The after check shows no month where Orders and Analytics differ, for any store.
- Pagelaran April 2026 and Cirata December 2025 show the same orders and cups on Orders, Analytics and the store page.
- Running the migration's statements a second time changes no row (tested on `scripts/local-db.sh`'s copy before the PR).
- The nightly job runs on staging and finds nothing; its integration test passes.
- `pnpm format:check`, `pnpm lint`, `pnpm typecheck`, `pnpm test` pass.

## Not in this task

- Bringing back the gone orders themselves: no copy exists (Supabase keeps days of backups; ours start 2026-10-20).
- Analytics counting orders instead of day totals.

# Task 145 — A commission stuck in a payout already paid

**Status: planned 2026-12-24, waiting on the owner's review. Low priority: one on staging, none in production.**

## The goal

Nothing waits for approval that nobody can approve. A commission still pending in a payout that was already paid stays in "waiting" for good: the list shows it, and approving it is refused.

## The plan

1. Find out how it got there: whether paying a payout can leave something pending behind, or whether it is only old test data. If paying can do it, fix that first.
2. The waiting list, its count and the Assistant's waiting tool leave out what sits in a closed payout: the four queries in `api/db/queries/payouts.sql` share that rule.
3. The person's payslip still shows it, as not approved, so nothing disappears.
4. An integration test with one such commission.

## Done when

- The one on staging is no longer counted as waiting, and its payslip still shows it.

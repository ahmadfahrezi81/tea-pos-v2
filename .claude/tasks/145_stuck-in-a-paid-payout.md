# Task 145 — A commission stuck in a payout already paid

**Status: not built (the owner, 2026-12-24).** It only happened on staging: in real life nobody is paid before their day is closed, and anyone paid too little would say so. Production has none, and every day of its active stores is closed. If it ever comes up, the owner would rather have a way to close a day for the seller (a forced close) than a rule on paying. Only the seller app can close a day today.

## The goal

Nothing waits for approval that nobody can approve. A commission still pending in a payout that was already paid stays in "waiting" for good: the list shows it, and approving it is refused.

## What we found

A payout can be paid from its period's last day on (stores close that night and the owner pays right after). On staging one was paid at 1:00 that day, before the store had opened. What the person sold that day became a commission in the payout already paid: it can't be approved, and it is in no other payout. **So it is pay the person never got, not only a wrong count.** Production has none (49 payouts paid, 12 of them on the last day).

Leaving it out of the waiting list, as first planned, would hide unpaid money.

## The choice

- **A (suggested): no paying too early.** On the last day, a payout can be paid once every store day that person worked is closed and at least one was closed that day; someone who did not work that day can be paid from the next day. The Pay button says why it waits.
- **B: move it on.** Anything that arrives after a payout was paid goes into the person's next payout.

## The plan

1. Build the owner's choice, checked in Go inside the save itself, so nothing slips in between the check and the payment.
2. The one on staging is test data: the owner settles it there, or it stays.
3. Integration tests: paid before opening, with the day still open, after closing, and for someone who did not work.

## Done when

- Nothing a person sold can end up in a payout already paid without the owner seeing it.

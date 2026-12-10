# Task 104 — Finance: pay amounts, then cleaner forms

**Status: part 1 in PR #237 (real pay in Finance, the amount sent, Pay's count on Home). Part 2 built 2026-12-10 on `feat/finance-forms`, on top of part 1; finance integration test, lint, typecheck, tests and build pass; the owner checks the screens on staging.**

## The goal

Finance shows every payout as Rp 0, so pay never counts as money out. Fix that first. Then the owner's feedback on the Finance screens (task 097): pockets, balance check and the forms.

## Part 1: pay amounts

**Why 0:** Finance reads `payroll_payouts.total_pay`, which nobody writes (0 on every payout in production). v1 and v2 both sum the payout's approved commissions and claims live; v1's task 071 calls the stored totals dead.

1. Migration `supabase migration new finance_pay`: `public.payout_pay(payout_id uuid) RETURNS bigint`, the approved commissions plus approved claims, rounded; `finance_lines` replaced to use it. Nothing written to v1's tables
2. `api/db/queries/finance.sql`: `FinanceMonthOut` and `ListFinanceLines` use `payout_pay(o.id)`
3. Integration test: a paid payout with an approved commission and claim shows their sum in the lines, the month's Out and the bank's balance
4. **Amount sent** (the owner, 2026-12-10: "we always round it up"): paying asks how much was really sent, the total filled in; `POST …/settle` takes `sent` and keeps it in `total_pay` (v1 never reads it). `payout_pay` prefers it; payouts paid before keep the worked-out total. The payslip shows Amount sent when it differs
5. **Pay's count on Home** (the owner, 2026-12-10): the Pay chip shows, top right, how many commissions and claims wait for approval (`GET /pay/pending`), for admins only; nothing posted to chat
6. What's new: real pay in Finance; the amount sent can be changed; Pay's count on Home

## Part 2: pockets and forms (sketches picked 2026-12-10)

From the owner's feedback, to sketch in ASCII before any code:

- **Pockets** scroll sideways: Cash, Bank and a new **Savings**
- **Start at 0:** every pocket starts at Rp 0 instead of "Count it to start"; Bank may go below 0 until counted
- **Balance check** with two choices: **Set balance** (what is really there) or **Add money** (money from outside, like the owner topping up)
- **Forms like New task:** one white card of rows; What for, From, Store and Date open the app's own pickers (sheets), not long button grids or the phone's date input (broken on iOS). The task form's date gets the same picker

Built as:

- Migration `finance_pockets`: `savings` kind; `finance_places.starts_at` (1 Dec 2026 for the first ones, else the month it was made); money in is an entry with no `from_place`, a `to_place` and type `owner` or `other`; `finance_lines` gains kind `in`
- A pocket's balance: its last count plus every line since, else 0 at `starts_at` plus every line since. Its first count only sets where it starts (a line "Starting balance"), never Not recorded
- `packages/ui`: `Calendar` (out of the date range sheet, limits optional), `form/DateInput`, `form/TimeInput`, `form/PickRow` (the row every picker shows), `IconBox` in `PickInput`; `NumberInput` `bare`
- Finance: pockets scroll sideways; spending, move and money in are one card of rows (What for, From, To, Store, Date each a sheet); Balance check picks a pocket and Set balance or Add money; the gap gets one type or Not sure
- The task form's day and time, Store settings' hours and Store orders' day use the new sheets

## Done when

- Part 1: History, Insight and the bank's balance show real pay on staging; format, lint, typecheck, tests pass
- Part 2: the owner picked the sketches, then tried it on staging

## Not in this task

- Writing `total_pay` back on v1's payouts: nothing reads it

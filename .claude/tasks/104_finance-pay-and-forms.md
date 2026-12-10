# Task 104 — Finance: pay amounts, then cleaner forms

**Status: part 1 built 2026-12-10 on `fix/finance-pay` (finance integration test passes; read-only check on production: paid payouts now show their real amounts); part 2 waits on the owner's pick of the sketches.**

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

## Part 2: pockets and forms (sketches first)

From the owner's feedback, to sketch in ASCII before any code:

- **Pockets** scroll sideways: Cash, Bank and a new **Savings**
- **Start at 0:** every pocket starts at Rp 0 instead of "Count it to start"; Bank may go below 0 until counted
- **Balance check** with two choices: **Set balance** (what is really there) or **Add money** (money from outside, like the owner topping up)
- **Forms like New task:** one white card of rows; What for, From, Store and Date open the app's own pickers (sheets), not long button grids or the phone's date input (broken on iOS). The task form's date gets the same picker

## Done when

- Part 1: History, Insight and the bank's balance show real pay on staging; format, lint, typecheck, tests pass
- Part 2: the owner picked the sketches, then tried it on staging

## Not in this task

- Writing `total_pay` back on v1's payouts: nothing reads it

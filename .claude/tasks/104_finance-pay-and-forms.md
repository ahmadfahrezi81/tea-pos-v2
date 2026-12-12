# Task 104 — Finance: pay amounts, then cleaner forms

**Status: part 3 built 2026-12-12 on `feat/finance-forms`; the walk-through stopped at New task, the owner checks the rest on staging. Part 1 in PR #237. Finance integration test, lint, typecheck and tests pass.**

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

## Part 3: the owner's walk-through (2026-12-10/11, on the local copy)

- **Finance tab:** the actions as three square tiles (no heading); the month card shared with Insight: Profit, then Sales (↗) and Spent (↘), a ⚠ Not recorded chip at its corner that explains itself in a sheet; In/Out/Left are called Sales/Spent/Profit everywhere
- **Insight:** the month bar (‹ December 2026 ›), the month card, a chart of the picked month and the five before: sales up in green, spent down in red; Spent by type as before
- **A pocket's page:** a pencil beside the name renames it (no Edit button); the card says when it was last checked
- **History:** money in has the ↗ arrow
- **For ourselves** (the family business takes money for its own use; no wages yet): spending of type `owner` is no longer a business cost: the month's `ours`, out of Spent and Profit; Insight's chart stacks it in purple under the red, and the card shows it as its own line. Old owner spending moves there by itself
- **What for** offers Supply, Rent, Something else (its own name, saved as `other` with `finance_entries.title`) and, apart, For ourselves; Utilities, Equipment and Transport stay for old lines only
- **New spending:** "Add details"; Store always a row, "Store (optional)", only real stores with an × to clear; the day at most 3 months back; the receipt a row in the card, its photo a square under it
- **Balance check:** one card as Move money: the amount, then Pocket and What to do (Set balance / Add money) as rows with sheets; the amount stays when either changes
- **Editing a line:** no reason asked (only the family uses it): changing the amount shows "Was ~~Rp 340.000~~" under it, kept after saving (`finance_entries.amount_before`); History marks the line Edited and strikes the old amount under the new; Remove behind three dots at the top right, the menu named after the line, then the shared confirm sheet. "(optional)" marks what may be left (the red * for what must be filled is not built yet)
- **Receipt photo:** a tap asks Take a photo or From the gallery
- **One shared piece each** (the owner's ask): the header ⋯ with Remove and its confirm sheet is `RemoveMenu` (`@tea-pos/shell/RemoveMenu`: Tasks, a store, a finance line); Camera / Gallery rows are `SheetChoice` and a sheet's menu rows `SheetMenu` (`@tea-pos/ui/Sheet`: chat, the receipt photo, Remove)
- **From the review:** a line that explains a balance check stays spending from that check's pocket, within its gap; one pocket counted twice in one go is refused; Savings starts with the first pockets (December 2026), so earlier months still add up; an app from before still sending a reason is not refused
- **Open question:** times (store hours, a task's time) are picked in half hours now; is that enough, or do 07:15 and 09:45 need to be possible?
- **On staging (2026-12-12):** Something else is picked in the sheet, which closes; its name is a row under What for, typed on the page (typing inside a sheet lags). The header stays put and opaque, so iOS 27 paints the status bar its colour instead of blurring the page under it
- **Later, same rule:** renaming a pocket, a chat group's name and description, and Share's note still type inside a sheet
- **Left for staging:** New task, store hours, the orders chart, Pay confirm, the payslip, Home's Pay count; the receipt's camera and gallery on a phone

## Done when

- Part 1: History, Insight and the bank's balance show real pay on staging; format, lint, typecheck, tests pass
- Part 2: the owner picked the sketches, then tried it on staging

## Not in this task

- Writing `total_pay` back on v1's payouts: nothing reads it

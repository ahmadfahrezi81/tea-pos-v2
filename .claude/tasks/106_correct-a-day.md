# Task 106 — Correct a day and edit an order

**Status: done 2026-12-12, PR #244; the owner's feedback round on staging the same day is built on `fix/correct-a-day-feedback`.**

## The goal

Backoffice admins fix a store's day after the fact: opening balance, counted cash, expenses, and an order's items or the whole order. Each fix has a reason, is logged in the day's activity, posts a line in the store's chat, and the day's totals and unpaid commission follow. RFC: [Correct a day and edit an order](https://app.notion.com/p/43495a71540581f29bfad8dcbcb59e6d).

## The plan

1. **Migration** (`supabase migration new day_corrections`, additive): `store_orders` and `store_expenses` get `deleted_at timestamptz` and `deleted_by uuid → users`. No new table: the log is `tenant_activity_logs` (v1 lists only the types it knows, so new types stay out of its screens).
2. **Every read leaves out deleted rows** (`deleted_at IS NULL`): `orders.sql`, `days.sql`, `sales.sql`, `seller.sql` (totals, close, commissions), `chatevents.sql`, `finance.sql`.
3. **Go** (`internal/handler/corrections.go`, `auth.App("backoffice", auth.Admin).Idempotent()`, in the tenant):
   - `PATCH /days/{id}`: `openingBalance` or `actualCash` (only on a closed day), `reason`, `note`
   - `POST /days/{id}/expenses`, `PATCH /expenses/{id}`, `DELETE /expenses/{id}` (soft): type, amount, reason, note
   - `GET /orders/{id}`: the order with product ids and the active products, for the edit page
   - `PUT /orders/{id}`: items `{productId, quantity}`; kept items keep their price, a new one takes today's
   - `DELETE /orders/{id}` (soft): reason, note
   - Each one in one transaction: lock the day, change, count the totals again from the rows (the close's formula), count the day's commission again for each person whose payout is not paid, log it, post the chat line, announce `day` and `order`.
   - Refused: a day older than 3 months (`day_too_old`), counted cash on an open day (`day_not_closed`), "Something else" without a note (`note_needed`).
   - Reasons, picked: `wrong_amount`, `counted_wrong`, `forgot`, `twice`, `wrong_items`, `cancelled`, `test`, `other`.
4. **Chat:** a new event `day_fixed` in the store's chat ("Owner fixed Sun 7 Dec: counted cash Rp 1.200.000 → Rp 1.240.000 · Counted wrong"), in `chatevent/text.go` and `packages/chat/events.ts`.
5. **Activity:** the day's activity shows the new types (`opening_balance_updated`, `actual_cash_updated`, `expense_*`, `order_updated`, `order_deleted`) with before → after and the reason.
6. **Screens (backoffice):**
   - The day (`DayView`, given the day's address when the caller is an admin): ✎ on Opening and Counted, each expense opens its page, `+ Expense`.
   - Pages under the day: `opening`, `counted`, `expense` (new or `?id=`), each an amount, a reason list, a note line, Save; the expense page also Remove.
   - The order card's ⋮ (backoffice admins): Edit order, Delete order, both pages under the store's orders.
   - `ReasonField` (reason rows, a note line when "Something else"), shared by every page.
7. Integration test `tests/integration/corrections_test.go`: totals, commission (pending vs paid), soft delete, too old, the log.
8. What's new line for the backoffice.

## Found while building

- Taking a line out of an order erases that line (`store_order_items` has `quantity > 0`, so it cannot be kept at 0); the day's log keeps the order as it was, before and after.
- The order's log is `tenant_activity_logs`, not a new table: v1 lists only the types it knows, so the new ones stay out of its screens.

## Owner's feedback, 2026-12-12 (staging)

- **No reason list:** every fix asks only "What happened", typed and required. A list to pick from and then a note anyway was one step too many. Go drops `reason`; the activity and chat show the note.
- **Edit expense like a Finance line:** no Change / Remove switch. The page changes it; the header's ⋯ has Remove expense, and its confirm sheet asks "What happened" before the red Remove.
- **Edit day from the ⋯:** the day's header ⋯ holds Share and Edit day (a page listing the cash and the expenses), not pencils on the tiles.
- **Copy order ID on top** of the order menu, in the same rows as Edit and Delete.

## Done when

- Fixing each thing on staging changes the day's totals, Finance and the seller's pay (while unpaid) to match.
- A deleted order is gone from Orders, the day, sales charts and totals, and still in the table.
- The integration test passes; lint, typecheck, tests green.

## Not in this task

- The seller asking for a fix from the seller app (later, with the seller release).
- QRIS orders (not used yet).
- Hiding deleted orders in v1.

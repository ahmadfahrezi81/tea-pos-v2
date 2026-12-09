# Task 097 — Finance, part 1

**Status: built 2026-12-08 on `feat/finance`, PR into `staging` for the owner to try there. After the owner's local rounds: two fixed places (Cash, Bank) made by themselves, no setup screen; the tab like a bank app (Jago style) with a page per pocket, Insight (a year of In and Out) and a History page with search and filter. Format, lint, typecheck, tests, build and the finance integration test pass.**

## The goal

The Finance tab, as decided in [RFC: Finance, the company's money](https://app.notion.com/p/42f95a7154058138b949fe7ceb98bb3b): money from the app comes in by itself (closed days, store expenses, payouts), other spending is typed when someone wants to, and a balance check now and then shows what nobody recorded. Backoffice admins only. The owner tries it locally on a copy of staging (`scripts/local-db.sh backoffice`) before anything reaches staging.

## The plan

1. **Migration** `supabase migration new finance`:
   - `finance_places`: exactly two per tenant, the cash and the bank (`kind`, one each), made the first time Finance opens; `name` is optional (empty shows Cash or Bank; the owner can rename Bank to BCA)
   - `finance_entries`: tenant, `on_date`, `amount` (bigint rupiah, positive), `from_place` (null: money in), `to_place` (null: money out), `type` (`supply | rent | utilities | equipment | transport | owner | other`, null for a move), `store_id` (optional), `check_id` (set when it explains a check's gap), `note`, `photo_path`, `created_by`, `updated_by`, `deleted_at`, `deleted_reason`. Checks: an amount above 0; a place on at least one side; a type unless it is a move
   - `finance_checks`: tenant, `place_id`, `at`, `counted`, `expected`, `created_by`
2. **The lines** (one SQL query, nothing copied): typed entries ∪ closed days ∪ store expenses ∪ settled payouts, each with its source kind and id, so a line opens where it came from
   - **A closed day** puts its counted cash minus the morning float (`actual_cash − opening_balance`) into Cash in hand: the float goes back out the next morning, so it is not income. Store expenses are already out of that cash, so they count in the month's Out by type, not again in the balance
   - **A settled payout** comes out of the bank
   - **Expected** for a place = its last check's counted + every line since. Before its first check a place has no balance: "Count it to start"
3. **Routes** (`api/internal/contract/finance.go`, `handler/finance.go`), all `auth.App("backoffice", auth.Admin)`, live kind `finance` on the tenant topic (and refetch on `day` and `pay`):
   - `GET /tenants/{t}/finance?month=`: places with balance and last check; the month's In (sales), Out by type, Not recorded, Left; last month's beside it
   - `GET /tenants/{t}/finance/lines?month=`: a month's lines, newest first, at most 500 (a month is small; no paging)
   - `POST /tenants/{t}/finance/checks`: the counts and the gap's explanations, one transaction, `.Idempotent()`. What a place should hold is its balance on `GET /finance`, so no `GET /check`
   - `GET /tenants/{t}/finance/entries/{id}`: one entry, to change
   - `POST /tenants/{t}/finance/entries`, `PUT …/{id}` (with a reason), `DELETE …/{id}` (soft, with a reason): `.Idempotent()` / `.Repeatable()`
   - `GET /tenants/{t}/finance/months?month=`: the 12 months up to that one, oldest first, for Insight's chart
   - `PUT /tenants/{t}/finance/places/{id}`: rename only (`GET /finance` makes the two places)
   - Receipts upload with the `reimbursement` purpose (its private bucket); the view `finance_lines` keeps the tables' row security (`security_invoker`)
4. **Integration tests** (`tests/integration/finance_test.go`): a day, an expense and a payout land as lines; expected after a check; a gap explained and the rest Not recorded; a move changes no total; an edited entry keeps its reason; a guest is refused
5. **Backoffice** (`apps/backoffice/src/finance/`), from the RFC's sketches:
   - **Finance tab, like a bank app (Jago):** a white card with Total money and the two coloured pockets (cash, bank); three tiles (Spending, Move money, Balance check); This month (In, Out, Left) opening Insight; the latest 5 lines with See all
   - **A pocket's page** (`/finance/cash`, `/finance/bank`): what it holds, its name to change (like BCA), the three tiles starting from it, its latest lines
   - **Insight** (`/finance/insight`): In and Out per month for a year as bars (a tap picks the month), that month's card (Not recorded only when there is one, Left, last month) and Out by type (a split bar and rows)
   - **History** (`/finance/lines`): grouped by day (Today, Yesterday, Sun 7 Dec), an icon per kind, a search box and a filter (kind, pocket); one month at a time
   - **The month bar** (`MonthStepper`, shared with seller's My pay and My claims): the year in the brand colour, no ▾
   - **+ Spending:** how much, what (type), from (place), store (optional), date, note, receipt photo (optional, `PhotoInput`). **Move money:** how much and which way (Cash → Bank or Bank → Cash)
   - **Balance check:** each place's count with what was expected and the gap; explain the gap in a tap (a type and an amount, + another); the rest Not recorded
   - **A line:** a typed one opens to edit or remove (a reason asked); an automatic one opens where it came from (the day, the payout)
   - Words in an area file (`areas/finance.<lang>.json`); big numbers in rupiah, every button a word, nothing swipe-only
6. **What's new:** one line for the backoffice

## Owner's part

- Try it locally: `scripts/local-db.sh backoffice` (a copy of staging with this branch's migration; staging is only read), then staging after the PR

## Open questions

Defaults I will build with unless struck out:

- **A day's cash** goes in without the morning float (`actual_cash − opening_balance`), since the float goes back to the store next morning
- **Pay** comes out of the bank

## Done when

- `pnpm format:check`, `pnpm lint`, `pnpm typecheck`, `pnpm test`, `pnpm build` and the finance integration tests pass
- The owner tried it locally, then on staging

## Not in this task

- **Purchases with items and quantities:** with Supply (Center). Until then Supply spending is an amount and a note
- **The Center's handover count and Cash screen:** with the Tea-Center app
- **The 7-day check reminder on Home:** with Home's "Needs you"
- **Assistant tools** (`finance`, `spending`, `move_money`): [RFC: Assistant and MCP](https://app.notion.com/p/43095a71540581e4add8ccfcf48fbf18)
- **Paging History past 500 lines a month, and one admin gate for every finance page:** later, if needed

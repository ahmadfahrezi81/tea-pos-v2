# Task 149 — Supply, in the Office and the Tea-Center

**Status: in the PR into staging of 2026-12-29, built 2026-12-24, tests pass; to check with the owner. Task 158 replaced the Items page, cups per unit, "thrown away" and "higher is a purchase".**

## The goal

Know how much sugar, tea, cups and the rest is left, by recording only two things: what was bought, and now and then what is really there. An item behaves like a pocket in Finance. [RFC: Supply](https://app.notion.com/p/42f95a7154058124ae56e9eb84a4c0dd), items 1 to 7, 11 to 14, 24, 25, 28, 31, 32 and flows 1 to 4 and 6. By hand here; the Assistant is task 150.

## The data (one migration)

All with `tenant_id`, RLS on without policies (Go is the only way in), soft deleted, `created_by`, and `updated_by`/`updated_at` where a row can change. Amounts are `numeric(12,3)` in the item's own unit, prices `bigint` Rupiah. Use is kept **per 100 cups**, as people say it: per cup, 0,0035 kg would be rounded to 0,004.

- **`supply_items`:** `name` (unique per business, upper and lower case the same, among the ones not deleted), `unit` (text, at most 20), `pack_name` and `pack_size` (both or neither: "pack", 50), `per_100` (use for 100 cups; null: does not go down by itself), `cover_days` (3), `check_every` (days, null: no reminder), `watched` (warnings, task 151), `sort`
- **`supply_entries`:** `item_id`, `kind` (`bought`, `waste`), `amount` (> 0), `amount_before`, `bought_on` (date), **`at`** (when it counts from, below), `check_id` (it explains that check's gap), `price` (this item's own share, only with a cost), `entry_id` (the spending in Finance). **Without a live spending, a purchase has no price**, `note`
- **`supply_checks`:** `item_id`, `counted`, `expected` (null at the first one), `at` (when it was counted), `created_by`, `deleted_at`, `deleted_by`. Written like `finance_checks`

**`at` settles flow 6 without special cases.** What is left = the last check's `counted` + every entry with `at` after it and no `check_id` (waste is minus) − the cups sold since × `per_100` ÷ 100. So `at` is: now for something bought today; the bought day at noon for an earlier day; just before the check when it was already on the shelf, just after it when it was not. 

**Taking back a check** makes the one before it count again, with everything after it. Purchases it had found lose their `check_id`, so they count again; waste that explained it goes with it, since its amount came from that count.

**A count is dated when it was counted,** not when it was saved: from the screen that is now, from the Assistant the moment of the message, since a card may be tapped an hour later. The body carries `at`, never in the future and at most a day ago, and `expected` is worked out for that moment.

## Go

1. **`internal/domain/supply.go`**, pure, with unit tests: units (g and kg, ml and litre into each other, a pack into its content; any other word only into itself), what is left, a normal day, days left, `at` for a date and a check, and the better `per_100` it offers (when the last 3 gaps go the same way and by 10% or more)
2. **Cups sold** (`db/queries/supply.sql`): `total_cups` of closed days, orders only for days still open and for the day of the check. In both, only orders after the check's `at`: a day left open since before the count must not count again. Stores that are not `fake`, one also when it is closed for good. `store_orders.created_at` and `closed_at` have no time zone and are UTC. A normal day is the last 14 full days divided by 14, or by the days since the first sale when there are fewer
3. **Access for two apps:** a route belongs to one app today. `auth.App(…).Or("center", auth.Member)`: a caller from that other app needs that level there; the spec's `x-access`, the middleware and the permission test read both. Supply reads: Office guest or Tea-Center member. Supply writes: Office member or Tea-Center member. **Costs: Office member only.** The caller's app is the one they speak for (task 148, step 7)
4. **Prices never leave for the Tea-Center:** the handler leaves out `price`, the total and the number of purchases without a price unless the caller is in the Office. It also refuses a cost inside `POST /entries`, and `noPrice`, from the Tea-Center. A test goes through every Supply route as a Tea-Center member, both what comes out and what is sent in
5. **Routes** (`internal/handler/supply.go`, `internal/contract/supply.go`), all under `/tenants/{tenant}/supply`:

| Route | What it does |
| --- | --- |
| `GET ""` | Every item: left, a normal day, days left, last check (when, by whom), watched. In the Office also how many purchases have no price |
| `GET /entries` | Purchases, newest first, paged; `noPrice=true` for those |
| `GET /items/{id}/history` | One item's purchases, waste and checks, paged |
| `POST /entries` | A list of 1 to 30 lines (item or a new item, amount, unit), the date, and optionally the cost (below). All or none. `POST /entries/preview` saves nothing and answers what it would do: the lines as understood, days left after, the same purchase already saved, already counted or the same day as a count |
| `POST /costs` | The cost of 1 to 30 purchases: one total or the prices apart, paid from, receipt, and optionally the Finance check it was part of. Refused when one of them already has a live spending (`supply_has_cost`), with the rows locked, so the screen and a card can't both save it. `POST /costs/preview` too |
| `PUT`, `DELETE /entries/{id}` | Change or remove one, or say it was or was not in the count |
| `POST /checks` | A count of 1 to 30 items, each with what explains the gap, and when it was counted. `POST /checks/preview` too |
| `DELETE /checks/{id}` | Only an item's latest; purchases it had found stay and count again, its waste goes |
| `POST /items`, `PUT`, `DELETE /items/{id}` | The list. Changing the unit is refused once it has entries, except into its own kind (kg to g), which converts them |

   **Why previews have their own address:** they are `.Repeatable()`. On the same route, a preview and its save would share an Idempotency-Key check that does not look at the address's `?…` part, and the save would get the preview's answer back.

6. **A cost makes one Finance entry** (`type = 'supply'`, from the pocket, the receipt) in the same transaction, through the same function as `createFinanceEntry`, and sets `entry_id` on its purchases. When that pocket was checked after the purchase and the check still has that much unexplained, the answer asks "Was this part of the missing Rp …?"; a yes sets the entry's `check_id`, so the money is not counted twice
7. **Finance keeps to it:** a spending linked to purchases can't become another type (`supply_entry_type`). Removing it leaves the stock, and those purchases have no price again. Removing a purchase leaves the spending, and the answer says so. **Taking back a pocket's check** deletes everything that explained it today (`DeleteFinanceCheckEntries`): a spending linked to purchases stays, and only loses its `check_id`
8. **Live updates:** kind `supply` on the tenant's topic, `finance` too when a cost is saved. Nothing is written when a cup is sold, so an open Supply page also follows `order`
9. **Activity log:** a line for each purchase, count, change and removal, as Finance does

## Screens

One new package, `packages/supply` (`@tea-pos/supply/<Name>`), as `packages/chat` is: both apps' route files only point at it. Words in a new area, `supply.<lang>.json`. The look is Finance's, no drawings (the owner, 2026-12-24); what Finance has and Supply needs moves to `packages/ui`, never copied.

- **Supply** (`/supply`, replaces both empty pages): **Bought** and **Recheck** as two big buttons; the items that run out first with their days left; the rest with "checked 3 days ago"; in the Office, "2 purchases have no price"
- **First time:** the list is empty, with "Add an item". The app knows no items of its own: sugar, tea and cups are only examples in these files
- **Bought:** the whole list, fill in only what was bought; the unit beside each, a tap changes it to the pack; "New item"; the date; in the Office "Total paid (you can skip this)", then Paid from and Receipt. One Save. A warning, never a refusal, for the same purchase twice; "Already counted on Tuesday" with one tap to change it
- **Recheck:** filled in with what the app thinks, change only what is wrong; per item with a gap "What was it?" (a purchase nobody recorded, thrown away, not sure)
- **One item:** left, days left, "Uses about 4 kg for 100 cups", its history; Edit: name, unit, pack, how much 100 cups use, days to have in stock, how often to check, warnings on or off
- **A guest** sees it without buttons, the Tea-Center without prices

## Claude's choices, to strike out or change

- **No item is fixed in the app** (the owner, 2026-12-24: a normal supply list). A new item needs only a name and a unit. The rest is optional and starts empty: pack, use per 100 cups, how often to check, warnings; days to have in stock starts at 3
- **Usual units:** gram, kg, ml, litre, pieces, bottle, pack; anything else typed by hand
- **Below zero** is shown as 0 with "please recheck"
- **A pack without a size** is counted in packs

## As built

- **No `sort`:** the list goes by what runs out first, then by name. A count also keeps the cups sold and what they used (`cups`, `used`), so the better number for 100 cups can be offered from the last 3
- **Recheck saves only what is ticked.** Each item shows the app's number; tick it when right, or type another. "All right, tick all" does the whole list. Otherwise an item nobody looked at would be saved as counted
- **Before saving** asks once, in one sheet: the same purchase twice, whether it was already there at the last count, and whether a pocket's missing money was this
- **Moved to share with Finance:** the pocket and receipt rows (`@tea-pos/shell/pockets`), the big buttons (`@tea-pos/shell/ActionTiles`), decimals in `NumberInput`. The receipt's "didn't upload" line had no words in Finance; it has now

## Tests

Unit: every rule in `domain/supply.go`, with the RFC's example (1.640 left, 13 days). Integration: flows 1 to 4 and 6; a check taken back; a corrected order; a fake store; the cost once, twice with the same key, twice with two keys (refused), explaining a pocket's check, and that check taken back; a count saved an hour after it was made; guest, member, Tea-Center member and seller on each route; both screens' answers with and without prices. The day's sums stay under 50 ms on a year of days.

## Owner's part

- After the release: the first list and the first count, by hand or told to the Assistant

## Done when

- The tests pass, and checks 43 to 45, 47 and 56 of the testing page

## Not in this task

- The Assistant (150), messages in VIP (151), news (153)
- Cost per cup and what is missing (items 21 and 22): after a month of real use
- Stock per store (item 27), cooking

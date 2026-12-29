# Task 151 — Supply's messages in VIP

**Status: in the PR into staging of 2026-12-29, built 2026-12-24, tests pass; to check with the owner. Task 158 replaced the evening reminder (now Monday's stock check) and "buy about N".**

## The goal

Buy before it is gone. In the morning one message in VIP when sugar runs low, with how much to buy and why; in the evening a reminder of what needs a look. Silence when all is well. [RFC: Supply](https://app.notion.com/p/42f95a7154058124ae56e9eb84a4c0dd), items 7, 8, 15 to 18 and 29, flow 5.

## The plan

1. **Two jobs** (`internal/jobs`, two lines in `jobs.Schedules`): `supply_warning` at 8:00 and `supply_reminder` at 19:00, production and staging the same. Businesses without items are skipped
2. **The warning** (`domain/supply.go` decides, `internal/chatevent` posts to `VIP()`), only for items that are `watched`:
   - **Low:** days left under `cover_days`
   - **Holiday:** 10 days before one, `cover_days` counts as 7
   - **Price:** Bank Indonesia's price 3% above the lowest of the last 8 weeks; or our own last price 3% above the one before. The message gives only the percentage, never our own price: someone in VIP may have no Office access
   - One message with every reason in it: "Sugar: about 15 kg left, 3 days. Is that right? If so, buy about 30 kg"
3. **How much to buy:** a normal day × days to cover × `per_100` ÷ 100 × 1,3, less what is left, rounded up to a whole kilo or pack
4. **Once per reason:** a message has one key, and this one may hold several reasons, so what was told is kept apart: table `supply_told` (`item_id`, `reason`, `told_at`, `ended_at`), one open row per item and reason, written in the message's transaction. Each morning the job first ends the rows whose item was bought, or counted above the limit, after `told_at`; a "yes, that is right" ends nothing. Then it posts only when there is a reason without an open row, and names only the new ones
5. **The evening reminder:** one message with only the items due: `check_every` days since the last check. Items that go down by themselves join after 30 days without one. Nothing due, no message. An item stays in the message each evening until it is checked, at most 3 evenings in a row, then weekly
6. **Events** `supply_low` and `supply_check`: numbers only, words in both languages in `chatevent/text.go` and `packages/chat/events.ts`. Each carries a new link kind, `supply`, a card that opens Supply in the Office and the Tea-Center (`links.tsx`, `chat_links.go`). VIP people in the seller app see the words without a card that opens
7. **Holidays:** a list in `internal/domain/holidays.go`: the start of Ramadan, Eid al-Fitr, Eid al-Adha and Christmas, 2027 and 2028, from the government's dates. The job logs an error (it reaches PostHog) when fewer than 90 days of the list are left
8. **Bank Indonesia's price**, the one thing here that only exists for sugar: `supply_items.market` (empty, or `sugar`), chosen under the item's Edit as "Also watch the market price of: Sugar". Nothing is guessed from an item's name. Table `supply_prices` (`week`, `province`, `commodity`, `price`), for all businesses together. The warning job fetches it on Mondays, one try more on Tuesday; kept to our own province, local sugar (`com_21`), from the table tested on 2026-12-24 (`bi.go.id/hargapangan`). No answer: a warning in the log, and the rest works without it
9. **`cmd/worker --once supply`:** runs both now, for staging and the checks

## As built

- **`internal/supply`:** what is left of each item moved out of the routes, so the screens and the messages share one sum. The market's price is read there too
- **Bank Indonesia:** no page of theirs has terms about reading the table, its `robots.txt` allows it, and nothing forbids it, so step 8 is in: one request a week. Its columns are read by their order, since it calls the week before "Nov 2026 (I)" "Nov 2026 (V)"
- **When a reason ends:** low and a holiday as planned. The market price once it is back under 3%; our own price never, it is told once per purchase, within 7 days of it
- **Holidays:** 2027 from the government's decree of 15 September 2026, Ramadan from its calendar. The three Islamic ones of 2028 are worked out, to be set right when that year's decree comes
- **The seller app** gets the words without a card

## To talk about with the owner

- **How much to buy:** with 3 days to cover, the formula says to buy enough for about 4 days, so whoever follows it is warned again a day or two later. The RFC's example (15 kg left, buy 30) is 7 days. Proposal: always buy for 7 days, still warn at 3

## Claude's choices, to strike out or change

- 8:00 and 19:00, 10 days before a holiday, 7 days of stock then, 3%, 30% extra: numbers to start with, each a constant in one place
- Which holidays count: the four above
- The province is one constant for now; a second business in another one makes it a setting
- **Bank Indonesia's terms are read before building step 8.** If they forbid it, step 8 is left out, the owner is told, and our own prices stay

## Tests

Unit: every reason, the amount to buy, the key. Integration: low, bought, low again (two messages); a "yes" (none); nothing due (none); two businesses; Bank Indonesia not answering.

## Owner's part

- Nothing to click

## Done when

- The tests pass, and checks 46 and 57 of the testing page

## Not in this task

- Answering in the message's thread: task 152. Until then, on the Supply screen or to one's own Assistant
- News: task 153. Warnings for other things than sugar: a switch on the item

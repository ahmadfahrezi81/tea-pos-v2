# Task 158 — Supply: the stock check, and the app's own guess

**Status: in the PR into staging of 2026-12-29, built 2026-12-25, tests pass, looked through on the local copy, waiting for the owner's check.**

## The goal

The app works out what is left, people only fix it: every Monday all items, any day one item. It says how long things last, never how much to buy. [RFC: Supply](https://app.notion.com/p/44195a7154058150a264dfe993e608e9); why it guesses this way is in [the experiment](https://app.notion.com/p/44195a715405817c8f32f5a76be8063d).

## Two things people do

| | What it does |
| --- | --- |
| **Purchase** | Adds what was bought |
| **Adjustment** | Says how many are left, higher or lower. A stock check is an adjustment of every item at once |

**An adjustment is never a purchase,** also when it goes up: a typo put right goes up too (the owner, 2026-12-25). Today a higher number is saved as a purchase and the counting page asks "did you buy it?"; both go away. "Thrown away" goes away too, it is an adjustment down.

## The plan

### 1. The data (one migration)

- `supply_stock_checks` (who, when), and `supply_checks.stock_check_id`: a count belongs to a stock check, or stands alone
- `supply_recipes`: the recipe; first plain text read by the model, now free lines in groups (task 159)
- `supply_items` loses `cups_each`, `cover_days` and `check_every`. `watched` (tell VIP) stays, and so does `market`, for sugar, without a switch in the form. No item exists on staging or production yet

### 2. The guess (`internal/domain`, with unit tests)

- **Left = last count + bought since − what the cups sold since took out.** Only the drinks an item goes in count (157's links): sugar no Tawar, a syrup only its own flavour
- **How much a cup takes** starts from the recipe and is corrected by the last 4 counts together, once 5 packs or bottles are gone. Without a recipe it starts at the third count
- **Learns nothing from:** a count equal to the guess, one higher than is possible (last count + bought), and all but the last count of a day (a typo and its fix)
- When the recipe and the counts are far apart, the item's page shows both
- Worked out when a page opens, not stored: the same answer as calculating it early on Monday, and right on any other day too
- **Lasts:** left ÷ what a normal day takes, the last 14 days. Decimals inside, full ones shown

### 3. The API

- The same addresses. An item answers its guess, how many days it lasts, and what we use in a week
- `POST /supply/checks` takes one item or a whole stock check. A count of zero, up or down is fine, no question back
- `GET /supply` says whether this week's stock check is still due: since Monday, until one is saved. One item adjusted doesn't count as it
- `POST /supply/receipts`: a photo becomes a job in the worker, the model reads it (`internal/model`, the Assistant's), and the lines come back by a live update. It saves nothing
- `GET` and `PUT /supply/recipe`: plain math, no model since task 159

### 4. The screens (Office and Tea-Center)

- **Front page:** on top, while due, the banner "Stock check is due"; it can't be closed. Then a search and a 3-dot button (a sheet: New item, Stock check, and Recipe in the Office), the 10 items that run out first, "Show all" opening the rest in place, the latest changes. The + is Add purchase. The Items page goes away
- **Stock check:** "How many are left?", every item filled in, − and + or typed, one Save. A changed one says "We guessed 20". No ticks
- **One item:** the same question on its page with its own Save; how long it lasts, what we use in a week, its latest changes
- **Add purchase** (was "What did you buy?"): every item at 0, − and + or typed, New item. "Fill in from a receipt photo" fills in the same list; everything can still be changed before Save. What the photo has and our list doesn't is shown, to add or leave out. Total paid is optional
- **History:** a stock check is one row ("13 items, 2 changed") that opens; Purchase, Adjustment and Stock check as filter. The orange "No price" goes
- **An item's form:** icon, name, unit, used in, tell VIP. Usage, Running low, Market price and Remind us go
- **Recipe:** free lines in groups people name (task 159). Office only
- **Batteries:** full at 2 weeks or more, red under a week (later: under Low stock's days, see As built)

### 5. VIP

- Monday 8:00: "Stock check today", which opens it. Tuesday once more when nobody did it, then quiet. It replaces the evening reminder
- The morning warning and the one before a holiday stay, for items with "tell VIP", without "buy about 31 packs"

### 6. The Assistant, last

Its Supply tools follow: no cups per unit, no thrown away, a higher count is no purchase. The evals again, the two that still fail first ("something new", "receipt by hand").

### 7. Around it

Help, What's new, the testing page, and 149, 150, 151 and 156 say what 158 replaced.

## As built

- The + opens Add purchase and Stock check; the 3 dots keep what is rarely needed, New item and Recipe (the owner, 2026-12-25)
- An item's page has the 3 dots too, instead of an Edit button: Edit item and Remove item; the edit form no longer has its own menu (the owner, 2026-12-25)
- **Low stock** (the 3 dots, Office admins): under how many days an item is low, 1 to 14, one number for every item, 3 to start with (`supply_settings`). Red and VIP's message both go by it (it was 7 and 3); the week before a holiday stays 7 days (the owner, 2026-12-25)
- The number shown is rounded to the nearest whole one, not down: one pack just opened still counts as one
- The guess looks at the counts of the last 120 days, so the page stays fast
- "Add the price" of a saved purchase stays, on that purchase's own page; only the orange "No price" is gone
- A receipt's total is the whole receipt's. When something on it is left out, the form says to lower it
- The model reads receipts in `internal/supply/reader`, with a higher cap on its answer than the Assistant's (it stopped halfway at 2,000). Tested on the real model by `TestReading` in the evals
- An item's page only shows: what is left with its days in a ring, then used per week, last checked and checked by, then Used in (the drinks, with Change) and History. A low item has a red warning on top ("Runs out today"); its X hides it until the page is opened again. **Adjust** opens its own page (`/supply/<item>/adjust`), as Low stock's: the number with its pencil, − and + under it, Save at the bottom. A tap on a number between − and + selects it, so typing replaces it
- **Add purchase** has what was bought on top ("Bought · 2", with − and +), then Total paid and the day, then every other item with a search; + moves one up, 0 sends it back. Not every item at 0 any more (the owner, 2026-12-26). The stock check stays one list that doesn't move, soonest to run out first; its button says how many were changed. An item whose guess went below zero stays empty there ("Count it") and is left out until it has a number, as on Adjust
- VIP's stock check message has a card with "Open stock check", the morning one "Open Supply": both had a link that chat never drew

## Owner's part

- The list of items with their units, and one real count of everything before the first Monday
- 2 or 3 photos of real receipts, to test the reading
- The recipe checked; until then rough amounts are used (in Notion, never here: this repo is public)
- Tea left at closing: is it thrown away, with the sugar already in it? Not needed to build, the counts correct it

## Done when

- Selling Leci takes from its syrup, Tawar takes no sugar
- 20 corrected to 25 on an item is an adjustment in History, adds no purchase and teaches the guess nothing
- The banner is there on Monday, stays after one item is adjusted, and goes after a stock check
- A receipt photo fills in Add purchase, and nothing is saved before Save
- The Tea-Center shows no price and no recipe
- The app nowhere says how much to buy

## Not in this task

Stock per store, prices in reports, gas and soap (by the week), news (153).

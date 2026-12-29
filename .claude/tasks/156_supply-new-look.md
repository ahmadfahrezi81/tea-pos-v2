# Task 156 — Supply: a bottom tab with a new look

**Status: in the PR into staging of 2026-12-29, built 2026-12-25. Task 158 replaces its Items page, the ticks, "more is a purchase" and the cups per unit.**

## The goal

Supply reads at a glance, as Finance does, and works with 15 items or more. The owner picked the drawing on 2026-12-24.

## The plan

1. **The Office's tabs:** Supply takes Tasks' place at the bottom; Tasks is first in More and in Home's tiles
2. **The main page, at a glance:** the 10 items that run out first, two in a row, each a battery: a ring that empties with the days left (full is a week, or twice the days wanted), red with a red ! on the corner when it is time to buy, orange for the two days before that, else green; grey when the days are not known. No heading; See all is under the last tile. Under it the 5 latest changes. A floating + is a purchase. Dropped by the owner on the way: the calendar, the bars, the big button, then the card with "Enough until" and the cups chart
3. **A picture per item:** white on its own colour (`icons.tsx`), guessed from the name in English and Indonesian, another picked in the item's form (`supply_items.icon`)
4. **Items (See all):** a search from 9 items on, Add in the header, Adjust all, then Buy soon, Still enough and the rest, no bars
5. **An item's page:** a white card with the front page's ring (what is left, for how many days, who checked, how fast it goes); under it **Adjust** (`AdjustCard.tsx`), a card with the same number to change: − and +, and a tap to type. How much more or less shows under it. **Less asks nothing** (it was used up, the cups are only a guess) and saves a count; **more is a purchase** of today, its price asked in the Office but never needed. Then its latest 5. No separate Adjust page. Adjust all: a circle to tick what is right, a tap on the row to change it in a sheet with the same − and + (`AdjustSheet.tsx`), which asks only for more whether it was bought; VIP's evening reminder opens it
   **Its form** (`ItemForm.tsx`, for a new one too): the icon on top, a tap to pick another, then one card with a line only between its three groups, as Finance's: what it is (name, unit), how fast it goes (Usage: 1 bottle for 100 cups), and when to say something (running low, tell VIP, market price, remind us to count). A row shows its answer and opens a sheet to change it, with the explanation there.
   **Whole units:** everything is counted in the full ones on the shelf, never kg or ml: pack, bottle, box, sack or pcs, picked, not typed. An item keeps how many cups one is enough for (`cups_each`), and what is inside a pack is not kept. Behind the screen the open one is still followed, for the days; the screen shows full ones, or "under 1 bottle". A count equal to what is shown keeps the open one as far as it was. The Assistant asks how many packs when someone says kg
6. **What did you buy (the + on the front page):** several items on one receipt; starts empty with the list open (`AddSheet.tsx`): pick an item, say how many, Add; each is a row to change or remove, then the total and the day
7. **History (See all):** as Finance's: a search, a filter (type, item), and one month at a time (‹ December 2026 ›), by day; four or more items counted together are one row that opens into a plain list (item, amount, and the difference when there was one), fewer show as they are. A purchase without a price says so on its own line (no row on top). An item's page shows its latest 5, and See all opens History on that item. `GET /tenants/{tenant}/supply/history?item=&month=` (a whole month, or the latest 60 lines) replaces `/supply/items/{id}/history`. The month bar is shared with Finance (`@tea-pos/shell/MonthBar`)
8. Help and What's new say it the new way

## Done when

- Bought, Adjust, Adjust all, Add and History work with 18 items, in the Office and the Tea-Center
- The Tea-Center shows no price

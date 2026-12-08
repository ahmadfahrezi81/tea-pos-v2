# Task 096 — Home shows the business, Store shows the stores

**Status: in review 2026-12-08 on `feat/home-store` (the owner tried it on local prod and asked for the PR); Home got the slim sales panel with a ticker change line on the way.**

## The goal

Store does two jobs today (running the stores and watching sales), so a routine sits four taps deep (More → Store → Store settings → a store → Routine). Split it: Home is today's business, Store is only the stores.

## The plan

1. **Home** (`src/home/Home.tsx`):
   - The area shortcuts become one row of small chips on top that scrolls sideways (icon and word, as filter chips), not big tiles
   - Below: the date and store pickers, the sales panel (with a "Day by day" row to the analytics), each store's day card, Latest orders with "See all" (Orders). Moved from `store/StorePage.tsx` / `StoreList.tsx`, not rewritten
   - The `UnderDevelopment` block goes
2. **Store** (`/stores`): the store list only. Search and status filter on top, "Routine for every store" row, the stores with their status badge, a + to add a store
3. **A store's page** (`/stores/$storeId`): details card with "Edit details" (the form from Store settings), today's routine (ticks), the routine list with "+ Add to routine" (its sellers: later, a suggestion)
4. **Routes:** the Store area is `/stores` (list, `add`, `routine` for every store, `$storeId`, `$storeId/edit`); one store's sales stay at `/store/$storeId/…` so chat's links to a day keep working, reached from Home's store cards; `/store` and `/store/settings/*` redirect
5. **Finance** stays under development (pay and expenses later)
6. **What's new:** one line for the backoffice
7. Words: `areas/store`, `areas/home` (new if needed) in both languages

## Done when

- `pnpm format:check`, `pnpm lint`, `pnpm typecheck`, `pnpm test`, `pnpm build` pass
- A routine is two taps from Home (Store → a store); today's sales are on Home with no tap
- The owner tries it on staging

## Not in this task

- New numbers or charts on Home (only what Store shows today moves)
- Finance's own screens
- A Gojek-style grid (3 core buttons, the rest, More opening a sheet of every area): when there are about 8 areas; until then the chips (the owner, 2026-12-08)

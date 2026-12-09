# Task 098 — UI feedback round: Home, Store, Finance, Seller

**Status: built 2026-12-08 on `feat/ui-feedback` from the owner's local feedback round, PR into `staging`. Format, lint, typecheck and tests pass.**

## The goal

The owner's feedback after trying Home, Store and Finance (097) locally: fewer taps, cleaner empty states, the same picker in both apps, and two phone layout bugs.

## The plan

1. **Picker card** (`packages/ui/controls/PickerButton.tsx`): no icon; the up-down chevron at the right edge; smaller padding. Seller's store card (`StoreLabel`) the same: one store shows only its name, no chevron.
2. **Store and date sheet** (`DateRangeSheetView.tsx`): opens on a menu on the app's grey (`Sheet` `grey`, `Drawer` `surface`), with the first three stores and the first three date presets in Home's frame, each with See all. Seller (`only`): the calendar (compact) or the months right under its stores.
3. **Home and Store** (`apps/backoffice/src/store/`): the range picker is the top of the sales card (`RangeBar bare`); Orders and Analytics rows removed from Home; a store not open yet shows only its hours; no sales draws a flat line with the chart's ends and a dash for the change; picking a store from Home pushes (back returns Home), between a store's screens it replaces.
4. **Finance total** (`FinanceTab.tsx`): its own card like Home's Sales, with the change since the chart's first day (`Change`, shared with Home) and a bare `Sparkline` of each day's end over the last 30 days; Cash and Bank under it; tighter tiles and gaps. Go: `FinanceTotalsAt` (today's balance less what moved since each time, and each check's gap), `totals` on `GET /finance`.
5. **Phone bugs:** the connection banner sits over the tabs and keeps no home-bar room (it was thick on iPhone); the footer drops its home-bar room while the keyboard is up (`globals.css`, `.shell-footer`).
6. **Switch** (`Segmented` `lg`): icons, taller, the picked pill lifted by a shadow; seller's POS / Manage uses it instead of its own copy.
7. What's new lines for 2026.12.7.

## Done when

- The owner tried each item locally (done in the round) and again on staging.
- Format, lint, typecheck and tests pass.

## Not in this task

- A sliding switch (tried; POS / Manage would need one layout route so the switch is not redrawn).

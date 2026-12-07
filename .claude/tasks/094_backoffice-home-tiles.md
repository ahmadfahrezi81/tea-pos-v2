# Task 094 — Backoffice: five tabs, areas from Home and More

**Status: built 2026-12-07 on `feat/backoffice-home-tiles`; the owner tried it locally.**

## The goal

The footer from task 093, reshaped after the owner tried it ([RFC: One backoffice, footer and areas](https://app.notion.com/p/42795a71540581d8b26ade9a61efd57d)): five tabs, and the areas outside them open from Home and More, as in Gojek.

## The plan

1. **Footer:** Home (layout-dashboard icon), Tasks (calendar-check icon, "Under development"), Finance, Chats, More. Stores and Supply leave the footer
2. **Areas** (`apps/backoffice/src/areas.ts`): Stores, Pay, People, Supply, one list for both places:
   - **Home:** 2 × 2 tiles, then "Under development" until the dashboard is built
   - **More:** the original page, the areas as its first rows
3. **Full screen:** Stores, Pay, People and Supply are no longer roots (`parent: "lastRootTab"`): back arrow, no footer; back returns where you came from
4. **Gone:** More's sheet, the `sheet` tab option, the footer's `onPress`; the Settings row is called Settings again

## Done when

- `pnpm format:check`, `pnpm lint`, `pnpm typecheck`, `pnpm test`, `pnpm build` pass
- The owner tries it on staging

## Not in this task

- Home's dashboard (today's numbers, what needs you) and the counts on the tiles

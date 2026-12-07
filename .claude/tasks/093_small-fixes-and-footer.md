# Task 093 — Small fixes, and the backoffice's new footer to try

**Status: built 2026-12-07 on `fix/small-fixes-1207`, not pushed. Thread replies' Seen by (item 6) waits for its own task.**

## The goal

The small fixes the owner found on 2026-12-07 ([RFC: Small fixes, 2026-12-07](https://app.notion.com/p/42f95a7154058124a42be33253c9a13f)), and the backoffice's footer from [RFC: One backoffice, footer and areas](https://app.notion.com/p/42795a71540581d8b26ade9a61efd57d) as a first cut, so the owner can try it on staging.

## The plan

1. **Chat info after a delete** (item 1): on production the two photos were replies in a thread whose first message was deleted, so the thread cannot be opened. `ListChannelPhotos` and `ListChannelShared` now leave out a thread reply whose first message is deleted (test: `TestChatInfoDeletedThread`). The phones already refetch the info on the live update
2. **Guests** (item 2): Store settings (Store tab) and Pay settings (a pay period) show only with `useAccess().canWrite`
3. **Pay settings** (item 3): the period's row and its page say "Pay settings" / "Settings gaji"
4. **Now** (item 4): the Indonesian "Sekarang" labels become "Now", and "Update sekarang" becomes "Update now"
5. **Analytics' month** (item 7): the seller's picker says "Dec" / "Des", with the year only when it is not this year
6. **The months view** (item 8): a range that is one whole month marks its month, a preset or not (`DateRangeSheetView.tsx`)
7. **The footer** (backoffice only):
   - Six tabs: Home, Stores, Finance, Supply, Chats, More
   - More opens a sheet with rows: Pay, People, Settings
   - Home, Finance and Supply are new roots showing "Under development" (`@tea-pos/shell/UnderDevelopment`)
   - The backoffice opens on Home
   - The old More page is titled Settings; its Settings row (Pay Schedule) becomes Advanced / Lanjutan
   - A tab in `shellRoute` with `sheet: true` goes in the sheet
8. **What's new:** one line for each app

## Done when

- `pnpm format:check`, `pnpm lint`, `pnpm typecheck`, `pnpm test`, `pnpm build` pass
- The owner tries it on staging

## Not in this task

- Item 6, Seen by on a thread's reply: its own read mark per thread, a bigger change
- Item 5, not yet remembered
- What the new roots will show (Home, Finance, Supply), and the chat cards for Pay, Supply and People

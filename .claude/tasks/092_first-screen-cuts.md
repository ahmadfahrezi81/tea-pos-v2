# Task 092 — First screen cuts

**Status: planned 2026-12-07, waiting on the owner's review.**

## The goal

Nothing that can wait loads before the first screen shows. Both apps' first screen grew about 24 KB since 2026-10-25 (seller 126 → 150 KB, backoffice 134 → 157 KB, gzip). Items 1-8 of [RFC: First screen cuts](https://app.notion.com/p/42f95a715405814dae04ff9816d05a2c), decided 2026-12-07.

## The plan

One commit per item; `pnpm build && pnpm bundle-size` after each, the numbers in the table below.

1. **Help:** `loadHelp` moves from `packages/shell/screens/Help.tsx` to `packages/shell/screens/helpLoad.ts`, exported as `@tea-pos/shell/loadHelp`. Both apps' `routes/_shell/$tenant/help/index.tsx` import it from there; the loader no longer pulls the Help screen into the first screen.
2. **Month picker:** `FIRST_MONTH` and `FIRST_PAY_MONTH` move from `packages/ui/controls/MonthStepper.tsx` to `packages/format` (with `STEP_ARROW` and `stepIcon` only if they turn out to drag the picker too). `session/tenant.tsx`, `MonthGrid.tsx`, `DateRangeSheet.tsx` and `MonthStepper.tsx` import them from there.
3. **Fake keyboard:** `frame/screen/fake.ts` splits: `fakeView`, `fakeMode`, `fakeUnslide`, `onFakeChange` stay (a few lines the keyboard engine reads); `startFakeKeyboard` and the drawn keys move to `frame/screen/fakeKeyboard.ts`, imported only by `lib/preview.ts`, which already loads on `?preview` only.
4. **Rare sheets:** `ErrorSheetHost` and `PermissionHelpHost` (`ShellLayout.tsx`) render a `React.lazy` sheet only once something opens it; `openErrorSheet` and `showPermissionHelp` stay small and load-free. The update screen (`UpdateScreen` in `AppUpdate.tsx`) does the same, loaded as soon as a new version is noticed (it is downloading then anyway), so it never waits on a bad network. The version check itself stays at start: most of `AppUpdate.tsx` is that check, so this item saves less than the RFC guessed.
5. **Push:** `packages/api-client/chat.ts` splits: the channels, unread count and badge stay (the Chats tab's count needs them); `pushState`, `turnPushOn`, `turnPushOff`, `renewPush`, `PushNotOn` move to `packages/api-client/push.ts` (`@tea-pos/api-client/push`). `ShellLayout.tsx` already imports `renewPush` lazily; that now actually splits it off.
6. **Date range sheet:** the helpers and types (`monthRange`, `DateRange`, `StoreChoice`) move to `packages/ui/controls/dateRange.ts`; the sheet itself is `React.lazy` where it opens (backoffice `src/store/range.tsx`, seller `src/home/period.tsx`).
7. **Each PR's change:** `scripts/bundle-size.mjs` also writes `first-screen.json` (`{ seller, backoffice }` in KB) into each app's `dist`, so staging serves it. In `pr.yml` it reads staging's (the staging alias, `/first-screen.json`) and the size line says `seller 150.4 KB (+1.2)`; when staging's cannot be read, the line is as today. The 500 KB budget stays.
8. **Check:** nothing on screen changes. Locally on the staging database: Help, a failed save (`?preview=error`), the permission help, an update (`?preview` where it exists), the date range sheet, notifications on and off in Permissions.

## Sizes

| After | seller | backoffice |
| --- | --- | --- |
| staging, 2026-12-07 | 150.3 KB | 157.2 KB |

## Done when

- Each item's commit and its size in the table above
- `pnpm format:check`, `pnpm lint`, `pnpm typecheck`, `pnpm test`, `pnpm build`, `pnpm bundle-size` pass
- The PR comment shows the change against staging (after the merge, since staging serves `first-screen.json` only then: the PR itself shows the line as today)

## Not in this task

- React to Preact, and a target open time on the M11 (RFC: Optimization (v2))
- The broken product pictures (imgbb) and the seller Help words (task 091)

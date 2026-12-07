# Task 092 — First screen cuts

**Status: built 2026-12-07 on `perf/first-screen-cuts`, not pushed. First screen seller 150.3 → 144.2 KB, backoffice 157.2 → 149.4 KB. Verified locally (production database, read-only): the error sheet (`?preview=sheet`) opens, closes; Help and a topic; the camera's permission help; Permissions reads the notifications state; Analytics' date sheet opens, closes, opens again, its months view. Format, lint, typecheck, unit tests, build pass.**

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
| 1 Help's loader | 148.7 | 155.8 |
| 2 The first months | 148.0 | 155.7 |
| 3 Fake keyboard | dropped: the build already left it out (unused code is shaken off); the split saved nothing |  |
| 4 Error sheet, permission help | 145.2 | 154.0 |
| 5 Push | 144.2 | 153.0 |
| 6 Date range sheet | 144.2 | 149.4 |
| 7 The PR's change | 144.2 | 149.4 |

**Changed on the way:**
- **Item 2:** the dates went to `packages/ui/controls/months.ts` (`@tea-pos/ui/months`), not `packages/format`: `ui` does not depend on `format`, and two dates do not earn it
- **Item 3:** dropped, as the table says. The first estimates (from the source maps' original files) counted code the build already removes; the sizes above are measured
- **Item 4:** the update screen stays at start. It shows only to a build too old to use (after a 426), and must never depend on loading one more file; it is about 0.4 KB
- **Item 6:** the sheet is lazy inside `@tea-pos/ui/DateRangeSheet` itself (the sheet moved to `DateRangeSheetView.tsx`), so both apps keep their imports
- **Item 7:** `pages.yml` runs `bundle-size` for each app right after its build (before the source maps step, whose chunk ids add a little), so staging serves `first-screen.json`; staging answers its fallback page until then, which reads as no change

## Done when

- Each item's commit and its size in the table above
- `pnpm format:check`, `pnpm lint`, `pnpm typecheck`, `pnpm test`, `pnpm build`, `pnpm bundle-size` pass
- The PR comment shows the change against staging (after the merge, since staging serves `first-screen.json` only then: the PR itself shows the line as today)

## Not in this task

- React to Preact, and a target open time on the M11 (RFC: Optimization (v2))
- The broken product pictures (imgbb) and the seller Help words (task 091)

# Task 130 — Activity's count as a badge, and the new keys declared

**Status: merged into staging 2026-12-20 (PR 285), waiting on the owner's check there. Not released yet.**

## The goal

Two small things in one PR (owner, 2026-12-20):

1. On a narrow phone (320-360 px), Chats' **Activity (99+)** wraps onto two lines and the Activity half grows taller than Channels. The count becomes a pill after the word, like the unread count on a channel row, and the label never wraps at any width.
2. The keys the owner added to Infisical on 2026-12-20 are declared in `.railway/railway.ts`, so a deploy stops removing them from Railway: `OPENROUTER_API_KEY` (both environments, for the Assistant RFC), `RAILWAY_API_TOKEN` and `POSTHOG_PERSONAL_API_KEY` (production only, for the Developer chat's two Monday cards, task 123).

## The plan

1. `packages/ui/form/Segmented.tsx`: a choice takes an optional `badge` (a count). Shown as a brand pill after the word (`99+` past 99); the icon and the pill never shrink, the word truncates with `…` only if there is truly no room, nothing wraps.
2. `packages/chat/ChatsScreen.tsx`: Activity passes its unread count as `badge` instead of `Activity (n)` in the label.
3. `.railway/railway.ts`: `OPENROUTER_API_KEY: preserve()` on the API in both environments; `RAILWAY_API_TOKEN` and `POSTHOG_PERSONAL_API_KEY` as `preserve()` in production only. Nothing reads them yet.
4. Checked in the browser at 320 px, 360 px and a wide screen, in English and Indonesian.

## Owner's part

After the merge into staging: resync Infisical `staging` to Railway once. After the release: resync `prod` once.

## Done when

- At 320 px, Activity with 99+ unread stays on one line, the same height as Channels.
- Railway's plan on the PR shows the new variables kept, nothing removed.

## Not in this task

The two Monday cards themselves (task 123); anything the Assistant reads the key for.

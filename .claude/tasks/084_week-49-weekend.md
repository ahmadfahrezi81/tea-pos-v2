# Task 084 — Week 49 weekend (2026-12-04 to 2026-12-06)

**Status: planned 2026-12-04 with the owner. Tonight: items 1-4, one PR (`fix/chat-weekend-dec-5`), then a release.**

## The goal

What the owner moved to In progress for the weekend, in the order it is built. Each item names its card on the board.

## Tonight, one PR and a release

1. **Chat fixes** (task 083, built): back from a thread lands where you were, sharper photo previews, a past weather day's recap. Card: Chat polish after threads (In review).
2. **The release message after the apps are live** (card of the same name; agreed 2026-11-29, task 079 step 4b):
   - the worker posts What's new only once each app's `version.json` (static, never cached) shows the release, checking again until it does; no new link between the deploy and the worker;
   - the message gets two buttons: **Open What's new**, and **Update the app** (loads the new build at once, as the header's update does).
3. **Store soft delete** (card: [Feedback] Store soft delete, item 26):
   - `stores.deleted_at`, one additive migration;
   - Delete and Restore in Store settings (owner and admins), with a confirmation;
   - a deleted store is hidden everywhere (lists, pickers, chat's store channels, weather, the seller app), its history kept.
4. **tea-pos-v2 README** (card of the same name): what tea-pos is, the apps, the stack, how it is built and shipped, how to run it. The repo is public.

## Tonight, drawn for the owner's pick (built tomorrow)

5. **More, cleaner, in both apps** (card of the same name): sections You, App, Owner; Help, Settings, Patch notes, App info; one shared component in `packages/shell`; backoffice drops weather from More.
6. **Payouts as one message** (card: What chat says by itself, item 3): the weekly pay period message stays one; each person paid is a line in its thread.

## Tomorrow and Sunday

7. **Help centre** (card of the same name): the Help screen grouped by area, the Store, Pay and UAC help pages moved in, search, each screen's ⓘ opens its page.
8. **Dependabot** (its card): #181 and #191 merged when green; Postgres pinned to 17 for the backup image (#182).

## Not this weekend

Correct a day; RFC: Tasks; the footer and areas of RFC: One backoffice; Optimization (last, before the January release); GitHub profile and Portfolio.

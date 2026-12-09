# Task 102 — Threads reach whoever they name

**Status: done 2026-12-09, PR #231. Verified by integration tests (Activity, its count, push targets, the mention reader); lint and typecheck pass. The owner checks the weather card and Activity on staging.**

## The goal

The weather thread's lines notified everyone but never showed in Activity or its count: pushes had a special rule for System's threads that Activity lacked. One rule instead, as Slack: you are in a thread when you wrote in it or it names you (@you or @everyone, on its first message or a reply). Everyone in a thread gets its replies: Activity, its count, pushes. System tags `@everyone` on the first messages whose threads everyone should follow (owner, 2026-12-09).

## The plan

1. **Mentions saved once** (owner, 2026-12-09): migration `chat_mentions` adds `chat_messages.mentioned uuid[]` and `mention_everyone`, backfilled from the text. Go reads them when a message is saved or edited (`domain.Mentions`: at each @ the longest name wins and must end there, so "@Ahmad Fahrezi" no longer names "Ahmad"). Messages carry `mentions` (ids, "everyone"); the phone's yellow row reads it.
2. `ListChatActivity`, `CountChatActivityUnread` (`api/db/queries/chat.sql`): a thread reply counts for whoever wrote in the thread or is named in it; Mentions reads the columns.
3. **One push query:** `ChatPushTargets` with an optional thread (`root_id`): its channel people who wrote in it or are named in it. `ChatThreadPushTargets`, `threadTargets`, the "System's thread goes to the chat" rule (task 081) and `root_system` go. Thread pushes now also need the chat's access and respect "humans only".
4. `chatevent.Event.Everyone`: the weather card and the VIP pay-period card are saved with `mention_everyone`; their text stays as it was.
5. **A finished day's weather card** (owner, 2026-12-09): "The day is over" under the title, a divider, and one grey row: when it rained (cloud) or no rain (sun). A card with nothing under its title has no divider. System's @everyone cards are not tinted yellow.
6. Anyone can pick @everyone in the mention list, not only VIPs and admins (owner, 2026-12-09).
7. Tests: `TestMentions` (unit); the cards carry the tag; a reply naming someone reaches them; any reply under an @everyone message reaches everyone.

## Done when

- A weather line shows in Activity and its count for the store's people, and notifies them
- Integration tests pass

## Not in this task

- Counting every thread reply in the chat list's unread number (owner, 2026-12-09: only what notifies you)
- Weather cards from before this change keep no tag; only new days get it

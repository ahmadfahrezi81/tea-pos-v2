# Task 102 — Threads reach whoever they name

**Status: built 2026-12-09 on `fix/chat-thread-mentions`: integration tests, lint and typecheck pass. Pushes checked by reading, not by a test (a real push needs a phone's keys).**

## The goal

The weather thread's lines notified everyone but never showed in Activity or its count: pushes had a special rule for System's threads that Activity lacked. One rule instead, as Slack: you are in a thread when you wrote in it or it names you (@you or @everyone, on its first message or a reply). Everyone in a thread gets its replies: Activity, its count, pushes. System tags `@everyone` on the first messages whose threads everyone should follow (owner, 2026-12-09).

## The plan

1. `ListChatActivity`, `CountChatActivityUnread` (`api/db/queries/chat.sql`): a thread reply counts for whoever wrote in the thread or is named in it.
2. Pushes (`threadTargets`, `internal/jobs/chatpush.go`): who wrote in the thread, plus the chat's people the thread names (`thread_text` on `ChatThreadMessage`). The "System's thread goes to the chat" rule (task 081) and `root_system` go.
3. `chatevent.Event.Everyone`: the weather card and the VIP pay-period card start with `@everyone`; `UpdateChatEvent` keeps it. The phone shows it as a mention in the reader's language (`packages/chat/events.ts`).
4. Anyone can pick @everyone in the mention list, not only VIPs and admins (owner, 2026-12-09).
5. Tests: the cards carry the tag; a reply naming someone reaches them; any reply under an @everyone message reaches everyone.

## Done when

- A weather line shows in Activity and its count for the store's people, and notifies them
- Integration tests pass

## Not in this task

- Counting every thread reply in the chat list's unread number (owner, 2026-12-09: only what notifies you)
- Weather cards from before this change keep no tag; only new days get it

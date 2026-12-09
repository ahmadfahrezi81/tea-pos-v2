# Task 102 — Thread replies reach whoever they mention

**Status: built 2026-12-09 on `fix/chat-thread-mentions`: integration tests pass. Pushes checked by reading, not by a test (a real push needs a phone's keys).**

## The goal

The weather thread's lines notified everyone but never showed in Activity or its count: pushes had a special rule for System's threads that Activity lacked. One rule instead, as Slack: a thread reply reaches you if you are in the thread (started it or replied), or it mentions you or @everyone. System writes `@everyone` on the lines that should reach everyone.

## The plan

1. `ListChatActivity`, `CountChatActivityUnread`: a thread reply counts when it mentions me or @everyone, besides my own threads.
2. Pushes (`threadTargets`): the thread's people, plus the chat's people it mentions (@everyone: all of them). The "System's thread goes to the chat" rule (task 081) and `root_system` go.
3. `chatevent.Line` (System's thread replies: the weather lines, and the pay lines in the VIP chat, which already pushed to the whole chat) starts its text with `@everyone`; the phone shows it before the line, as a mention.
4. Tests: a weather line is in Activity and the count for the store's people; a person's thread reply naming someone reaches them; one without a mention does not.

## Done when

- A weather line shows in Activity (All, Mentions, Replies) and the unread count, and still notifies the store's people
- Integration tests pass

## Not in this task

- Counting every thread reply in the chat list's unread number (owner, 2026-12-09: only what notifies you)

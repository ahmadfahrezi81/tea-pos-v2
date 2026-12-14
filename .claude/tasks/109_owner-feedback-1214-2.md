# Task 109 — Owner's feedback, 2026-12-14 round 2: Seen by, Insight months, back from a notification, History rows

**Status: built 2026-12-14 (owner: "do all of them in the RFC"); lint, typecheck, unit and integration tests pass. Item 3 reproduced on production in the iPhone simulator (a test notification shown from Safari's Web Inspector; back went to Tasks, not Chats) and fixed; the fix checked in Chromium. Review: the read log is written inside the two read-mark queries (a reply now logs too), one index; History and People share one filter sheet (`@tea-pos/shell/FilterSheet`). PR into staging opened 2026-12-14.**

## The goal

The round 2 RFC ([Notion](https://app.notion.com/p/43695a715405818cbbddeea7232acf9d)), plus the History row and filter tweaks the owner asked for on the same day.

## 1. Chat: Seen by shows when each person saw it

Today Seen by prints each person's read mark, which is the time of the newest message they have read, so the time moves as they read on. Each time a mark moves forward, `readChat` saves a row in a new `chat_read_log` (who, which chat or thread, read up to, when). A message's Seen by time for a person is the first row whose mark reached it: `GET /tenants/{tenant}/chat/channels/{id}/messages/{message}/seen`. Who is listed still comes from the marks; a person whose mark passed the message before the log existed shows no time. The log is links, not business data.

## 2. Finance Insight: the months glide

All of the year's months in one strip, six showing, the picked one slides to the middle (0.3 s). At the first or last month the strip stops at its edge.

## 3. iPhone: back after opening a notification

Cause: on an iPhone the app is already running (or iOS starts it at `/`) when the tap arrives, so the worker sends `OPEN` and the app pushed the chat on top of whatever screen it was on. The header's back goes to the parent; the phone's back swipe went to that screen instead (Tasks in the test). Fix (`packages/shell/session/app.tsx`): on `OPEN`, push the parents the current screen lacks, then the chat, the same chain a fresh deep open stacks (task 099). From Tasks: chat, back Chats, back Tasks. From Chats: one entry, no duplicate. A thread from its chat: back the chat, then Chats.

Testing in the simulator: real pushes never reach it (Apple gives it no push address), so a test notification is shown from Safari on the Mac (Develop → the simulator → the app → Console, `navigator.serviceWorker.ready.then(r => r.showNotification(...))` with `data.url`); tapping it runs the same worker code.

## 4. Finance History rows and filter

- Rows as Jago's: a smaller icon, the amount top right, under it Money in / Money out / Moved / Balance check; text a size smaller.
- The filter as People's: a Type row and a Pocket row, each opens its list (with icons); Reset when filtered.

## Found, not in this task

- Chat, iPhone simulator (2026-12-14): picking a name from the mention list closes the keyboard; words typed right after are lost until the box is tapped again. Owner: note it first.

## Done when

- Seen by keeps a person's first time when they read later messages; old messages list people without a time.
- Insight: stepping months slides the strip; the picked month sits in the middle except at the ends.
- iPhone simulator: a test notification tapped, then the back swipe, lands on the parent page (Chats), not the screen the app was on.
- Lint, typecheck, unit and integration tests pass.

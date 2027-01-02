# Task 176 — Notifications that arrive, and fail cleanly

**Status: built 2027-01-02 on `feat/notifications-arrive`, all checks and the update test (26 of 26) pass; step 6 added the same day (owner: "Build it") and seen in the local Office. Tried in the local Office with a stand-in for the phone: one that never answers, and Don't allow. Left: staging, in the iPhone simulator and on a real phone.**

## The goal

Items 1, 3, 4 and 10 of [RFC: Notifications that always arrive](https://app.notion.com/p/43e95a715405810a819cde3011c3f318), and the owner's feedback of 2027-01-02: Turn on stuck in the iPhone simulator, with the sheet over the screen. It should fail cleanly: a toast, nothing blocked.

## The plan

1. **Turning on** (`packages/shell/session/push.tsx`, `packages/api-client/push.ts`), in the daily sheet, the card in Chats and Account → Permissions:
   - The sheet closes at the tap; the phone's own question still comes inside it
   - On: a green toast. Not on: a red toast; when the phone said no or never asked, it has Show me how, which opens the steps
   - Every wait on the phone has a limit, and all of it together 30 seconds: asking the phone for its sign-up had none, which is why it hung
2. **A log of every send** (`push_sends`): one row per message and phone (sent, failed, refused, gone), and one per person in the chat who got nothing, with why (never turned on, turned off in the Office, signed out, muted, already read, no access). Never the message's text. Kept 30 days (`cleanup`). PostHog gets one event per message with the counts only
3. **Sent again:** a phone whose push service fails for a moment (no answer in 10 seconds, 408, 429, 5xx) is tried again for about 6 minutes, by its own job, so the chat's next message does not wait. Never twice to a phone that got it, and never an old message over a newer one. Still failing after that: an error, which reaches PostHog
4. **Old sign-ups:** a phone that signs up again replaces its old one (same session), and those saved before sessions were kept go too once unused for a week
5. **Buzz again:** a person's or the Assistant's message rings even while that chat's earlier notification is still on the screen; the app's own messages update it quietly
6. **A reminder in the Inbox** (owner, 2027-01-02), for who has notifications on nowhere: once a week, Monday at 10:00, a line in `domain.MessageSchedules` (`push_reminder`), so Automations shows it, moves it or turns it off
   - **Who:** active here, signed in to an app, no phone with notifications on, and no admin turned theirs off
   - **Every week, read or not,** until they are on (owner: no extra rule)
   - **Its card** opens Account → Permissions (link kind `permissions`), in every app

## Done when

- In the iPhone simulator, where notifications cannot be turned on, the sheet closes at the tap and a toast says so
- A push service that fails once still gets the message, once, and the log says who got what

## Not in this task

- Calmer rain (item 5: its exact rule is still open), iPhone in Safari, a test button
- A screen for the log: it is read with SQL

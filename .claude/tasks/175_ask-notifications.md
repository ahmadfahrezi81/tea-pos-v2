# Task 175 — Ask people to turn notifications on, once a day

**Status: built 2027-01-02 on `feat/ask-notifications`, all checks pass. Tried in the local Office with a stand-in for the phone's answers: asked, Not now, the next day, blocked, on, and never on an inner screen. Left: staging, on a real phone.**

## The goal

On 2027-01-02 no seller in production had notifications on: the only thing that asks is a small card at the bottom of Chats. Items 6 and 7 of [RFC: Notifications that always arrive](https://app.notion.com/p/43e95a715405810a819cde3011c3f318), decided 2026-12-23. And a person's page shows an orange switch over "Off on their phone", which reads as on.

## The plan

1. **The sheet** (`packages/shell/frame/PushAsk.tsx`, its view loaded when idle), in every app: a bell, why, one big Turn on, and Not now.
   - The first time the app is opened (or come back to) each day, until they are on. The day is kept on the phone
   - Only on a tab's own screen, and never while `busy()` says so (an order, typing, an open sheet, a save). Not possible in the first seconds: the next time the app is opened
   - Blocked by the phone: the same sheet says so, and Show me how opens the steps we have
   - Not for someone an admin turned off, a phone or browser without notifications, or offline
   - After this phone's sign-up is renewed (`renewPush`): an iPhone that lost it is not asked again
2. **A person's page:** two columns, From us (the switch) and Their phone (On with the day it last opened the app, or Off), and one line: they only get them when both are on.
3. The card in Chats stays as it is.
4. What's new in the three apps, and a line in Help.

## Done when

- On staging, a phone with notifications off gets the sheet once, Not now keeps it away until the next day, and Turn on ends it.

## Not in this task

- The rest of the RFC: the log of every send, sending again, calmer rain, the test button, iPhone in Safari.

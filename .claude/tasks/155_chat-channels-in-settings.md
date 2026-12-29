# Task 155 — Chat channels in Settings, demo stores without one

**Status: in the PR into staging of 2026-12-29, built 2026-12-24, waits for the owner's look.**

## The goal

The owner: New group and Other channels don't belong in Chats; demo stores should have no channel at all, their data is only noise.

## The plan

1. **Office, More, Settings, Chat channels** (`/settings/channels`), for a chat admin: New group, and the channels that aren't theirs with Follow. Both leave the Chats tab, in every app. The New group page moves there too (`/settings/channels/new-group`); the seller app and the Tea-Center lose theirs
2. **People and access, a person, Group chats** always opens for an admin (it was locked while the business had no groups), with New group in it, that person ticked
3. **Demo stores (`stores.status = 'fake'`) have no channel:** none is made, an existing one is shown nowhere (list, by its address, Activity, counts), and the app posts nothing there. Decided in `chat.sql`, `chatevents.sql` and `push.sql`; no row is removed, so a demo store made active has its channel at once

## Done when

- Chats shows only the person's own chats; a chat admin finds the rest in Settings
- `TestChatDemoStore` passes

## Not in this task

Production's three demo channels have no messages: no migration needed, they are just not shown.

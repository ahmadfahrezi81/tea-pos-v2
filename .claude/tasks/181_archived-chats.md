# Task 181 — Archived groups leave Chats

**Status: built 2027-01-02 on `fix/push-right-app`; tried on the local copy at phone size, all checks pass.**

## The goal

The owner: an archived group should not show on the main Chats page, only deep in Chat channels, behind a filter.

## The plan

1. **Chats:** no archived groups, for anyone in them; their unread messages are not counted on the tab, the app's icon or in a push's number
2. **Settings, Chat channels:** a switch, Other channels and Archived, only when something is archived. Every archived group is there, the admin's own too; opening one reads it, and its info has Unarchive as today
3. **After Archive group** a short message says where it went

Nothing is deleted. Someone who is not a chat admin no longer sees an archived group; unarchiving brings it back for everyone in it.

## Done when

- `TestChatUnreadTotal` covers an archived group, and every check passes
- On the local copy at phone size: archive, find it under Archived, unarchive, and it is back in Chats

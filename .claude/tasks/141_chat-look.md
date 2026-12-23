# Task 141 — Chats: shorter rows, a clearer top bar, members first

**Status: built 2026-12-23, in the same PR as 137 to 140. Still to look at on staging on both phones.**

## The goal

More chats fit on the screen, and who is in a chat is easy to see. Items 31, 34 and 35 of [RFC: The Assistant in chat](https://app.notion.com/p/43e95a7154058176904cf9ee74c2adc1). A change to chat itself, apart from the Assistant.

## Sketches

```txt
A row in Channels                     The chat's top bar
┌──────────────────────────────────┐  ┌──────────────────────────────────┐
│ [⌂]  Store 1               14:20 │  │ ‹ [⌂] Store 1              🔍  ⋯ │
│      Weather today: rain      2  │  │       12 members                 │
│      from 15:00, lasting…        │  └──────────────────────────────────┘
└──────────────────────────────────┘

The info page
┌──────────────────────────────────┐
│ [⌂] Store 1                      │
│     12 members · 240 messages    │
└──────────────────────────────────┘
Members · 12               See all
Photos · 18                See all
Shared · 6                 See all
```

## The plan

1. **The row** (`ChatsScreen.tsx`, `ChannelRow`): the line with the faces and "12 members" goes. An archived chat keeps its word "Archived". Follow, the unread count and the time stay as they are.
2. **The top bar** (`ChannelInfo.tsx`, `ChannelHeader`): the line under the name goes from 12 to 14 px and from grey to almost black (`gray-900`). The name stays bigger and bold.
3. **The info page** (`ChannelInfoScreen`): no description. Under the name one line, "12 members · 240 messages", in the same style; it wraps on a small phone, never cut off. Then Members, Photos, Shared, and the actions at the bottom as now. An archived group still says so.
4. **Clean up:** if nothing else shows the faces, the API stops sending them and their part of the query goes, which makes the list lighter. An app that is not updated yet must still open without them. The list's member count, shown nowhere else, goes too.
5. **What's new,** one line in both languages.

## Done when

- On the iPhone simulator and the Android emulator, on staging: more rows fit, the member line reads easily, and nothing is cut off with large text.
- `pnpm lint` finds no leftover words or code.

## Not in this task

The Personal section with its smaller rows and the Assistant's top bar (task 137), and the Notifications row (task 138), which use the same style.

# Task 117 — The add-reaction button opens every emoji

**Status: done 2026-12-17 (PR #267); on staging, iPhone 17e and Android: the ☺+ button opens the full picker in one tap.**

## The goal

[Owner feedback round 3](https://app.notion.com/p/43795a71540581f7a556da2a3e2fbbe4), item 2, decided 2026-12-17: tapping ☺+ beside a message's reactions opens the full emoji picker at once, as Slack does. Before, it opened a strip of six quick emoji and +, and only + opened the picker.

```
NOW                              NEW
tap ☺+                           tap ☺+
 └ 👍 😄 ❤️ 🧡 😺 😂 (+)            └ the full picker (Most used first)
     └ tap + : the full picker
```

## The plan

1. `packages/chat/reactions.tsx`: the ☺+ button opens `EmojiPicker` straight away; the sheet with the quick row (`ReactionSheet`) goes.
2. Holding a message is unchanged: the quick row and +, then Reply, Forward, Copy and the rest.

## Done when

On staging, iPhone 17e simulator: ☺+ under a message opens the grey picker in one tap; picking an emoji adds it (or takes mine back) and closes the picker.

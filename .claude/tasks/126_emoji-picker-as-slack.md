# Task 126 — The box's emoji picker opens as Slack's

**Status: approved 2026-12-18 (owner: "Fix it the Slack way"); in progress.**

## The goal

Found by the owner on production (2026.12.14): the 😀 in the message box opened a picker that sat badly.

- **Keyboard up:** it covered the box anyway, with an empty grey band under the emoji (task 121's fix never applied with the keyboard up: the rule that sits a sheet on the iPhone keyboard overrides it).
- **Keyboard down,** or closed while the picker is open: it floated above the box, with the box and a gap under it.

The ☺+ under a message (reacting) was already right: a full sheet over everything. The box's 😀 now opens the same sheet, as Slack's.

```
 tap 😀                       pick 😂
 ┌──────────────────┐        ┌──────────────────┐
 │ chat (dimmed)    │        │ chat             │
 ├──────────────────┤        │                  │
 │ 🔍 Search emoji  │        ├──────────────────┤
 │ 👍 ❤️ 😂 😮 😢 ✅  │   →    │ te😂|    + ☺ @ ➤ │
 │ 😀 😃 😄 😁 …    │        ├──────────────────┤
 │ (to the bottom)  │        │ keyboard back up │
 └──────────────────┘        └──────────────────┘
```

## The plan

1. `packages/chat/ChannelScreen.tsx`: the box's `EmojiPicker` without `keepKeyboard`. Opening it puts the keyboard down (as every sheet does); a pick goes in where the caret was and focuses the box, in the tap, so the keyboard comes back.
2. `packages/chat/emoji/PickerView.tsx` and `packages/ui/layout/Drawer.tsx`: `keepKeyboard` removed (tasks 118, 121), with the sheet's place above the box.

## Done when

- On staging, iPhone 17e: 😀 with the keyboard up or down opens the full sheet, no gap, the box hidden under it; a pick puts the emoji at the caret and the keyboard comes back. ☺+ under a message unchanged.
- `pnpm format:check`, `pnpm lint`, `pnpm typecheck`, `pnpm test` pass.

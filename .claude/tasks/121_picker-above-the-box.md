# Task 121 — The emoji picker sits above the message box

**Status: in progress 2026-12-17 (owner: "please fix it… now").**

## The goal

Found while testing task 118: with the keyboard up, the 😀 picker covered the message box, so the emoji showed only after the picker closed. The picker now sits above the box, which stays in sight.

```
 before                after
 ┌────────────┐        ┌────────────┐
 │  picker    │        │  picker    │
 │            │        ├────────────┤
 │            │        │ te😂|  ☺ @ │  the box
 ├────────────┤        ├────────────┤
 │  keyboard  │        │  keyboard  │
```

## The plan

1. `packages/ui/layout/Drawer.tsx`: with `keepKeyboard`, the sheet's frame ends at the top of the app's footer (`.shell-footer`, where the message box is), measured as it opens. Sheets without `keepKeyboard` are unchanged.

## Done when

- On staging, iPhone 17e and Android: 😀 with the keyboard up shows the picker above the box; the box and its text stay in sight.
- `pnpm format:check`, `pnpm lint`, `pnpm typecheck`, `pnpm test` pass.

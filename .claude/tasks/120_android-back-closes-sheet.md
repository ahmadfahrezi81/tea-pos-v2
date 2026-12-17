# Task 120 — Android Back closes the sheet, not the screen

**Status: in progress 2026-12-17 (owner: "go ahead… if you want to do some fixes").**

## The goal

Found while testing round 3 on the Android emulator: with a bottom sheet open (the emoji picker in a chat), the phone's Back button left the chat instead of closing the sheet. Back should close the sheet on top first, as every Android app does.

## The plan

1. `packages/ui/layout/Drawer.tsx` (every bottom sheet is built on it): while open, hold a `CloseWatcher`, Chrome's close signal (Chrome 126 and later, so every installed Android app). Back fires its `close`, which calls the sheet's `onClose`; the screen's history is untouched. A sheet over a sheet closes the top one first. Closing by tap, pull or a pick destroys the watcher.
2. iPhone has no Back button and Safari no `CloseWatcher`: nothing changes there.
3. No history entries are pushed, so nothing races with a pick that also navigates.

## Done when

- On the Android emulator, staging: the emoji picker in a chat, a store picker and a filter sheet each close on Back, and the screen stays; a second Back goes back as before.
- `pnpm format:check`, `pnpm lint`, `pnpm typecheck`, `pnpm test` pass.

## Not in this task

- Full-screen overlays that are not a `Drawer` (if any), checked one by one later.

# Task 129 — An answer from the API means online

**Status: built 2026-12-20. Checked locally in the Browser pane: "No connection", then an answer from the API, then "Back online", then gone. The simulator on staging after the merge.**

## The goal

"No connection" stayed up for good in the iPhone simulator on staging while the app worked (signed in, chats loaded). Found while checking task 128 on staging.

The banner's level `offline` comes only from the phone (`navigator.onLine`, the `offline` and `online` events), and only the `online` event clears it. When the phone says offline wrongly at start (the simulator's case), nothing ever clears it: React Query still fetches (it listens only to the events), and an answered request does not clear it.

## The plan

1. `packages/api-client/connection.ts`: `noteAnswer` also clears `offline`. An answer from the API proves the network works; the service worker never answers `/api` from its cache (`packages/config/sw.ts`), so every answer came over the network. The next `offline` event sets it again as before.
2. What's new: one line in 2026.12.17 (not yet released), both apps.

## Done when

- `pnpm format:check`, `lint`, `typecheck`, `test` pass.
- On staging, the iPhone simulator's Tea-Office no longer shows "No connection" while it loads data.

## Not in this task

- A missed `online` event after an `offline` one: React Query pauses its requests too until `online`, so no answer comes to clear it. Not seen yet; a later task if it shows up.

- Why the simulator's WebKit says offline while the Mac is online: a simulator quirk, not ours to fix.

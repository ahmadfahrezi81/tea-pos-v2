# Task 133 — MCP phase 3: preview then confirm, approve many at once

**Status: planned 2026-12-20, waiting on the owner's review. Starts after task 132.**

## The goal

Phase 3 of [RFC: Assistant and MCP](https://app.notion.com/p/43095a71540581e4add8ccfcf48fbf18) (items 6, 11, 25-26, 32, 38, 53, 57-58): writes that never save on their own. A write tool returns a preview; only `confirm` saves it, once.

## The plan

1. **The signed preview** (item 38): a write tool checks its input and the business rules, works out the totals, and returns the preview with an id: the checked input, who, which business, the totals and an expiry (under 24 hours), signed with `ASSISTANT_SIGNING_KEY` (HMAC). Nothing stored. Config: the key, at least 32 characters, checked at start as the edge secret is (item 57); declared in `.railway/railway.ts` as `preserve()`; staging's and production's made with a random value, never printed.
2. **Approve a list** (item 26): a new route `POST /tenants/{tenant}/pay/decisions` (Idempotent): commissions and claims by id, approve or reject, in one transaction; settled payouts left out and named; one activity row per kind with a count, as approving a day does, with `via` in its details (item 11).
3. **`approve`**: by ids, or by a filter (a person and a period, or all waiting) that the preview expands into rows; the preview lists each person's count and amount and the total.
4. **`confirm`** (items 25, 53): checks the signature, the expiry and the caller, works the totals out again and refuses if they changed, then runs the write through the save-once path with the key taken from the preview id: a second confirm answers the first one's result, never saves twice.
5. **Error codes** (item 58), each in both languages: preview expired, preview changed, plus the route's own (already decided, payout settled).
6. **Tests (layer 1):** access refused, a stale preview, a changed total, a double confirm, a payout settled between preview and confirm, a preview from another business or person refused; the permission test: every write tool has a preview.

## Owner's part

A yes for Claude to make `ASSISTANT_SIGNING_KEY` in Infisical `staging` (a random value, never printed). On staging: Claude Code approves a `test-` business's claims (staging's e2e seed has none today; the test adds some).

## Done when

- On staging, `approve` then `confirm` decides the claims; confirming again changes nothing.
- Go refuses to start without `ASSISTANT_SIGNING_KEY` only in builds that have `/mcp` (staging) until the Assistant ships; the key is in Infisical before the merge.

## Not in this task

`post` (task 134).

# Task 133 — MCP phase 3: preview then confirm, approve many at once

**Status: done 2026-12-20, PR #289. Deployed to staging; `e2e on staging` passed. On staging a session approved 2 of `test-a`'s waiting commissions with `approve` then `confirm` (both now approved, one activity row with `via: assistant`, count 2); the second confirm answered already saved; a changed preview and every bad input were refused; the phase 2 fixes hold.**

## The goal

Phase 3 of [RFC: Assistant and MCP](https://app.notion.com/p/43095a71540581e4add8ccfcf48fbf18) (items 6, 11, 25-26, 32, 38, 53, 57-58): writes that never save on their own. A write tool returns a preview; only `confirm` saves it, once.

## The plan

1. **The signed preview** (item 38): a write tool checks its input, works out the totals, and returns a preview with an id: the decision, the row ids (sorted), who, which business, a digest of the rows as seen (id, status, amount per row, never the rounded totals) and an expiry (under 24 hours, so it always ends before the save-once key is cleaned up 24-48 h after use), signed with `ASSISTANT_SIGNING_KEY` (HMAC). Nothing stored. At most 50 rows a preview (the lean cap); more is refused with "approve in smaller groups".
2. **Approve a list** (item 26): a new route `POST /tenants/{tenant}/pay/decisions` (Idempotent, `payWrite`: backoffice admin, as the other pay writes), `maxItems` 50: commissions and claims by id, approve or reject, and the `expect` digest. Inside its one transaction (`idem.Queries`) it checks that every row is still pending and in no paid or skipped payout and matches the digest; if not, **nothing is saved** and it answers `preview_changed` with the rows named. New queries in `api/db/queries/payouts.sql`: `DecideCommissions` and `DecideClaims` (`id = ANY(@ids) AND tenant_id = @tenant AND status = 'pending' RETURNING id`) and one listing which ids sit in a settled payout; today's `SetCommissionStatus` / `SetClaimStatus` aren't reused (no pending guard). One activity row per kind with a count, as `reviewDay` writes (`payouts.go`), with `via: assistant` in its details (jsonb, no migration; v1 reads extra keys fine).
3. **`via` from the caller, not a header:** `tools.Call` (task 131) marks its requests with a context value the route reads; a client can't fake it. `tools.Call` also sends an `Idempotency-Key` when given one.
4. **`approve`**: by ids, or by a filter (a person and a date range, or all waiting) expanded through task 132's `GET /pay/waiting` (its `userId`, `from` and `to` filters); the preview lists each person's count and amount and the total.
5. **`confirm`** (items 25, 53): checks only the signature, the expiry, the caller and the business, then calls `POST /pay/decisions` with the body built from the preview alone (fixed order) and the key = sha256 of the preview id in hex (the key must be 8-100 characters, and the same key with a different body is refused). The "did it change" check lives inside the route, never in `confirm`, so a second confirm is answered by save-once with the first result (`Idempotent-Replayed: true`: the tool says "already saved"); a refused one stays refused.
6. **Config** (item 57): `ASSISTANT_SIGNING_KEY` length-checked when set (`internal/config`); required only where `/mcp` exists, through the tagged pair `mcp.go` / `mcp_off.go` (`RequireAssistantKey`, joined into `cmd/api/main.go`'s start checks), passed in `Deps` as the test sign-in key is. A throwaway key in `api/scripts/e2e-here.sh` and `tests/testkit/api.go` so CI's runs start. `.railway/railway.ts`: `preserve()` in the staging-only spread (production has no `/mcp`).
7. **Error codes** (item 58): `preview_expired` and `preview_changed`, in an untagged package (so they reach `openapi.yaml` and the apps' typecheck), with words in `packages/i18n/en.json` and `id.json` under `errors.*`. `payout_settled` already exists and is reused.
8. **Fixes from trying phase 2 on staging** (a second session asked the 7 tools real questions, 2026-12-20):
    - **`find`:** an empty name lists everyone and every store (at most 50), so "who works here?" works.
    - **`help`:** weak matches dropped (a topic needs a title word or two words of its points), so a question Help doesn't cover comes back empty and the model says so.
    - **`waiting`:** `total`'s description says it is everything waiting in the business, every period, filters aside.
9. **Tests (layer 1):** access refused (not backoffice admin, another business); a preview from another person refused; an expired preview; a row decided by someone else between preview and confirm (`preview_changed`, nothing saved); a payout settled between them (decide and settle through the app's routes in the test); a double confirm (same answer, saved once); 51 rows refused. The permission test: every write tool has a preview, and the route passes the Idempotent and backoffice-admin rules.

## Owner's part

A yes for Claude to make `ASSISTANT_SIGNING_KEY` in Infisical `staging` only (a random value, never printed), or the owner adds it. On staging: Claude Code approves a `test-` business's claims.

## Done when

- On staging, `approve` then `confirm` decides the claims; confirming again changes nothing.
- e2e (here and on staging) lists `approve` and `confirm`, gets a preview that saves nothing, and has a changed preview refused. It confirms nothing: a claim only waits once a closed day stamps it into a payout, so a write there would hang on other tests' order; the full write runs in the integration test against a real database.

## As built

- **The preview lives in `internal/domain`** (`DecisionPreview`, `DecisionDigest`), so its round trip, expiry, wrong key and every changed character are unit tested where unit tests live. Packed small (ids as 16 bytes, a 16-byte HMAC): about 1,200 characters at 50 rows. It lasts 1 hour.
- **`preview_expired` is the tool's message, not an API code:** `confirm` checks the expiry before calling any route, so no route can answer it and an unused code would fail `staticcheck`. `preview_changed` is the route's (409), with words in both languages.
- **A payout settled between preview and confirm** is set in the test by SQL: v2's settle refuses a payout with anything still pending, so only v1 can do it.
- **The route's 51-row refusal is 400**, as every shape error.
- **Without `ASSISTANT_SIGNING_KEY` the write tools aren't offered;** `TEST_LOGIN_KEY` without it refuses to start, so staging can't run without it.

## After the staging try (2026-12-20)

Wording only, so a model reads the answers right: `waiting`'s description says `total` is the whole business, every period, whatever the filters (it was only on the output field, which the model never saw); a second `confirm` answers `saved: false` with `alreadySaved: true`; `approve` says to choose one way (ids, a person and/or days, or all), shows the date format, answers the decision in lower case, and its `expires` ends in WIB.

## Not in this task

`post` (task 134). A live refresh or chat event after decisions: today's decision routes send none either, so an open Pay screen refreshes as it does now.

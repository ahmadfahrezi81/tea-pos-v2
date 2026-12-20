# Task 132 — MCP phase 2: find, waiting, help, and the lean-answer rules

**Status: done 2026-12-20, PR #287. Deployed to staging; `e2e on staging` passed (7 tools, each answer under 8,000 bytes). A second session asked the 7 tools real questions: all right, no private fields, the first try's fixes confirmed; its 3 small fixes went to task 133.**

## The goal

Phase 2 of [RFC: Assistant and MCP](https://app.notion.com/p/43095a71540581e4add8ccfcf48fbf18) (items 19, 24, 34-35, 61, 63): the three reads that need something new, and one set of rules that keeps every answer small and right.

## The plan

1. **`find`** (item 34): people and stores by name, every match (two Dewis come back as two). No new route: the tool reads `/uac` (the people list: no bank details; its emails and phones are dropped by the tool) and `/store-settings` (live stores), and matches in Go (case and accents ignored, part of a name matches). The matching function is shared with `post`'s channel lookup (task 134).
2. **`waiting`**: commissions and claims still to approve: id, person, store, date, amount, type, note. New queries in `api/db/queries/payouts.sql` with the WHERE copied exactly from `CountPayPending` (pending, with a payout), LEFT JOINs to people, stores and claim types (a claim can have no store), paged by `(date, id)` (a commission's `created_at` can be empty); the total always from `CountPayPending`, so the Pay badge and the tool agree. Route `GET /tenants/{tenant}/pay/waiting` (`payAccess`: backoffice guest, as `/pay/pending`) with `user`, `from` and `to` filters, which task 133's `approve` uses to expand "all of Dewi's last week".
3. **`help`**: Help topics in both languages from the backoffice **and** seller files (`packages/i18n/help/backoffice.*.json`, `seller.*.json`: "how do I close a day?" is only in the seller's). Copied into Go exactly as What's new is: a `cp` in `api/package.json`'s `generate`, a `diff -u` in `generate:check`, the copies beside a `//go:embed`. A topic by words, never a whole file.
4. **One set of lean rules** in `api/internal/tools` (items 24, 61): at most 50 rows and a count or "more: yes"; ranges as totals, one day in full; totals worked out by the tool; every time in WIB (`domain.WIB`: routes answer UTC; always `2026-12-20 10:36` to the model, never a bare time, item 35); date words (`today`, `yesterday`, `this_week`, `last_week`, `this_pay_period` through `domain.PayWindow`, a date) turned into dates by the tool. Task 131's 4 tools move onto them.
5. **Each tool states its limits** in its description (item 63): orders at most 100 a page with no seller filter, hours one date at a time, and so on.
6. **Fixes from trying phase 1 on staging** (a session asked the 4 tools real questions, 2026-12-20):
    - **The e2e seed** (`api/tests/e2e/seed.sql`): its order-items step skips orders that already have items, so the orders the e2e seller test makes no longer get a second line on every later run.
    - **`pay`:** the top-level `toReview` becomes `peopleToReview` (it counts people; each person's `toReview` counts items).
    - **`orders`:** 10 by default (answers were ~5 KB at 20); a limit over 50 says it was capped (`capped: 50`).
    - **`sales`:** its description says `openNow` means someone is selling there now.
7. **Tests:** layer 1 for the 3 tools (two people with one name, nothing waiting, a commission with no `created_at` still listed, `waiting`'s total equals `/pay/pending`, a Help topic in Indonesian); a size test with no tokenizer: every answer on the e2e seed at most 8,000 bytes (about 2,000 tokens); layer 2 lists 7 tools.

## Owner's part

None. On staging: ask Claude Code "what's waiting?" and "how do I close a day?".

## Done when

- The 7 reads answer on staging through `/mcp`, each within its size.
- `waiting`'s total equals `/pay/pending` on the same data (a test).

## Not in this task

Writes (task 133).

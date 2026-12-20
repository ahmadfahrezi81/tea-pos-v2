# Task 132 — MCP phase 2: find, waiting, help, and the lean-answer rules

**Status: planned 2026-12-20, waiting on the owner's review. Starts after task 131.**

## The goal

Phase 2 of [RFC: Assistant and MCP](https://app.notion.com/p/43095a71540581e4add8ccfcf48fbf18) (items 19, 24, 34-35, 61, 63): the three reads that need something new, and one set of rules that keeps every answer small and right.

## The plan

1. **`find`** (item 34): people and stores by name, every match (two Dewis come back as two). New query `FindByName` in `api/db/queries/` and a small backoffice route `GET /tenants/{tenant}/find?q=` (no bank, phone or email: today's staff list carries bank details, so it is not reused).
2. **`waiting`**: commissions and claims still to approve: id, person, store, date, amount, type, note. New query using the same filter as `/pay/pending`'s count, so the Pay badge and the tool always agree; route `GET /tenants/{tenant}/pay/waiting` (paged, `page.Input`).
3. **`help`**: the app's Help topics, both languages, read from the Help files the apps already load (`packages/i18n/help/`), embedded into Go at generate time as What's new is; a topic by words, never the whole file.
4. **One set of lean rules** in `api/internal/tools` (item 24, 61): at most 50 rows and a count of the rest; ranges as totals, one day in full; totals worked out by the tool; every time in WIB (`10:36`, `2026-12-20 10:36`), never a raw UTC time (item 35); date words (`today`, `yesterday`, `this_week`, `last_week`, `this_pay_period`, a date) turned into dates by the tool. Task 131's 4 tools move onto them.
5. **Each tool states its limits** in its description (item 63): orders at most 100 a page with no seller filter, hours one date at a time, and so on.
6. **Tests:** layer 1 for the 3 tools (two people with one name, nothing waiting, a Help topic in Indonesian); a size test: no tool answer over its budget (about 2,000 tokens) on the e2e seed; layer 2 lists 7 tools.

## Owner's part

None. On staging: ask Claude Code "what's waiting?" and "how do I close a day?".

## Done when

- The 7 reads answer on staging through `/mcp`, each under its size budget.
- `waiting`'s count equals `/pay/pending` on the same data (a test).

## Not in this task

Writes (task 133).

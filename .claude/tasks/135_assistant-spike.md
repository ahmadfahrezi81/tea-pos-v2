# Task 135 — MCP phase 5: the spike, the fake model and the evals

**Status: planned 2026-12-20, waiting on the owner's review. Starts after task 134.**

## The goal

Phase 5 of [RFC: Assistant and MCP](https://app.notion.com/p/43095a71540581e4add8ccfcf48fbf18) (items 14, 29-31, 33, 36, 40-44, 51-52, 54-55, 59-60, 64-66, 69-70): the model loop over the finished tools, and the numbers that decide whether the Assistant in chat gets built.

## The plan

1. **The turn as a River job** (items 51-52): a message saved at once (Repeatable, key from the caller); the turn runs in the worker, saves each step, never holds a database connection while waiting on the model, and tells the phone through live updates (`user:`).
2. **OpenRouter** (`api/internal/model`): one small HTTP client, the request shape in the RFC (`provider.zdr`, `only`, `session_id`, `usage.include`), the model and fallbacks in config; one retry per call, steps saved so a retry never pays twice (item 65); the breaker after 5 failures, 60 s (item 66); every failure sorted into the four kinds (item 64).
3. **Tables** (one migration): `assistant_chats`, `assistant_messages`, `assistant_turns` (tokens, cost, time, result; item 54); a schedule removes chats after 30 days (item 55).
4. **Limits** (item 33): 6 model calls and 10 tool calls a turn, a token cap, one turn at a time per chat; the instructions and the "about tea-pos" page in the repo (item 44).
5. **The fake model** (layer 3, item 69): a stand-in for OpenRouter in the tests that answers from a script; drives the real turn job through every row of the RFC's Errors table and every limit. Every PR.
6. **The eval business and the evals** (items 31, 59-60, 70): a separate seeded `test-` business with consistent data (orders matching day totals, real rates, claims waiting, two Dewis); about 40 cases (bulk approves, questions, money words like 50rb and 1,2 jt, two people with one name); `go test -tags evals` under `infisical run --env=staging` prints pass rate, tokens, cache hits, cost and time. By hand; on the release PR for information once the key is a CI secret.
7. **Run it and write the result into the RFC:** pass or fail against item 14 (receipts left out, item 72), cost per request, time per turn, which hosts to pin in `only`.

## Owner's part

The OpenRouter key as a CI secret (for the release PR's eval run), when wanted.

## Done when

- The fake-model tests pass in CI; the evals run on staging and their result is in the RFC.

## Not in this task

The chat screen (a task after this, only if the spike passes).

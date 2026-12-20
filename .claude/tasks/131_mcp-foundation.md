# Task 131 — MCP phase 1: the tool registry, /mcp on staging, 4 reads

**Status: planned 2026-12-20, waiting on the owner's review.**

## The goal

Phase 1 of [RFC: Assistant and MCP](https://app.notion.com/p/43095a71540581e4add8ccfcf48fbf18) (items 1, 21-23, 37, 46-47, 56, 62): one registry of tools in Go that call our own routes in memory with the person's session, served at `/mcp` on staging only, with four reads over routes that exist today. It proves the riskiest idea (item 22) with 4 tools before the other 5.

## The plan

1. **The registry** (`api/internal/tools`): one entry per tool: name, short description (states its limits, item 63), input and output Go types, read or write, the app and level it needs (item 62), and a function. `tools.For(caller)` returns only what the caller's access allows (item 37).
2. **Calling our routes in memory** (`tools.Call`): a tool builds a normal request (`GET /tenants/{tenant}/sales/days?...`) and hands it to the same handler the server serves, middleware chain included, through an `httptest.ResponseRecorder`: the person's session cookie, `X-App: backoffice`, the edge secret, a request id. No network, no handler refactor; access, errors and limits work exactly as for the apps. A non-2xx answer becomes a short tool error from its `code` (item 32).
3. **Lean answers** (item 47): each tool turns the route's answer into its own small Go type with only what the model needs (ids only where a later write needs them, WIB times, no signed photo addresses, no bank, phone or email fields). The full lean rules come in phase 2; phase 1 already never passes a raw answer through.
4. **The 4 reads**:
   - `sales`: a store or all, a day or a range (`today`, `yesterday`, `this_week`, `last_week`, a date, two dates), from `/sales/days` and `/sales/products`; totals worked out by the tool.
   - `day`: one store's day in full, from `/days/{id}` and its activity.
   - `orders`: the latest orders of a store and day, or one order, from `/orders` and `/orders/{id}` (at most 50, with a count of the rest).
   - `pay`: the current pay period and each person's payout totals, from `/pay/period` and `/pay/payouts/{id}`.
5. **`/mcp/{tenant}`** (`api/internal/handler/mcp.go`, build tag `testlogin`; `mcp_off.go` registers nothing, as `testlogin_off.go` does): the official Go SDK (`github.com/modelcontextprotocol/go-sdk`, v1.7 or later, `Stateless` on), tools only, JSON answers, no streaming. Signed in by the session cookie like every route; refused (404) unless the tenant's slug starts with `test-`, as the test sign-in is. Tool hints set (read only, item 46). The SDK is the one new dependency (added to CLAUDE.md's list).
6. **Claude Code on staging:** `scripts/mcp-staging.sh` signs in a `test-` user through `/auth/test` (key from Infisical staging) and prints the `claude mcp add` line with the cookie as a header, for the owner or a subagent to connect.
7. **Tests:**
   - Layer 1 (item 67), `api/tests/integration/tools_test.go`: each tool through the registry on a throwaway database: its answer, a guest and another business refused, a seller session refused (backoffice tools), the lean answer has no bank, phone or email field.
   - The permission test also walks the registry: every tool declares access and read or write.
   - Layer 2 (item 68), `api/tests/e2e/`: a real MCP client (the SDK's) on `/mcp/{tenant}`: discover, `tools/list` shows only the caller's tools, each read answers, a bad input returns a tool error, a non-`test-` tenant gets 404. Runs on every PR and after every staging deploy.

## Owner's part

None for the build. After it is on staging: connect Claude Code with `scripts/mcp-staging.sh` and ask it real questions.

## Done when

- CI's integration and e2e jobs pass with the new tests; staging's `e2e on staging` passes.
- On staging, Claude Code lists 4 tools and answers "how did each store do last week?" from `sales`.
- Production's build has no `/mcp` (no `testlogin` tag).

## Not in this task

`find`, `waiting`, `help` and the full lean rules (task 132); writes (task 133); `post` (task 134); any model call (task 135).

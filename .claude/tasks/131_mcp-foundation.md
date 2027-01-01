# Task 131 — MCP phase 1: the tool registry, /mcp on staging, 4 reads

**Status: done 2026-12-20, PR #286. Deployed to staging; `e2e on staging` passed (a real MCP client). A session asked the 4 tools real questions on staging: all answered, no private fields; its small fixes went to task 132.**

## The goal

Phase 1 of [RFC: Assistant and MCP](https://app.notion.com/p/43095a71540581e4add8ccfcf48fbf18) (items 1, 21-23, 37, 46-47, 56, 62): one registry of tools in Go that call our own routes in memory as the person, served at `/mcp/{tenant}` on staging only, with four reads over routes that exist today. It proves the riskiest idea (item 22) with 4 tools before the other 5.

## The plan

1. **The registry** (`api/internal/tools`, without the `testlogin` tag so the full integration run tests it): one entry per tool: name, short description (states its limits, item 63), input and output Go types, read or write, the app and level it needs (item 62), the operation ids of the routes it calls, and a function. `tools.For(me)` returns only what the person's access allows (item 37), read from `/me`'s `tenants[].access` (an `auth.Caller` exists only inside Huma's middleware). The routes these reads use let any signed-in member of the business in (sellers are scoped to their own stores), so refusing a seller session is the registry's job.
2. **Calling our routes in memory** (`tools.Call`): a normal request (`GET /tenants/{tenant}/stores/live?...`) handed to the API's own mux (`mux.ServeHTTP` into an `httptest.ResponseRecorder`), carrying only the person's session, on a context made from the outer `/mcp` request (so the app, client IP, request id and the log line's caller come from it) with its own timeout. Not the full middleware chain: no second edge check, log line, gzip or request id. Huma's auth and save-once middleware still run, so access, errors and limits work exactly as for the apps. A non-2xx answer becomes a short tool error from its `code` (item 32). `tools.Call` wraps the mux in `middleware.Recover`, and every tool recovers on its own, so a panic is a tool error, never a crashed API (the SDK runs tools in its own goroutines with no recover). A tool never holds a database connection while calling a route.
3. **Lean answers** (item 47): each tool turns the route's answer into its own small Go type: names and numbers, ids only where a later write needs them, WIB times, no photo addresses (`avatarUrl`, `paymentProofUrl`), no bank, phone or email fields. The full lean rules come in task 132.
4. **The 4 reads** (stores named by name, resolved from `/me`'s `tenants[].stores`):
   - `sales`: every store's sales, orders and cups over a range in one call (`/stores/live?from=&to=`); the per-day trend from `/sales/days`; products from `/sales/products`. Range words: `today`, `yesterday`, `this_week`, `last_week`, a date, two dates.
   - `day`: one store's day by store and date: finds the day with `/days?from=D&to=D&storeId=S`, then `/days/{id}` and `/days/{id}/activity?big=true`.
   - `orders`: a store and day's orders with their items, from `/orders` (at most 50; the day's own order count says how many there are). Not one order by id: `GET /orders/{id}` is the admin's fix screen, not a read.
   - `pay`: a pay period and each person's payout totals in one call (`/pay/periods/current`, which moves to last week while someone is still owed, so the tool says which period it shows); `/pay/payouts/{id}` for one person's detail. Never `/pay/staff` (bank details and emails).
5. **`/mcp/{tenant}`** (`api/internal/handler/mcp.go`, build tag `testlogin`, registered from `NewAPI` as `registerMCP(mux, d)` and only when `d.TestLoginKey` is set; `mcp_off.go` is empty, as `testlogin_off.go` is):
   - Refused (404) unless the slug in the path starts with `test-`.
   - Signs the caller in once per request with an in-memory `GET /me` (so shut out, inactive, maintenance and levels apply exactly as everywhere): 401/403 from that, the answer kept for `tools.For`. A 401's message says to run the script again (no OAuth).
   - The official Go SDK, pinned at `github.com/modelcontextprotocol/go-sdk` v1.8.0 (MCP 2026-07-28): `Stateless`, `JSONResponse` and `PropagateRequestCancellation` on; tools only; tool hints (read only, item 46). The SDK and its few indirect modules are the one new dependency (CLAUDE.md's dependency line, and `internal/tools` in its Layout).
   - Outside the contract (a plain mux route), so the permission test can't see `/mcp` itself; its refusals are covered by e2e.
6. **Claude Code on staging:** `scripts/mcp-staging.sh` signs in a `test-` backoffice user at `https://tea-office-staging.lykostech.app/api/auth/test` (key from Infisical staging, as `scripts/bench.mjs` does) and prints the `claude mcp add` line for `.../api/mcp/test-a` with the cookie as a header, **local or user scope only**: a project-scope `.mcp.json` would put a live cookie in the public repo.
7. **Tests:**
   - Layer 1 (item 67), `api/tests/integration/tools_test.go` (no `testlogin` tag): each tool through the registry on a throwaway database with its own days, orders and payouts: its answer; no session, a seller-app session, another business and an inactive member refused (a backoffice guest is allowed: these routes are guest reads); no bank, phone, email or photo field in any answer; a panicking tool returns a tool error. The `test-` check lives only in `/mcp`.
   - The permission test walks the registry too: every tool declares access and read or write, and its level is at least every route it lists (`x-access`).
   - Layer 2 (item 68), `api/tests/e2e/`: the SDK's client, with a transport adding the edge secret, `X-App` and the cookie when run against staging: discover, `tools/list` (an admin sees 4), each read answers, a bad input fails cleanly (as a tool error or a JSON-RPC error, whichever the SDK gives), `/mcp/tenant-a` is 404. Every PR and after every staging deploy.
   - CI (`pr.yml`): the docker job also fails if the production binary contains `modelcontextprotocol` or `/mcp/`; `govulncheck` also runs with `-tags testlogin` so the SDK's code is checked.

## Owner's part

None for the build. After it is on staging: connect Claude Code with `scripts/mcp-staging.sh` and ask it real questions.

## Done when

- CI's integration and e2e jobs pass with the new tests; staging's `e2e on staging` passes.
- On staging, Claude Code lists 4 tools and answers "how did each store do last week?" with one `sales` call.
- The production image has no `/mcp` (the docker job's check).

## Not in this task

`find`, `waiting`, `help` and the full lean rules (task 132); writes (task 133); `post` (task 134); a turn in the worker, which has no cookie and gets its own way to call tools as the person (task 135).

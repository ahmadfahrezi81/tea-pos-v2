# Task 135 — MCP phase 5: the spike, the fake model and the evals

**Status: in progress. Approved by the owner 2026-12-20 ("continue development on 135"); built on top of task 134's branch, tested on staging with 134 before its PR.**

## The goal

Phase 5 of [RFC: Assistant and MCP](https://app.notion.com/p/43095a71540581e4add8ccfcf48fbf18) (items 14, 29-31, 33, 36, 40-44, 51-52, 54-55, 59-60, 64-66, 69-70): the model loop over the finished tools, and the numbers that decide whether the Assistant in chat gets built.

## The plan

1. **The message route:** `POST /tenants/{tenant}/assistant/messages`, `.Idempotent()` (key from the caller) and backoffice admin, behind the `feature-assistant` flag (named with the flags' prefix, owner 2026-12-20); it saves the message and queues the turn with `jobs.Insert` in the same transaction.
2. **Tools from the worker, as the person:** a session cookie can't be rebuilt (sessions keep only a hash), so the turn job carries the session's id, and `tools.Call` gains a path that loads that session (expiry and sign-out still apply) and signs the inner request in with it, settable only in-process. The worker builds the API's mux with the deps the tools need; `.railway/railway.ts` gives the worker `EDGE_SECRET`, the Supabase keys and `OPENROUTER_API_KEY` by reference to the api's; how the code stays staging-only until the Assistant ships is said in the PR (the worker isn't built with `testlogin`).
3. **The turn as a River job** (items 51-52): its own `assistant` queue with its own workers (not sharing `chat_push`'s slots), a per-kind timeout from the spike's numbers, `MaxAttempts: 2`, one turn per chat at a time by River's unique args (as `chatpush.go`); saves each step; never holds a connection while waiting on the model; tells the phone through live updates (`user:`). The worker's `DB_MAX_CONNS` 2 → 3 if the spike shows tools waiting on the pool.
4. **OpenRouter** (`api/internal/model`): one small HTTP client, no new dependency, the request shape in the RFC (`provider.zdr`, `only`, `session_id`, `usage.include`); the model and fallbacks in config, declared in `railway.ts`; one retry per call, steps saved so a retry never pays twice (item 65); the breaker after 5 failures, 60 s (item 66); every failure sorted into the four kinds (item 64).
5. **Tables** (one migration, RLS on as every v2-only table: Go is the only way in): `assistant_chats`, `assistant_messages`, `assistant_turns` (tokens, cost, time, result; item 54). **Removed after 30 days** as logs, not business data (item 55, the owner's decision): a line in the existing `cleanup` job (turns, then messages, then chats), and a line in CLAUDE.md naming this exception to "never hard deleted".
6. **Limits** (item 33): 6 model calls and 10 tool calls a turn, a token cap; refusals (a turn already running, the daily cap, the assistant off) as `httpx.New` codes with words in both languages. The instructions and the "about tea-pos" page as files in the repo (item 44).
7. **The fake model** (layer 3, item 69): a stand-in for OpenRouter in the tests that answers from a script; drives the real turn job through every row of the RFC's Errors table and every limit. Every PR.
8. **The evals** (items 31, 59-60, 70): on a throwaway Postgres (as `test:e2e:here`) loaded with an eval fixture, only OpenRouter real, so bulk approves never change staging and every run starts the same. The fixture is consistent: orders matching day totals, real rates, claims waiting, two Dewis. About 40 cases (bulk approves, questions, 50rb and 1,2 jt, two people with one name). `go test -tags evals` under `infisical run --env=staging` (the key) prints pass rate, tokens, cache hits, cost and time; the `evals` tag added to `lint`'s vet and staticcheck. By hand; on the release PR for information once the key is a CI secret.
9. **Run it and write the result into the RFC:** pass or fail against item 14 (receipts left out, item 72), cost per request, time per turn, which hosts to pin in `only`.

## As built (2026-12-20)

- **Sign-in from the worker:** `auth.WithSessionID` puts a session's id in the context (only Go can); the middleware loads that session fresh (never renewed, the per-session limit never deletes it). The worker builds the API's router without the edge middleware, so it needs no `EDGE_SECRET`.
- **Packages:** `internal/model` (OpenRouter), `internal/assistant` (the turn, its instructions and about page). Tools get their JSON schemas from `jsonschema-go`, now a direct dependency (it already came with the MCP SDK).
- **Routes:** `POST /tenants/{tenant}/assistant/messages` (one running turn per chat, 409 otherwise; the daily cap from today's turns in WIB, `ASSISTANT_DAILY_CAP_USD`, default 0.25) and `GET /tenants/{tenant}/assistant/chats/{id}` (own chats only). The Confirm tap's route comes with the chat screen; so do the words for the turn's own error codes (`assistant_unavailable`, `assistant_budget`, `assistant_too_much`, `assistant_cut_off`, `assistant_signed_out`, `assistant_failed`), which only that screen shows.
- **The preview id never reaches the model:** it is kept on the tool's row and the model reads "shown to the person as a Confirm card". The instructions also say there is no confirm tool in chat.
- **Evals:** `api/tests/evals` (tags `integration,evals`), `pnpm --filter @tea-pos/api evals` with `TEST_DATABASE_URL` under `infisical run --env=staging --path=/app`. 40 cases, 40 of 40 twice after the fixes; about Rp 5-6 a turn, median 3 s. The result is in the RFC (Spike result).
- **Found by the evals and fixed:** `pay` refused `period: current` when named; `help` ranked "new"/"baru" as topic words; the instructions now keep a post in the person's words and language, and ranges in one `sales` call.
- **Hosts** (owner, 2026-12-20: "pick whatever makes sense"): `inference-net/fp8/us`, `doubleword/fp8/us`, `fireworks/us`: US, zero data retention, fp8 or better (no fp4 copies), cheap, and 40 of 40 on them (about Rp 4 a turn, 87% cached). OpenRouter reads the variant (a made-up one is refused). The default is `config.DefaultAssistantHosts`; Infisical's `ASSISTANT_HOSTS` (staging `/app`) overrides it, as do `ASSISTANT_MODELS` and `ASSISTANT_DAILY_CAP_USD`, declared `preserve()` in `railway.ts`. No Asian host keeps zero data and says where it runs; a US host adds about 0.2 s a model call from Singapore, small beside the model's own 1-3 s.
- **Railway:** staging's worker gets the model key, the signing key and the Supabase keys by reference, and 3 connections; production's worker has no model key and runs no turn.

## Feedback from staging (2026-12-21, one PR, approved by the owner)

A child session asked 22 real questions on `test-a` after #292 and #294: every number right, no turn failed, about Rp 4 each. Fixed after it:

- **Questions asked together waited up to 44 s.** River announces a queue once in 100 ms and drops the other notices, so a job queued just after another waited for the worker's poll (a minute) with a slot free. `jobs.Insert` now announces every job itself, which chat's pushes gain from too. The Assistant's queue also runs 10 at once, not 2.
- **Help** always looks in both apps: the model named the backoffice and missed the seller app's "Opening the store".
- **`approve` takes a `kind`,** so "approve all waiting claims" makes its preview at once.
- **The instructions:** only this business (no poems), the message's own language for the whole answer, claims means claims, "open a store" is starting its day. Help also matches Indonesian verbs with and without me- (buka, membuka).
- **Tests:** an eval case for each, and `admin@test-b.test` in the e2e seed, so staging checks the Assistant refuses while its flag is off.

## Second round on staging (2026-12-22, one PR, approved by the owner)

43 questions on `test-a` after #295, in long chats too: none failed, half under 2.6 s, no question waited more than 1.5 s. Fixed after it:

- **Fixing a day had no Help topic,** so the Assistant guessed that the seller does it. New backoffice topic "Fixing a day", in both languages; when a tool can't do something, it looks up where the person does it and never guesses.
- **Help matches "add" with "adding"** (short words were not cut to their stem), and answers in the language that matches the question best, not the person's first.
- **Language:** a message with Indonesian words in it is Indonesian, even with English ones ("share jualan kemarin") and an app in English.
- **Counting:** `waiting` counts commissions, claims and the ones worth Rp 0 itself, and adds up everything for the filter, listed or not.
- **A bare "approve"** is asked back, never everything waiting.
- **Evals:** a case for each; a case can be a chat of several messages, and be asked with the app in English.

## Third round on staging (2026-12-22, asked for by the owner)

63 questions on `test-a` after #296, meant to break it: typos and changed minds, tricks, people without access, double sends. None failed, nothing was approved or posted, and nobody without access got in. Fixed after it:

- **A question asked alone could wait up to a minute.** River stamps a job with the API's clock and the worker fetches by the database's: a few milliseconds ahead, the job was not due yet when the worker looked, and nothing woke it again. A River hook (`dueNow`) now leaves every new job's time to the database, which chat's pushes gain from too, and the Assistant's queue looks again every 5 s, not every minute.
- **It denied its own previews** ("wait no" got "no preview was made"): past turns carry no tool steps. The model is now told which Confirm cards the chat made in the last hour, never their signed ids.
- **Deleting an order** found the seller's Help ("ask your manager"). The backoffice topic is now "Fixing a day or an order".
- **Test A's days** had totals without orders, so two tools gave two numbers for one day. The seed now takes every day's totals from its orders.
- **The instructions:** short answers, no thinking aloud, buttons named as Help writes them, an English message answered in English whatever the app's language, a vague complaint about cash is one `sales` call.
- **Evals:** 12 more, 65 in all.

## Owner's part

The OpenRouter key as a CI secret (for the release PR's eval run), when wanted.

To test on staging after the merge: turn on the PostHog flag `feature-assistant` for the owner on staging (Claude asks first).

To swap a host that is down: set `ASSISTANT_HOSTS` in Infisical staging `/app` (comma separated, from the RFC's host list), then deploy staging again so the worker reads it.

## Done when

- The fake-model tests pass in CI; the evals run and their result is in the RFC.

## Not in this task

The chat screen (a task after this, only if the spike passes).

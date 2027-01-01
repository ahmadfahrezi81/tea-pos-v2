# Task 154 — The Assistant, in production

**Status: in progress. The owner said start 2027-01-01. Steps 1 to 4 done that day, on staging (PR 312), where the eight-part question now gets its whole answer (19 s, $0.007); 2027.01.1 goes without the Help guide's rewrite (task 146; the owner's choice: Help has Supply and the Office levels already, only the Assistant is missing).**

**Done 2027-01-01:**

- **Steps 1 and 2:** in `railway.ts` and `internal/config`. `ASSISTANT_MODELS`, `ASSISTANT_HOSTS` and `ASSISTANT_DAILY_CAP_USD` have defaults in Go, so production needs only the signing key, which the owner added to Infisical
- **Step 3:** the production image, built locally: refuses to start with a model key and no signing key, and with a test sign-in key; `/auth/test` and `/mcp` answer 404; the worker starts
- **Step 4:** on last night's backup of production restored locally (deleted after): all 19 migrations ran, each under 0.1 s, no row lost; one Office guest became a member, as task 147 planned; the levels ran twice with the same result. The version live now (2026.12.17) answered every read address on that database as before, with the Assistant's messages in its chats, so going back is safe
- **The model:** all 247 evals, 242 passed. Three failures were checks out of date (a month with a loss, a general question it may now answer), one was a fair question back, and one was real: a message that asks eight things ran out of room and got no answer. An answer may now be 4,000 tokens, not 2,000. The five again, four times each: 20 of 20
- **Honesty:** 90 answers, all read. No number made up; one line had nothing behind it ("Mondays are usually the slowest")

## The goal

One release with everything since 2026.12.17: the Assistant, Office levels, Supply, the Inbox, the new chat look. There is no flag any more (task 167): the Assistant is on for everyone the moment this release is live, so everything below is in place **before** the release PR merges. Without the key, questions would be saved and never answered.

## The plan

1. **Railway** (`.railway/railway.ts`): production's api and worker get what staging's have, without `testlogin` and `/mcp`: `OPENROUTER_API_KEY` (the api declares it already), `ASSISTANT_SIGNING_KEY`, `ASSISTANT_MODELS`, `ASSISTANT_HOSTS`, `ASSISTANT_DAILY_CAP_USD`, and for the worker `SUPABASE_URL`, `SUPABASE_PUBLISHABLE_KEY` and `SUPABASE_SECRET_KEY`. The worker's `DB_MAX_CONNS` goes from 2 to 3 as on staging, 9 of the pooler's 24. The release PR shows Railway's plan before anything changes
2. **`internal/config`:** in production, a model key without a signing key refuses to start
3. **The production image** built locally: no `/auth/test`, no `/mcp`
4. **Migrations,** checked on a copy of staging: every one from tasks 135 to 153, in order, and the levels of task 147 twice. On that copy the version before is also started once, on a VIP chat that already has the Assistant's messages, since going back means that
5. **What's new and the Help guide** (task 146), both languages; `about.md` and `instructions.md` read once more against what is really there
6. **Cleaning up:** the `move_developer` job goes in the release after this one
7. **The release** with the `release` skill
8. **After it:** the owner sets the levels in UAC, types the first Supply list, and asks 5 questions and saves one card in production
9. **The first week:** cost a day, failed turns and thumbs down, read from PostHog and told to the owner on days 1, 3 and 7

## Owner's part, all before the release PR merges

- **OpenRouter:** the owner tops up the credit (2026-12-24: good testing matters more than what it costs). The workspace's budget of $5 a month is a setting of its own and has to go up too, to $15 (production at most about $8, staging's key $4), or it stops the Assistant whatever the credit is
- **Infisical, `prod`, folder `/app`:** `OPENROUTER_API_KEY` and `ASSISTANT_SIGNING_KEY` are there (2027-01-01); the rest have defaults
- **The Approve** of the migrations, and the merge
- **Afterwards in UAC:** the one other Office admin becomes a member

## If it goes wrong

- **The Assistant:** `ASSISTANT_DAILY_CAP_USD` at `0.0001` in Infisical `prod`: every question is told that today's limit is reached, and nothing is spent; everything else keeps working
- **Supply's messages:** both jobs stop when no item is watched or due
- **Anything else:** `docs/runbook.md`, roll back. The version before keeps working on the new tables, but it can't save the levels of someone who is an Office member: they keep what they have (task 147, step 5)

## Done when

- The release is out, the owner asked it something in production, saved a purchase through it, and a seller got an answer from Help

## Not in this task

- `/mcp` in production, voice, routines: later, in [RFC: Assistant and MCP](https://app.notion.com/p/43095a71540581e4add8ccfcf48fbf18)

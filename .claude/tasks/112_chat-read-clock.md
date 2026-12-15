# Task 112 — A read mark that reaches the message it was sent for

**Status: done 2026-12-15 on branch `fix/chat-read-clock`, not pushed. Both tests passed 20 of 20, the full integration suite passes.**

## The goal

Two chat integration tests failed about half the time, on `staging` too: `TestChatThreadReads` (Guest A's thread mark, an older time moved the mark back) and `TestChatSeenFirstTime` (second message not seen after reading it). It is a real bug, not only the tests: a phone that reads a message right after it arrives can store a mark a few milliseconds before it, so the message stays unread.

## The cause

`POST /tenants/{tenant}/chat/channels/{id}/read` caps the time it is sent at "now", so a phone with a clock ahead cannot mark future messages read. The cap used Go's clock (`time.Now()`), but a message's `created_at` comes from Postgres's clock (`DEFAULT now()`). The two clocks are different machines: locally Postgres (OrbStack) runs about 2 ms ahead of the Mac (measured), and in production Railway and Supabase drift the same way. When a read arrives within those milliseconds of the message, Go thinks the message's time is in the future and pulls the mark back below it. The tests read straight after posting, so they hit it every other run.

## The plan

1. `api/db/queries/chat.sql`: `MarkChatRead` and `MarkChatThreadRead` cap the time themselves, `LEAST(@at, now())`, on the database's clock (the one `created_at` uses), and return the capped time (`until`) beside `was`.
2. `api/internal/handler/chat.go`: the read route drops its `time.Now()` cap and uses the returned `until` for "did the mark move" and for whose Seen by changed (`ChatAuthorsBetween`, `ThreadAuthorsBetween`).
3. `pnpm --filter @tea-pos/api generate` (sqlc).
4. `api/tests/integration/chat_threads_test.go`: `TestChatReadFutureCapped`, a read sent for 2099 still leaves a later message unread (the cap moved, so it gets a test).

The skew drifts: measured +2.2 ms at 11:29 and −2.6 ms at 11:37 the same morning. While Postgres is behind, the old code passes (10 of 10 runs on `staging` then); while it is ahead, it fails. So the tests failed in streaks, not on every run.

## Done when

- `TestChatThreadReads` and `TestChatSeenFirstTime` pass 20 runs out of 20 (`-count=1`).
- The full integration suite passes.

## Not in this task

- Any other place that compares Go's clock with a database time.

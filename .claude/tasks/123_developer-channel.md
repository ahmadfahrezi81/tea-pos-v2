# Task 123 — A Developer channel only the owner sees

**Status: in progress 2026-12-17 (branch `feat/developer-channel`): the channel and 5 cards built, tests pass; Railway and the week from PostHog wait on their keys.**

## Built

- Kind `owner` (migration `chat_owner_channel`): in every membership rule of `chat.sql` and `push.sql`; a chat admin can't list or open it; read only (only the app posts), as Notifications.
- `chatevent.Developer()`; the job `developer` at 08:00 WIB (`internal/jobs`, `chatevent/developer.go`): a day still open (past 7 days), a day's totals off (task 122's check), last night's backup (production only), Mondays the Supabase sizes.
- Someone waiting: posted when a person who belongs to no business gets a new join code (`handler/join.go`), at most once a day per person.
- App-wide cards (new person, backup, Supabase) go to every business but the `test-` tenants: today one.
- Backup: `ops/backup/backup.sh` writes each night's result to `backup_runs` (migration `backup_runs`); none in 26 hours, or a failed one, is a card.
- Cards: the title line, then label and value rows (`packages/chat/developer.tsx`); a day opens with its day card; a new person has Let them in (backoffice).
- Tests: `TestChatDeveloperOnlyForOwner`, `TestChatDeveloper`.

## Waiting on the owner's keys

- **Railway cost** and **the week from PostHog** are built once their keys are in Infisical (`prod`): a Railway API token, a PostHog personal API key (read only) and the PostHog project id. Their API answers are checked with the real keys before the cards are written.

## The goal

The owner wants one chat channel for things only the owner and developer needs to know: the nightly day totals check (task 122), and later the Railway bill and similar. Nobody else sees it, not even a chat admin or a VIP.

Today's kinds don't fit: `admin` (the VIP channel) has VIPs and admins in it; `personal` (Notifications) is per person and hidden from the Channels list, and a chat admin can open any channel but someone's Notifications.

```
 Chats
 ┌───────────────────────────────┐
 │ [#] Channels  │  [bell] Activity │
 ├───────────────────────────────┤
 │ [crown] VIP              21:18 │
 │ [store] Laladon STG      21:00 │
 │ [store] Pagelaran        21:00 │
 │ [globe] General         15 Dec │
 │ [code]  Developer       06:00 │  only the owner has this row
 │         Pagelaran 19 Apr: saved│
 │         53 orders, 54 found    │
 └───────────────────────────────┘
```

## The plan

1. **Migration** (`supabase migration new chat_owner_channel`): `chat_channels.kind` also allows `'owner'`; one per tenant (`UNIQUE (tenant_id) WHERE kind = 'owner'`).
2. **Who is in it** (`api/db/queries/chat.sql`, every query that decides membership): `'owner'` → the caller is the tenant's owner (`tenants.owner_id`). Like `personal`, a chat admin can't open it (`c.kind NOT IN ('personal', 'owner')` where admins may open any channel).
3. **Made when the owner opens Chats** (`EnsureChatChannels`): `'owner'` when the caller is the owner. Its name is fixed: "Developer" / "Developer" (i18n `chat.owner`), its icon `Code` (`packages/chat/labels.ts`), its Info line "Only you: checks and costs from the app" (`chat.whoOwner`).
4. **Posting to it** (`internal/chatevent`): `chatevent.Owner()` next to `Notifications(u)`, so a job writes `chatevent.Post(ctx, q, chatevent.Owner(), …)` in its transaction. Push and badges work as in any channel.
5. No members list, no add people, no leave, no rename: as Notifications (`ChannelInfo`).
6. Integration test: the owner sees it; an admin, a VIP and a seller don't, and can't read or post in it (`tests/integration/`), plus the permission test.

## What posts there (owner's pick, 2026-12-17)

Each is one `chatevent.Post(…, chatevent.Owner(), …)` in its own place; one line each.

1. **Someone waiting to join:** "Rina signed up and asked to join. Open UAC", when an access request or a join code arrives.
2. **Backup failed:** "Last night's backup did not finish", from the nightly backup (`ops/backup`). Failures only.
3. **A day left open:** "Cirata's day from yesterday is still open", at 08:00 WIB, for any store whose day before is not closed.
4. **Day totals off:** the nightly check of task 122.
5. **Costs, every Monday:** "Railway this month: $X so far, about $Y by month end. Supabase database 1.2 GB of 8 GB." From Railway's API (usage and estimated bill) and Supabase's management API. Owner's part: a Railway API token and a Supabase access token in Infisical (`prod`), declared in `.railway/railway.ts`.
6. **The week in numbers, every Monday** (with the costs, one post): from PostHog's query API (HogQL), last week against the week before, per app:
   ```
   Last week (vs the week before)
   Seller   6 people · 1,240 screens · opens in 1.8 s (2.1 s)
   Office   2 people ·   310 screens · opens in 2.4 s (2.3 s)
   Errors   14 (9): top "upload_failed" ×6
   ```
   People = distinct people with a page view; screens = page views; opens in = the median `app_ready`; errors = the errors Go sent. Owner's part: a PostHog personal API key (read only, this project) in Infisical (`prod`), declared in `.railway/railway.ts`.

Not taken: a release-live line (General already gets What's new; a failed deploy already tags the owner on its PR), errors as they happen, loops and old app versions (noisy; maybe later).

## Done when

- On staging, the owner's Chats has Developer; Zaki's (admin) and a seller's don't.
- A test post from the worker shows in it with a push to the owner only.
- `pnpm format:check`, `pnpm lint`, `pnpm typecheck`, `pnpm test` pass.

## Not in this task

- What posts there: the day totals check is task 122; the Railway bill is a later task.

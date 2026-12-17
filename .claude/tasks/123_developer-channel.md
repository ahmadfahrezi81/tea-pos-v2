# Task 123 — A Developer channel only the owner sees

**Status: planned 2026-12-17, waiting on the owner's review.**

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

## Done when

- On staging, the owner's Chats has Developer; Zaki's (admin) and a seller's don't.
- A test post from the worker shows in it with a push to the owner only.
- `pnpm format:check`, `pnpm lint`, `pnpm typecheck`, `pnpm test` pass.

## Not in this task

- What posts there: the day totals check is task 122; the Railway bill is a later task.

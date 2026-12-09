# Task 100 — Tasks and Finance get their own access; Channels; date-only range

**Status: built 2026-12-09 on `feat/tasks-finance-access`, waiting on the owner's check; lint, typecheck, unit and integration tests pass (`TestSellerCloseDay` fails as on staging).**

## The goal

Owner, 2026-12-09, before the next release: Tasks and Finance are on staging but not ready for everyone. Each gets its own access in UAC, as Chat has, so the owner opens them person by person. Without access, the tab shows a lock ("Not open to you yet"). Finance keeps its access for good (money is not for every admin); Tasks' can go once it is ready.

Chosen over a PostHog flag: per person, set from the backoffice, no second tool.

Also before the release (owner, 2026-12-09):

- **Channels:** Chats' switch says "Channels" (Indonesian too: "Channel"), with the `#` icon (`Hash`), instead of Groups.
- **Date only in the backoffice:** the Store screens' picker (Home's "Today · All Stores" card and each store's) picks the dates only. Home is always all stores; a store is opened from the list below it, and back returns to all. No store list in the sheet.
- **Seller's sheet shorter:** its Store and date sheet shows one row, the picked store with "Change ›" opening the list (none with one store). The store card on POS opens the store sheet even with one store, showing it picked.

## The plan

1. **Migration** (`supabase migration new tasks_finance_access`): widen `user_app_access_check` with `app = 'tasks' AND access IN ('guest', 'admin')` and `app = 'finance' AND access IN ('guest', 'admin')`. Only widens; no row changes; v1 never reads the table.
2. **Levels never set by these:** today "has levels" counts any row but chat (`x.app <> 'chat'` in `GetUserTenant`, `ListUserTenants`, `uac.sql`). Change each to `x.app IN ('seller', 'backoffice')`, so giving someone Tasks or Finance never changes their fallback to `users.role`.
3. **Go access** (`internal/auth`):
   - `Levels` gets `"tasks": {Guest, Admin}` and `"finance": {Guest, Admin}`.
   - These are areas inside the backoffice, as Chat is inside both apps: a route says `auth.Area("finance", auth.Guest)` (or `Admin`). It needs a backoffice level as before, and that area's level too. The owner is always an admin; an inactive member has none.
   - `GetUserTenant` returns the caller's level per area, the way it returns `chat_access` today.
4. **Routes:**
   - `handler/finance.go`: every route moves from `auth.App("backoffice", …)` to `auth.Area("finance", …)`, keeping its level (reads Guest, writes Admin).
   - `handler/tasks.go`: the backoffice's routes (calendar, every task, changes) the same, with `"tasks"`. The ones any member calls (`listDueTasks`, ticking a task done) stay open: the seller's day uses them.
5. **`/me`:** each tenant's `access` gets `tasks` and `finance`, as it has `chat`.
6. **Backoffice:** the Tasks and Finance tabs stay. Without access, the screen is the lock, like Chats' (`EmptyState` with `Lock`): "Not open to you yet" / "Ask the owner for access." (id: "Belum dibuka untukmu" / "Minta akses ke pemilik."). Home has no shortcuts to them; the Stores page's routine row and a store's routine hide without Tasks. A Finance guest sees no actions, no rename, and history lines do not open the edit form.
7. **UAC** (`apps/backoffice/src/uac/PersonPage.tsx`): Tasks and Finance appear as two more apps after Chat, each with None / Guest / Admin and a one-line hint. The people list shows their levels too.
8. **Channels** (`packages/chat/ChatsScreen.tsx`, chat area i18n): `chat.groups` becomes `chat.channels` ("Channels" / "Channel"), icon `Hash`.
9. **Date only** (`apps/backoffice/src/store/range.tsx`): `RangeBar` no longer passes `store` to `DateRangeSheet`, and `useStoreChoice` goes; the card still names the store it shows ("All Stores" on Home, the store's name on a store), as a heading, not a choice.
10. **Tests:**
   - `permission_test.go` covers the new Access.
   - An integration test checks that a backoffice admin without Finance gets 403 on `/finance`, gets in with Guest, and cannot write with Guest.
   - The same for Tasks. Giving Finance does not change anyone's fallback.

## Owner's part

After the release: in UAC, give Tasks and Finance to whoever should have them (you have both already as the owner).

## Done when

- A backoffice admin with no Tasks or Finance level sees the lock on both tabs, and Go answers 403 on their routes
- Giving Guest opens them read-only; Admin allows changes
- The owner sees both as before
- Sellers' daily tasks work as before
- Chats' switch reads "# Channels"
- The backoffice's range sheet shows dates only; the seller's shows one store row
- `pnpm lint`, `pnpm typecheck`, the integration tests pass

## Not in this task

- Removing Tasks' access once ready (a later small migration plus code)

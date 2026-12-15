# Task 111 — Joining a business with a code

**Status: in review 2026-12-15: built on `feat/join-code`; integration and e2e tests pass; tried locally on a copy of staging (code page, let in over the live socket, turned off, turned back on); /simplify and /code-review done.**

## The goal

A new person signs in, sees a 6-number code and Sign out; the owner types the code in UAC, sets their access and lets them in, and their phone opens the app by itself. Nobody signed in is sent back to sign in for lack of access. The old Request access flow (never used in production) goes. RFC: [Joining a business with a code](https://app.notion.com/p/43795a7154058130ae29c3609234c284) (decided 2026-12-15).

## The plan

1. **The code (Go):**
    - Migration `supabase migration new user_join_codes`: `user_join_codes (user_id uuid primary key references users, code text not null unique, expires_at timestamptz not null)`. A link, not business data: a new code replaces the old row.
    - `GET /join-code` (`auth.SignedIn`): the caller's code, a new one when there is none or it has run out (24 hours). 6 numbers from `crypto/rand`, unique among codes not run out.
    - `POST /tenants/{tenant}/uac/people/find` (`uacWrite`, `.RateLimit()`, a few tries a minute): `{code}` → the person (name, email, photo) or `code_not_found`; `already_member` when they are in this business.
    - `POST /tenants/{tenant}/uac/people` (`uacWrite`, `.Idempotent()`): `{code, levels, stores}` → in the business with those levels and stores (today's approve: `AddMember`, `ActivateUser` so v1 lets them in, the levels, the stores), then `realtime.Announce` `access` on `user:<id>`. The code stays for its 24 hours (works once per business).
2. **No more kicking out:** Go no longer ends the session of someone signed in without access (`internal/auth/middleware.go`, `end(errNotAllowed)`); every route but `/me`, `/join-code`, sign out and `/events` (`auth.SignedIn.EvenShutOut()`) still refuses them. `/me` answers 200 with why, `shut: "join" | "off" | "app"`, empty when in. The 600-a-minute brake still ends a session.
3. **The pages (shell, `packages/shell/screens/`), from `/me`:**
    - **In no business:** photo, name, email, the code (`482 913`, large), "Show this code to the owner. This page opens the app by itself once you're added.", **Sign out**. Replaces `GoToTenant`'s empty state.
    - **Turned off:** "Your account is turned off. Ask your manager if this is wrong." and **Sign out**.
    - **No level in this app** (e.g. a seller opening Tea-POS Office): "You can't use Tea-POS Office yet. Ask your manager." and **Sign out**.
    - `packages/api-client/me.ts` stops sending a 403 to `/login?error=not_allowed`; the page shows instead. The live `access` event (already in `live.ts`) refetches `/me`, so the code page opens the app once added. Check that the socket connects for someone in no business; if not, the page also asks `/me` again every 10 s while it shows.
4. **Add person (backoffice UAC):** a **⋮** at People's top right opens a sheet with one row, **Add person**. Its page: the code box (numbers only, phone number pad), then the person found, then each app's level and the stores (today's request page's pickers), then **Let in**.
5. **Clean-up (owner: remove anything left unused):** `POST /access-requests`, the request routes (get, approve, reject), `AskAccess`, `ListAskedTenants`, `GetPendingRequest`, `DecideRequest`, `me.asked`, `RequestAccess` in `HomeScreen.tsx`, `uac/RequestPage.tsx`, the route `uac/requests/$id.tsx`, UacHome's Waiting list, `useApprove` / `useReject` / `useUacRequest`, their errors and words in both languages. `tenant_access_requests` stays in the database, unused (nothing is dropped). `knip` and `staticcheck` show what else is left.
6. **Words** in both languages; **What's new** (backoffice): "To add someone, type the code on their phone in People."

## Done when

- A new Google account signs in on staging and sees its code; typing it in UAC shows that person; Let in opens their app without signing in again (tried in the iPhone simulator and an Android emulator).
- A code that ran out, a wrong code, or too many tries are refused; a code works in this business once.
- Someone turned off, or with no level in an app, sees their page with Sign out, never the sign in screen; every other route still refuses them. Turning someone off in UAC keeps them signed in (decided 2026-12-15); their Sessions in UAC signs them out everywhere.
- Nothing of the request flow is left (`pnpm lint` includes knip and staticcheck), and the permission test covers the new routes.
- Integration tests for the code (new, ran out, wrong, rate limit, already in) and for the shut-out `/me`; `pnpm lint`, `pnpm typecheck`, `pnpm test` pass.

## Not in this task

- A second business ("Join another business" on Account): RFC item 8, when there is one.
- A chat card for new people: RFC item 9, not now.

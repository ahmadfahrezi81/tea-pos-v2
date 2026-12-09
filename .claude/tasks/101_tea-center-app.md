# Task 101 — The Tea-Center app, empty

**Status: done 2026-12-09, PR #230. Verified: the owner set up Cloudflare (tea-center, both domains) and Supabase (both redirects), installed it on their phone from staging, signed in and it works. Icon H4b (a hub, six hexagon stores, dark green); footer has all five tabs (Supply and Cash under development).**

## The goal

A third app, Tea-Center, for the people at the Center (where the tea is cooked, the stock kept, the stores' cash counted). This step is only the app itself: sign-in, its own level in UAC, a footer of Cook, Chats and More, Cook showing my tasks for today. Stoves, Supply and Cash come in later steps.

RFC: Tea-Center app, cooking, stock and cash (https://app.notion.com/p/42f95a715405814589fae20835ddc561), items 1, 2, 6, 7, 8, 10 (owner, 2026-12-09). Build order step 2 in RFC: Three apps, Seller, Center and Backoffice.

## The plan

1. **Migration** (`supabase migration new tea_center`), widening three checks; no row changes:
   - `user_app_access_check`: `app = 'center' AND access IN ('member', 'admin')`
   - `sessions.app`: `'center'` beside seller and backoffice
   - `push_subscriptions.app`: the same
2. **Go knows a third app:**
   - `internal/middleware/edge.go`: `X-App` accepts `center`
   - `internal/config`: `MIN_APP_VERSION` accepts `center@…`
   - `auth.Levels`: `"center": {Member, Admin}`. No `users.role` fallback: nobody has it until given it; the owner is always admin
   - Sign-in's list of apps (`GetUserForSignIn`, `GetTestUser`, `sessions.sql`): `x.app IN ('seller', 'backoffice', 'center')`. "Levels set" (the old role fallback) stays seller and backoffice only, so giving someone Center changes nothing else
   - `/me` and UAC: `access.center`, as for the others
3. **The app** `apps/center`, built like the other two from `packages/shell`:
   - `app.config.ts`: `id: "center"`, name Tea-Center, green brand, `locales: ["id", "en"]` (Indonesian first), `stores: "one"`
   - `packages/config/app.ts`: `id` gains `"center"`
   - `wrangler.toml` (project `tea-center`, staging and production API origins), `functions/api` (the forwarder), `index.html`, `public/` (icons)
   - Routes: `/$tenant/cook` (my tasks today: `listDueTasks`, ticking as in the backoffice), `/$tenant/chats`, `/$tenant/more` (Account, Help, What's new)
   - Words: `signIn.centerTitle`/`centerSub`, `nav.cook`; Help: `help/center.en.json`, `help/center.id.json`, a few topics (sign in, my tasks, chat)
   - Big buttons and words, one thing per screen (RFC item 7)
4. **UAC** (`apps/backoffice/src/uac`): Center after Office, with None / Member / Admin and a hint each.
5. **The icon** (`docs/icons`): `tea-center` in `build.py`, a pot-with-steam glyph in `glyphs.json`, green gradient (#14B04D → #029A3B). Shown to the owner beside the other two before the PR.
6. **CI and scripts:**
   - `pages.yml`: `center` / `tea-center` in the matrix (previews, staging alias, production)
   - `deploy-run.yml`: deploys it, the links in the comment, the production check loop
   - `scripts/bundle-size.mjs`: a 500 KB budget; `pr.yml`'s bundle summary line
   - `.claude/launch.json`: `center` on port 5175; `pnpm center` in `package.json`
   - `scripts/local-db.sh`: accepts `center`
7. **What's new:** `center` in `apps`, a first entry ("Tea-Center: your tasks for today and chat")
8. **Tests:**
   - Integration: a Center member signs in to `center`, gets `/me` with `access.center`, lists their tasks; someone without Center is refused at sign-in; giving Center keeps their seller and backoffice fallback as it was
   - `permission_test.go` passes as is (no new routes)
9. **CLAUDE.md:** the layout line for `apps/center` and its Pages project.

## Found while building

- **The owner had no way in:** an owner is a Center admin without a row, but sign-in checked rows only. Sign-in's apps now add `center` for anyone who owns a tenant
- **Ports pinned:** each app has its own (`port` in `app.config.ts`: backoffice 5173, seller 5174, center 5175), so the sign-in addresses never swap with start order
- **Ticking my tasks is shared:** `useMyTasks` and `useTick` moved from the backoffice into `@tea-pos/shell/tasks`
- **Locally:** staging's database lacks the migration until the merge, so signing in to `pnpm center` fails there; `scripts/local-db.sh center` has it
- Indonesian is first: a phone set to English still opens in English (the phone's language wins, as in the other apps)

## Owner's part

**Before I start (1 minute), Supabase staging** → Authentication → URL Configuration → Redirect URLs, add:
- `http://localhost:5175/api/auth/callback`

**After the PR's preview deploy has created the Pages project `tea-center`, before the merge:**

Cloudflare (Workers & Pages → `tea-center` → Custom domains):
- `tea-center.lykostech.app` (production)
- `tea-center-staging.lykostech.app`; once Active, edit its DNS CNAME to the branch alias (`staging.tea-center.pages.dev`, or what the project shows), proxied

Supabase → Redirect URLs:
- Staging project: `https://tea-center-staging.lykostech.app/api/auth/callback`, `https://*.tea-center.pages.dev/api/auth/callback`
- Production project: `https://tea-center.lykostech.app/api/auth/callback`

Infisical: nothing. `EDGE_SECRET` is one per environment, and `pages.yml` already puts it on every project.

After the merge: give yourself nothing (the owner is always admin); give Center to the Center's people in UAC when it has something for them.

## Done when

- `tea-center-staging.lykostech.app` signs in with Google, opens in Indonesian, shows Cook with my tasks, Chats and More
- Someone without Center is turned away at sign-in; with Member they get in
- UAC shows Center for every person
- The icon sits beside Tea-Seller and Tea-Office in the family
- `pnpm lint`, `pnpm typecheck`, `pnpm test`, the integration tests pass

## Not in this task

- Cook's stoves and timers (after the owner talks with the cook)
- Supply, Cash (their own RFCs and steps)
- Production use: per the Three apps RFC, it stays on staging until the four areas are built

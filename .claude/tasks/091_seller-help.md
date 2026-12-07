# Task 091 — Seller Help covers every tab

**Status: built 2026-12-07 on `docs/seller-help`, not pushed. Seller Help: 7 groups, 30 topics, about 3.2 KB gzip per language; the first screen unchanged (seller 144.3 KB, backoffice 149.3 KB). Format, lint, typecheck, tests (incl. the new Help test), build pass. Not looked at in a browser: the owner checks it on staging.**

## The goal

Seller Help explains every screen a seller uses, not only Chats, and every app's Help lives in one clean file per language. [RFC: Seller Help covers every tab](https://app.notion.com/p/42e95a71540581e58dc8fcde031e7e3c), rows 1-17, decided 2026-12-07.

## The plan

1. **One Help file per app and language** (row 17): `packages/i18n/help/seller.en.json`, `seller.id.json`, `backoffice.en.json`, `backoffice.id.json`.
   ```json
   { "groups": [
     { "id": "selling", "title": "Selling", "topics": [
       { "id": "order", "title": "Taking an order", "points": ["…"], "if": "If …" } ] } ] }
   ```
   A topic's address stays `/<tenant>/help/<group>/<topic>`. `if` is optional (chat's topics have none today).
2. **Loading:** `@tea-pos/i18n` exports `loadHelp(app)`, the active language's file only (a dynamic import per file, so each is its own small chunk, cached by the service worker). The apps' `help/index.tsx` and `help/$page` routes call it in their loaders; `packages/shell/screens/loadHelp.ts` and both apps' `src/help.ts` go.
3. **The screens** (`packages/shell/screens/Help.tsx`): read the groups and topics from the file instead of building key names; search runs on title, points and the `if` line; the `if` line shows last, in bold "If…". Same look as today.
4. **Move what exists:** the backoffice's Stores, Pay, People and Chats topics and the seller's Chats topics move from `areas/store`, `pay`, `uac`, `chat` into the new files, word for word. Their old keys are deleted where only Help used them (the typecheck and knip catch the rest).
5. **Seller words** (rows 1-8, 10-13, 15), both languages, short, one point a line; restart, cups, opening, closing stay English in Indonesian:
   - **Selling:** Taking an order; Store not open or closed; Taking over a store; Switching store and My Stores
   - **Store day:** Finding Manage and the day bar; Opening the store; Expenses; Closing the day; Handing over
   - **Orders:** Reading orders (no refund or edit: ask the manager)
   - **Analytics:** Picking dates; The totals; A day's card; A day's ⋮
   - **Pay:** How pay is counted; Pay periods; Your entitlements; Making a claim; Claim status; Work days
   - **Chats:** the six topics as today
   - **Account:** Personal details; Language; Permissions
   - Each topic ends with its "If…" line where one fits; they point to Account → Permissions for photos and notifications
   - A seller without entitlements still sees the claim topics; their first point says to ask the manager
6. **A test** (`packages/i18n`, beside the existing ones): in each app, `en` and `id` have the same group and topic ids in the same order, and no topic is empty.
7. **Seen on the way** (row 14): My pay's "Commission Config SELLER_0" shows a name for people (find where the code comes from: the screen or the data); the day's details say "1 cup", not "1 Cups" (plural by count). The broken product pictures (imgbb) get a Fix card instead.
8. **What's new:** one seller line in `packages/shell/whats-new.json` in this PR ("Help now explains every screen"), then `pnpm --filter @tea-pos/api generate`.
9. **Check:** locally on the staging database, both apps: Help lists every group, search finds a word in a point and in an "If…" line, a topic opens, Indonesian shows Indonesian; the first screen does not grow (`pnpm bundle-size`).

## Changed on the way

- **Loading:** `@tea-pos/i18n/help` exports `loadSellerHelp` and `loadBackofficeHelp`, not `loadHelp(app)`: one loader per app, so neither build carries the other's files
- **Personal details:** a seller can edit their name and phone there (the RFC said read only); the topic says so
- **Analytics:** a seller picks a month (this one or the two before), not a date range; the topic is "Picking a month"
- **The "If…" line** shows last, in a pale amber box
- **My pay** shows the commission type's name (`commission` in `GET /tenants/{tenant}/my/pay`, was `slug`), labelled Commission Type; no copy button
- **1 cup:** the day's products and its activity say 1 Cup / 1 cup

## Owner's part

- **What sellers ask about most:** tell me, and those become the first "If…" lines. Until then I write them from the code
- **The Indonesian:** say who reads it before the release

## Done when

- Every seller screen has its topics in both languages; the backoffice's Help reads the same as before
- `help.ts` and the Help keys in the feature areas are gone
- `pnpm format:check`, `pnpm lint`, `pnpm typecheck`, `pnpm test`, `pnpm build`, `pnpm bundle-size` pass

## Not in this task

- `GET /help` and Go embedding the files (with the MCP, row 16)
- ⓘ on each screen (row 9: no)
- The product pictures (its own Fix card)

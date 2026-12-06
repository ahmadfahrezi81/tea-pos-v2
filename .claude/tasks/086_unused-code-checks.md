# Task 086 — Unused code checks, and a review in every PR

**Status: done 2026-12-06, #213 (merged into staging). Verified: lint fails on a throwaway unused export and Go function; lint, typecheck, test, build, bundle-size pass.**

## The goal

Unused code never lands, and every PR is reviewed for anything lighter or simpler before it opens. Items 2-5 of [RFC: Codebase cleanup and maintainability](https://app.notion.com/p/42c95a71540581428ce1fe4b19c185a4).

## The plan

1. **knip** (item 2): add `knip` as a root dev dependency. It finds most entries itself (Vite, package `exports`, scripts); `knip.json` lists only what it misses and what is kept on purpose. Root `package.json`: `"lint": "turbo run lint && knip"`.
2. **staticcheck** (item 3): `api/package.json`'s `lint` adds one `go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 -tags integration,testlogin ./...` after `go vet`: the tests and staging's test sign-in included. Pinned, not added to `go.mod`.
3. **The first run** (item 4): run both read-only, list what they find in this file, fix it all here: delete unused files, exports and dependencies; fix staticcheck's findings. A finding that is right to keep (used only by tests, by a tool, by v1) gets an ignore with one line why.
4. **Speed:** `pnpm lint` stays under a minute more than today on CI. Note the before and after here.
5. **The `pr` skill** (item 5): in `.claude/skills/pr/SKILL.md`, under **Before**, a step: run `/simplify` on the change, then `/code-review medium`; fix what holds up, then the local checks. Reply to the owner with one line per fix.
6. **CLAUDE.md:** one line under Quick start that `pnpm lint` includes knip and staticcheck.
7. **`/cleanup`** (item 6, added 2026-12-06 at the owner's ask): `.claude/skills/cleanup/SKILL.md` reviews one folder per run from a fixed rotation, shows at most 10 findings, fixes only what the owner picks as one PR. `.claude/tasks/cleanup-log.md` records each run. The `release` skill's new **After** section offers it when the last run is 7 or more days old.

## What the first run found (2026-12-06)

- **knip, default mode:** 4 files it could not see used (the Pages Functions, `sw.ts`, `docs/benchmark.js`: entries, now in `knip.json`), 21 exports used only in their own file (`export` dropped), `@tea-pos/config` in chat (removed).
- **knip misses a package's own exports by default**, and most of our code is packages. `includeEntryExports` is on; it found `Dialog`, `SkeletonText`, `SkeletonValue`, `FIRST_DAY`, `FIRST_PAY_DAY`, `ComingSoonScreen` and `ComingSoon` (with its two translations) unused: deleted. Also `ScrollContext` (provided, never read) and the `__APP_COMMIT__` define (never read).
- **Kept on purpose (`knip.json`):** `workbox-window` in the apps (`virtual:pwa-register` needs it while each app builds), `schema.d.ts` (generated), the Pages Functions' exports (Cloudflare calls them; `onRequest` in `packages/edge` is tagged `@public`), the Go and Infisical binaries. `tailwindcss` moved from `packages/config` to `packages/ui`, whose CSS imports it.
- **staticcheck:** runs with `-tags testlogin`, as staging builds: without it `errNotInApp` looks unused (only the test sign-in uses it). `errAccountOff` unused (the sign-in redirect now uses its code, so the contract keeps it), one struct copy now a conversion. `openapi.yaml` unchanged.
- **Speed:** knip about 3 s; staticcheck under 1 s once cached. On CI it downloads staticcheck each run (seconds); the Go cache key stays `api/go.sum`, shared with the deploys.
- **Bundle:** seller 150.3 KB, backoffice 157.2 KB (budget 500 KB).

## Done when

- `pnpm lint` fails on a new unused export, file, dependency or Go function (tried once with a throwaway one, then removed)
- `pnpm lint`, `pnpm typecheck`, `pnpm test` pass, locally and on the PR
- `pnpm build` and `pnpm bundle-size` pass: nothing deleted was needed

## Not in this task

- `jscpd`, folder recaps, tracking (dropped, item 7)

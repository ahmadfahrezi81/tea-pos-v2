# Task 086 — Unused code checks, and a review in every PR

**Status: built 2026-12-06 on `chore/unused-code-checks`, local checks pass; PR not opened yet.**

## The goal

Unused code never lands, and every PR is reviewed for anything lighter or simpler before it opens. Items 2-5 of [RFC: Codebase cleanup and maintainability](https://app.notion.com/p/42c95a71540581428ce1fe4b19c185a4).

## The plan

1. **knip** (item 2): add `knip` as a root dev dependency and `knip.json` at the root, one entry per workspace (apps' `src/main.tsx` and `functions/`, each package's `exports`, `scripts/*.mjs`, `.github/scripts/*.mjs`). Ignore generated files (`routeTree.gen.ts`, `schema.d.ts`). Root `package.json`: `"lint": "turbo run lint && knip"`.
2. **staticcheck** (item 3): `api/package.json`'s `lint` adds `go run honnef.co/go/tools/cmd/staticcheck@<pinned> ./...` and the same with `-tags integration` over `./tests/...`, after `go vet`. Pinned to the release that supports Go 1.27, not added to `go.mod`.
3. **The first run** (item 4): run both read-only, list what they find in this file, fix it all here: delete unused files, exports and dependencies; fix staticcheck's findings. A finding that is right to keep (used only by tests, by a tool, by v1) gets an ignore with one line why.
4. **Speed:** `pnpm lint` stays under a minute more than today on CI. Note the before and after here.
5. **The `pr` skill** (item 5): in `.claude/skills/pr/SKILL.md`, under **Before**, a step: run `/simplify` on the change, then `/code-review medium`; fix what holds up, then the local checks. Reply to the owner with one line per fix.
6. **CLAUDE.md:** one line under Quick start that `pnpm lint` includes knip and staticcheck.
7. **`/cleanup`** (item 6, added 2026-12-06 at the owner's ask): `.claude/skills/cleanup/SKILL.md` reviews one folder per run from a fixed rotation, shows at most 10 findings, fixes only what the owner picks as one PR. `.claude/tasks/cleanup-log.md` records each run. The `release` skill's new **After** section offers it when the last run is 7 or more days old.

## What the first run found (2026-12-06)

- **knip, default mode:** 4 files it could not see used (the Pages Functions, `sw.ts`, `docs/benchmark.js`: entries, now in `knip.json`), 21 exports used only in their own file (`export` dropped), `@tea-pos/config` in chat (removed).
- **knip misses a package's own exports by default**, and most of our code is packages. `includeEntryExports` is on; it found `Dialog`, `SkeletonText`, `SkeletonValue`, `FIRST_DAY`, `FIRST_PAY_DAY`, `ComingSoonScreen` and `ComingSoon` (with its two translations) unused: deleted. Also `ScrollContext` (provided, never read) and the `__APP_COMMIT__` define (never read).
- **Kept on purpose (`knip.json`):** `workbox-window` (`virtual:pwa-register` needs it), `tailwindcss` (loaded by `@tailwindcss/vite` from CSS), `schema.d.ts` (generated), `onRequest` in the Pages Functions and `packages/edge` (Cloudflare calls it), the Go and Infisical binaries.
- **staticcheck:** `errNotInApp` unused (deleted; `not_allowed` is still declared), `errAccountOff` unused (the sign-in redirect now uses its code, so the contract keeps it), one struct copy now a conversion. `openapi.yaml` unchanged.
- **Speed:** knip about 3 s; staticcheck under 1 s once cached, about 2 min the first time it downloads. CI caches it with `api/package.json` in the Go cache key.
- **Bundle:** seller 150.3 KB, backoffice 157.2 KB (budget 500 KB).

## Done when

- `pnpm lint` fails on a new unused export, file, dependency or Go function (tried once with a throwaway one, then removed)
- `pnpm lint`, `pnpm typecheck`, `pnpm test` pass, locally and on the PR
- `pnpm build` and `pnpm bundle-size` pass: nothing deleted was needed

## Not in this task

- `jscpd`, folder recaps, tracking (dropped, item 7)

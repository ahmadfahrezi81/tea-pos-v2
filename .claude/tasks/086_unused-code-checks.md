# Task 086 — Unused code checks, and a review in every PR

**Status: planned 2026-12-06, waiting on the owner's review.**

## The goal

Unused code never lands, and every PR is reviewed for anything lighter or simpler before it opens. Items 2-5 of [RFC: Codebase cleanup and maintainability](https://app.notion.com/p/42c95a71540581428ce1fe4b19c185a4).

## The plan

1. **knip** (item 2): add `knip` as a root dev dependency and `knip.json` at the root, one entry per workspace (apps' `src/main.tsx` and `functions/`, each package's `exports`, `scripts/*.mjs`, `.github/scripts/*.mjs`). Ignore generated files (`routeTree.gen.ts`, `schema.d.ts`). Root `package.json`: `"lint": "turbo run lint && knip"`.
2. **staticcheck** (item 3): `api/package.json`'s `lint` adds `go run honnef.co/go/tools/cmd/staticcheck@<pinned> ./...` and the same with `-tags integration` over `./tests/...`, after `go vet`. Pinned to the release that supports Go 1.27, not added to `go.mod`.
3. **The first run** (item 4): run both read-only, list what they find in this file, fix it all here: delete unused files, exports and dependencies; fix staticcheck's findings. A finding that is right to keep (used only by tests, by a tool, by v1) gets an ignore with one line why.
4. **Speed:** `pnpm lint` stays under a minute more than today on CI. Note the before and after here.
5. **The `pr` skill** (item 5): in `.claude/skills/pr/SKILL.md`, under **Before**, a step: run `/simplify` on the change, then `/code-review medium`; fix what holds up, then the local checks. Reply to the owner with one line per fix.
6. **CLAUDE.md:** one line under Quick start that `pnpm lint` includes knip and staticcheck.

## Done when

- `pnpm lint` fails on a new unused export, file, dependency or Go function (tried once with a throwaway one, then removed)
- `pnpm lint`, `pnpm typecheck`, `pnpm test` pass, locally and on the PR
- `pnpm build` and `pnpm bundle-size` pass: nothing deleted was needed

## Not in this task

- The whole-folder `/cleanup` command (item 6, later)
- `jscpd`, folder recaps, tracking (dropped, item 7)

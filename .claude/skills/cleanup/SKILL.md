---
name: cleanup
description: Review one folder of the codebase as a whole for anything unused, repeated or heavier than it needs to be, then fix what the owner picks. Use when the owner types /cleanup (with or without a folder), or says yes when the release skill offers it.
---

# Cleanup

`/simplify` and `/code-review` see one PR's change; `pnpm lint` (knip, staticcheck) sees unused code. This sees a whole folder: drift between PRs, code ported from v1 that was never reviewed, the same job done two ways. RFC: Codebase cleanup and maintainability, item 6.

## Which folder

- The one the owner named, else the next in the rotation after the last line of `.claude/tasks/cleanup-log.md` (none yet: the first)
- Rotation: `packages/shell`, `packages/ui`, `packages/chat`, `packages/api-client`, `apps/seller`, `apps/backoffice`, `api`

## Review (never edits)

1. Start from `origin/staging`. `pnpm lint` must pass first: what it finds is not this skill's job
2. Spawn one fresh agent (no history, nothing to defend) with only: the folder, the root `CLAUDE.md`, and the checklist below. Every finding cites `file:line` and says what gets lighter or simpler
3. Read each finding against the code yourself; drop any that are wrong, a matter of taste, or not worth a change
4. Show the owner at most 10, most worth it first, one line each, numbered

## The checklist

**Lighter app:** heavy imports that could load lazily, extra requests, extra re-renders, slow queries, work the phone does that Go could do.
**Easier to change:** the same job done two ways (here or between seller and backoffice), an abstraction used once, a file doing too much (over about 400 lines is a hint, not a rule), code that breaks a rule in `CLAUDE.md`.
Not bugs: those stay with `/code-review`.

## Fix (only what the owner picks)

1. The picked findings become the task file `.claude/tasks/NNN_cleanup-<folder>.md`, a checklist (the owner's pick is its review)
2. One branch from `staging`, the fixes, the local checks, then the `pr` skill when the owner OKs pushing
3. Add a line to `.claude/tasks/cleanup-log.md`: date, folder, findings shown, fixed, PR. Log a run even when nothing was picked

---
name: pr
description: Open a feature PR into the staging branch. Use when a task's work is ready and the owner OKs pushing, or asks to "open the PR". Not for releases (use the release skill).
---

# Feature PR

Every change reaches `staging` by PR. Releases to `main` use the `release` skill instead.

## Before

- The owner said OK to push (always ask first)
- **Review the change:** run `/simplify` on it (lighter, simpler, reuse what exists; it fixes), then `/code-review medium` and fix what holds up. Tell the owner one line per fix
- `pnpm format:check`, `pnpm lint` (includes knip and staticcheck: unused code fails), `pnpm typecheck`, `pnpm test` pass locally
- The task file's status line is current

## A PR that changes CI

- Say what it cannot prove until it merges: a PR runs `pr.yml` from its own files, and GitHub checks that `deploy.yml` would start (`deploy-check`), but its jobs run only after the merge
- A failed deploy: read GitHub's exact error first, never rerun blindly, and show the owner the analysis before opening a fix

## The PR

- **Base: `staging`.** Never `main`
- **Title:** the commit style, `type(scope): short summary`. It becomes the squash commit
- **Body:** 1-3 lines: what and why, then `Task: .claude/tasks/NNN_name.md`. Nothing else
- **No attribution lines** (`Co-Authored-By`, `Claude-Session`, "Generated with"), in commits or the PR

```bash
gh pr create --base staging --title "type(scope): summary" --body "What and why.

Task: .claude/tasks/NNN_name.md"
```

## After

- Read CI through the app's PR tools; never poll
- When green and the owner says merge: `gh pr merge <n> --squash`
- Then mark the task done (status line, RFC Build order tick with date)

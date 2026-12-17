# Task 125 — A laptop keeps one sign-in per app and database

**Status: done 2026-12-17 (branch `feat/developer-channel`); the owner asked for it while checking tasks 123 and 124.**

## The goal

On a laptop, signing in to Tea-Office on production's database (`pnpm backoffice:prod`) or the local copy (`scripts/local-db.sh`) signed it out of staging's, and back: they share localhost:5173 and so one cookie, while each database keeps its own sessions.

## The plan

1. `packages/config/vite.ts` `ownCookie`: the browser's cookie is `session_<app>` on staging's database (as today), `session_<app>_prod` on production's (Go on 8081), `session_<app>_localdb` on the local copy (Go on 8090), read from `API_ORIGIN`'s port. Go still reads and writes `session`; nothing changes outside a laptop.

## Done when

- Signing in on one of the three no longer signs out the others; each stays signed in for 30 days.

# Task 090 — Read-only rules for the Supabase, Railway and PostHog plugins

**Status: done 2026-12-06, #214 (merged into staging).**

## The goal

The owner installed the official Supabase, Railway and PostHog plugins on 2026-12-06 so Claude can read staging's data, logs and errors. Every session must use them without breaking the repo's rules.

## The plan

1. One line in `CLAUDE.md`, under **Settings outside git**: the three plugins only read. Supabase on staging only (migrations go through CI); Railway logs and deploy status only (`railway.ts` owns settings); PostHog errors, events and flags, never `llma-cc-setup`.

## Done when

- The line is in `CLAUDE.md` on `staging`

## Not in this task

- Connecting each plugin to its account: the owner's, in each plugin's own sign-in

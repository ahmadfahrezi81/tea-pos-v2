# Task 160 — Updates that never break the app

**Status: done 2026-12-29 (PR 304), on staging. `pnpm update-test`: 14 of 25 on the app before, 26 of 26 on this one; the Android emulator 25 of 25 (one case is new since); the iPhone simulator opened every time and ended on the newest build. Real phones: the owner's, at the next staging update.**

## The goal

An update never leaves an empty page, endless loading or an app that can't open, and goes in at once. Item 4 of the [feedback page](https://app.notion.com/p/44595a7154058121b0dfcf183dc3c790), which holds what was found and how.

## The plan

1. **The test first** (`scripts/update-test/`, `pnpm update-test`): the Office built three times, a server that answers as Pages does and swaps versions mid-visit, the real API of this checkout on a throwaway Postgres, Chrome. Every situation of the feedback page is a case with a pass or a fail. `--from <git ref>` puts an older version on the phone first. It must fail on today's app before anything is fixed
2. **The worker** (`packages/config/sw.ts`):
   - a page that answers in place of a code file is refused, never saved; so is a front page that names files of another build
   - the version going in never cleans up while a newer one is being saved, and a version is ready only once every file is really there
   - the front page never comes from a redirected answer
   - a code file that is gone answers 404, on every browser alike
   - it says which build it is when asked
3. **The hosting:** `assets/404.html`, so a missing code file answers 404, as `emoji/404.html` does
4. **The build:** no screen asks for the stylesheet that lives inside the page; a build that names a file it doesn't hold fails
5. **The update flow** (`AppUpdate.tsx`):
   - no countdown: ready means in, on every screen, chats and sign in too. It waits only for: typing, an open sheet, a save on its way, something in the cart, a form that was touched. It then goes in as soon as that ends
   - a download that lost its signal goes on by itself; it is given up only after a minute without any progress, and tried again later in the same visit
   - a release that is only half out is not an update yet: no restart, asked again later
   - after two tries that changed nothing it rests for 10 minutes, not until the next version
   - a screen whose code is gone fetches the new version, not the same page again
6. **Our own page when a screen can't open** (the router's `defaultErrorComponent`): Updating while it repairs itself, else what went wrong and Try again, with the tabs still there. Reported to PostHog
7. **Never grey forever:** a screen whose data failed says so, with Try again (`LoadFailed`); one card in the shell covers every screen that only knows "loading"
8. The same test again, then the iPhone simulator and the Android emulator, and the first step from today's version to this one
9. **CI:** the test runs on a PR that touches the update's files, and on every release PR

## Owner's part

After it is on staging: the app on the Home Screen of a real iPhone and a real Android phone, one update each, and one notification tap with an update out.

## Done when

- `pnpm update-test` fails on today's app where the feedback page says it breaks, and passes on this one
- From today's version to this one works too
- A chat opened by its link on the iPhone simulator with an update out never restarts twice

## Not in this task

Phones still run today's code for the one update that brings this.

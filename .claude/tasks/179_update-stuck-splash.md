# Task 179 — An update never stays on the splash

**Status: built 2027-01-02 on `fix/update-stuck-splash`; `pnpm update-test` 27 of 27. Goes out with release 2027.01.3.**

## The goal

An update never leaves someone on the loading screen. The release PR for 2027.01.3 found it: "an open sheet is not closed" stayed on the splash (25 of 26).

## What was found

The app tells the new version to take over and waits 3 seconds, then reloads. On a slow phone the new version may not be in yet: the old one answers the reload with its own page, and then the new one goes in and clears the old files. The page asks for code that is gone (404) and waits on the splash until someone taps Reload, which shows after 20 seconds. On Chrome slowed 6 times: 4 of 36 updates. Not new with this release; production has it too. Its three splash reports of the last 30 days (the last on 18 December) may or may not be this.

## The plan

1. **The worker** (`packages/config/sw.ts`): when a page asks for another version's main file and the server no longer has it, it answers with a line that reloads the page, only while the splash is up and at most once in 10 seconds. It is the new version's worker that answers, so the update from today's production version is covered too
2. **The test** (`scripts/update-test/`): "the old page opens just as the new version goes in" makes it happen every time. It fails without the fix

## Done when

- `pnpm update-test` passes, the new case with it
- From production's 2027.01.2 to this one on a slowed Chrome: 36 of 36, then 21 of 21 under more load before the run was cut off; one of those met the problem and recovered by itself

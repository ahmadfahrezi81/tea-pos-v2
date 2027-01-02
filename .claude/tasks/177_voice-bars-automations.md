# Task 177 — Voice bars that move, no recap, Automations out of Settings

**Status: built 2027-01-02 on `fix/voice-bars`; all checks pass, and the bars, Home, More and back were tried in the local Office. Left: staging, then the owner's phone.**

## The goal

The owner's first feedback on release 2027.01.2: [RFC: release 2027.01.2 in production](https://app.notion.com/p/44995a71540581bb8f40d2883a26359c), items 2, 4 and 6.

## The plan

1. **The bars** (`packages/chat/dictation.ts`, `createMeter`): their height followed the raw sound level times 4, so a normal voice (about -30 dB) drew nearly the smallest bar. It now follows decibels, -55 (smallest) to -20 (full). The same sentence at a normal voice: 13% of the height before, 72% now
2. **No recap after Stop:** it took 0.6 to 2.2 s in production. The words stay as they were heard. Out: `POST /assistant/dictation/recap`, `dictation/recap.go` and `recap.md`, `domain.RecapKeeps`, its evals, "Tidying up…" and the breathing words (all of task 174). A phone still on the old version gets a 404 and keeps its words, as it does for any failure
3. **Automations** moves from More → Settings to More, under Products; its address is `/<tenant>/automations`. On Home it is the first chip, for the Office's admins only: nobody else has to look at it. The chips' order (the owner, 2027-01-02): Automations, Pay, People, Tasks; More's rows follow it
4. Help and What's new say so

## Done when

- On staging, on the owner's phone: the bars clearly move at a normal voice and lie still in silence; after Stop the box is ready at once
- Automations opens from More and from Home, and back returns to where it was opened from
- Format, lint, typecheck, unit and integration tests pass

## Not in this task

- Fast speech ("per store" heard as "for store") and which microphone is used: items 3 and 5, tried once this is on staging

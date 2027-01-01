# Task 168 — The Assistant's answer comes in so you can see it

**Status: done 2027-01-01 (PR 311), on staging. Checked there in the Home Screen app on the iPhone simulator: the lines come in one by one, read from the question while the keyboard is open. Not checked: a real old phone, and a question that fails to send. Before the merge, recorded on the iPhone simulator against a local copy of staging: a long answer (1.1 s, read from its question), a short one, one with a card (whole on the screen, thumbs last), and someone scrolled up (not moved). Unit, lint, typecheck, format: pass.**

## The goal

Task 164's light animation plays, but nobody sees it. Recorded on staging's iPhone simulator: a long answer fades in within about 0.3 s, the chat jumps to its end while it starts at the top, a whole list counts as one piece, and the thumbs show before the words.

## The plan

1. **Line by line:** each sentence, list line and card of a new answer comes in on its own, one after another, about 1.5 s at most however long it is (`messages.tsx`, `lists.ts`).
2. **Read from the start:** when a new answer does not fit on the screen, its question stays at the top instead of the chat going to the end; the down arrow goes to the end. A short answer stays as it was. Someone who scrolled up is never moved (`scroll.ts`).
3. **Steps:** each one slides in and its check pops (`steps.tsx`, `motion.css`).
4. **The thumbs come last.**

Still only opacity and transform, off for people who turned animations off, and answers already there never move. The words are all there from the start: nobody waits longer for the AI.

## Done when

- Unit tests for the sentences; format, lint, typecheck pass
- A recording on the iPhone simulator shows the four points, for a long and a short answer
- The owner has seen the video

## Owner's part

- How smooth it is on a real old phone

## Not in this task

- Words appearing as the AI writes them (streaming)
- Answers in a chat's thread

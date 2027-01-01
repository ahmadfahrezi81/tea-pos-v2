# Task 164 — The Assistant talks like a person, and chat shows formatting

**Status: done 2026-12-30, [PR 306](https://github.com/ahmadfahrezi81/tea-pos-v2/pull/306), on staging. Integration, end to end, unit: pass. The affected evals pass; two failed once each and passed on repeat. The 10 conversations again: 3.7 before, 4.7 after (our own scoring), as fast and as cheap. Checked on staging's iPhone simulator: bold, the draft box, "make it shorter" on the last answer. Seen once there: an answer came in below the screen and the chat did not follow it. Production waits for the release (task 154).**

## The goal

Ten ordinary conversations in the app (summaries, vague questions, thinking together, writing help) scored 3.7 of 5 on average: good at digging and writing, weak at following a chat. Answers are also hard to scan, because chat can only draw bullets and numbers. Make both better without making old phones work harder.

## The plan

1. **Formatting** (`packages/chat/lists.ts`, `messages.tsx`), our own small reader, no library:
    - `*bold*` (`**bold**` too), as WhatsApp; an empty line is a gap between thoughts
    - `` `code` `` is a grey box, a tap copies it: for what is copied exactly
    - web links in people's messages open with a tap (never in the Assistant's answers)
    - `> ` lines: a quote in chat; in the Assistant's answers a draft box with Copy
    - in the Assistant's answers, a list where every line is a name and an amount lines the amounts up on the right
    - no italics, headings, tables, colours or toolbar
    - the chat list, Activity, search, quotes and notifications show the words without the marks
2. **Light animation:** each step fades in, and an answer that just arrived rises in part by part. Only opacity and transform; off for people who turned animations off. Older answers never move.
3. **Tidier steps:** the same look-up about the same thing is one line ("A store's day · Laladon · 8 times").
4. **How it answers** (`instructions.md`, `turn.go`):
    - "make it shorter", "which one was it" mean its last answer; an older card still waiting is marked as older
    - a summary is two or three sentences first, numbers only when they help
    - a rough estimate or an opinion when asked, said to be rough and what it is built on
    - a draft is written first, then it asks where to post it
    - found in the second round: an Indonesian follow-up answered in English (the message's language is now worked out in Go and given to the model), a share it worked out itself, the wrong biggest cost (the finance tool now names the two largest), an old warning in chat told as current
    - kept: every fact from a tool, access, no made-up reasons, never how much to buy, cards for every change

## Done when

- Unit tests for the formatting (typed text that only looks like it stays as typed); integration tests pass
- The evals the new rules touch pass on the real model
- The same 10 conversations again in the app, scored beside the first round

## Later

- A What's new line for bold, quotes and web links in chat, with the release's notes (this version's entries are full)
- Done 2026-12-30: a second Office admin has the Assistant on staging (the PostHog flag). Ask what they tried and what went wrong
- Words appearing as they are written (streaming): only if the light version is not enough on a real old phone

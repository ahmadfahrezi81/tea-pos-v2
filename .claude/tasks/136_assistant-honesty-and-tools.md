# Task 136 — The Assistant: honest when it can't see, and two missing tools

**Status: built 2026-12-23, not merged yet. Honesty test: 31 questions, 3 times each, nothing made up. Evals: 65 of 65. Left: the numbers against the screens on staging, after the merge.**

## The goal

The Assistant says so when it can't see something, and can see more: cups per person, and Finance. Item 33 of [RFC: The Assistant in chat](https://app.notion.com/p/43e95a7154058176904cf9ee74c2adc1), before any screen is built.

## What the honesty test found (2026-12-23, made-up business)

27 questions, 3 times each. 22 were right every time.

| Question | It said | Why |
|---|---|---|
| Which tasks weren't finished yesterday? | "Nothing was left unfinished" (3 of 3) | It has no tool for Tasks and answered from the stores' closings instead |
| How many cups did one person sell this pay period? | 0 or 30, the truth is 50 | `pay` counts approved cups only, without saying so, and no tool counts cups per person |
| How much profit this month? | "The apps don't track profit" (2 of 3) | Finance has it, no tool |
| How much is in the bank? | "This app has no bank data" (2 of 3) | Finance has it, no tool |
| What was the busiest hour? | Right here, counted by itself from at most 50 orders | Wrong on a busy day; not in this task |

## The plan

1. **"Not ready yet"** in `api/internal/assistant/about.md`: Tasks and Supply. Asked about them, it says in one line that it is still being built and it can't answer yet, and calls no tool. When one is ready, its line goes and its tool comes, in the same PR.
2. **One rule** in `instructions.md`: when no tool shows what was asked, say you can't see it; never answer from something that only looks similar, and never say the app doesn't have it.
3. **Cups per person:** `sales` can also give each person's cups over the range, all stores together or one (`sellers: true`), most first, added up by person and not by name. `/stores/live` already returns them, so there is no new route or query. It also adds whoever is on shift now, with 0 cups, whatever the range: those are left out. `pay` says its cups, commissions and claims are the approved ones only.
4. **A `finance` tool,** read only, for one month (this month by default):
   - the month as the Finance screen shows it: in, what was spent by type, ours, not recorded, and what is left
   - each pocket (cash, bank, savings) with its balance now and when it was last counted
   - from `getFinance`; no new route. The numbers are the screen's, never worked out by the model
   - it says that what is left is only as complete as the costs typed into Finance
5. **Who may use it:** the same people as the screen (`auth.Area("finance", auth.Guest)`). `Tool.Allowed` only knows an app's level today, so it learns areas; without this, anyone in the backoffice would be offered the tool (the route would still refuse them). Someone without Finance is told they don't have access to it, never a number: `whoAndWhen` (`turn.go`) gives the model only the backoffice and chat levels today, so it gets the Finance level too, with a line in `instructions.md`.
6. **Small, found by the test:** `pay` refuses `this_pay_period`, a word `sales` accepts, so the model asks twice. It takes `this_pay_period` and `last_pay_period` too.
7. **Tests:**
   - `tools_test.go`: cups per person against the orders; Finance against its own route; Finance refused and not listed without the area, also for a backoffice admin
   - the eval business gets pockets, a count and some spending, so profit and bank have a right answer
   - `honesty_test.go` (written, not committed yet): profit, bank and cups per person become "must give the number"; new questions for Supply, and for someone asking about Finance without access (the evals' `turn` always asks as the owner, so it learns to ask as someone else)
8. **Run both** before the PR: the honesty test (about 29 questions, 3 times each) and the 65 evals, about $0.04 together. Read every answer, then write the result into the RFC.

## What the tests found while building

- Tea left over at closing was called "Supply, still being built". It is not: it now says it can't see it.
- "No claim was recorded" for a rejected claim: `pay` now says rejected ones show in no tool.
- One Indonesian question answered in English: another example in `instructions.md`.
- One of the 93 answers gave today's sales per store without the total; the numbers were right.

## Done when

- Every honesty question is right 3 out of 3, read by hand and not only by the checks
- The 65 evals still pass
- Cups per person and Finance's numbers match the screens on staging's test business

## Not in this task

- **Later tools,** each when wanted: busiest hours (`salesHours` exists), leftover tea (`teaWaste` exists), rejected claims, weather (yesterday to tomorrow only)
- **A tool for Tasks or Supply:** once they are ready
- The two backend fixes in the RFC's Next: the 6th question in a long chat, and knowing that older messages exist
- The screens (task 137)

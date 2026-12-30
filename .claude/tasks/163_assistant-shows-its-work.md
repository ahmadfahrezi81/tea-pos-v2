# Task 163 — The Assistant shows its work

**Status: done 2026-12-30, [PR 306](https://github.com/ahmadfahrezi81/tea-pos-v2/pull/306), on staging. Integration, end to end: pass. Evals: 211 of 214 (the 3 misses are wording only). Checked on staging's iPhone simulator: the new error message, an answer in about 10 seconds. Production waits for the release (task 154).**

## The goal

A question with several parts, or a big one, feels handled: the person sees what it is doing, always gets an answer, can check several changes at a glance, and reads the real reason when it can't answer. From the owner's feedback of 2026-12-30 (Notion: the staging feedback page).

## The plan

1. **Never throw work away** (`internal/assistant/turn.go`). Up to 10 model calls and 25 tool calls a turn. When either runs out, or the turn has read too much, the model is asked once more without tools: answer with what is there and say what is missing. `assistant_too_much` stays only for when that fails too.
2. **The steps show while it works.** Every step is already saved as it happens; now it is also announced, and `GET /assistant/messages` gives the running question its `steps`: the tool, what it is about (a store, a person, a period), and whether it is done. One that was refused is left out. The phone words them in both languages. Once answered, only the answer stays.
3. **Several cards are short.** Two or more open cards from one question draw as one row each: what it is, its button, and a tap opens the whole card. A card that deletes, warns, approves pay, or is too long to show whole on a few lines is never short.
4. **One message per cause**, and a button only where it helps:

    | Cause | Button |
    |---|---|
    | Today's limit, ours (`assistant_daily_limit`) | none |
    | The AI service's budget or credit (`assistant_budget`) | none |
    | The AI service is down or slow (`assistant_unavailable`) | Try again |
    | Too big, or cut off (`assistant_too_much`, `assistant_cut_off`) | none |
    | Signed out first (`assistant_signed_out`) | Ask again |
    | Our mistake (`assistant_failed`) | Try again |

    The same in a VIP thread, in words. No credit left (402) counts as the budget, not as the service being down.
5. **Four mistakes:** "who hasn't been paid" also looks at what waits for approval; one part's day is never given to another part, and money without a day is today; it never says how many cards there are, and says what was refused; a corrected message closes the old one (`post` gets `replaces`, as the changes have). Found while testing: "claims under 30rb" once took a 50rb one, so `approve` gets `under` and `over` and Go compares.

## Owner's part

None for this. (Still open from 162: `ASSISTANT_HOSTS` in Infisical's staging.)

## Done when

- Integration tests: each cause gives its own code, the limits end in an answer, a running question lists its steps, a corrected post closes the old card.
- Evals: the four mistakes, on the real model.
- The same questions asked on staging's phone screens before and after, plus about 20 everyday ones, written on the feedback page.

## Not in this task

- Words appearing as they are written (streaming).
- One button that saves several cards at once: each change keeps its own tap.

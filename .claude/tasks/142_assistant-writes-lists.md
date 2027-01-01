# Task 142 — The Assistant writes lists, less when there is a card, and thumbs up and down

**Status: built 2026-12-24, checked by the owner on a local copy of staging (checks 1 to 21 of the testing page). The final version: 95 of 95 questions, honesty 93 of 93. Still to see on staging after the PR.**

## The goal

An answer with several numbers is easy to read on a phone, every time. The chat already draws lists (change 11 of [the testing page](https://app.notion.com/p/43f95a715405816799a8d4565d5d47f7)); the Assistant writes them only sometimes.

## Sketches

```txt
Now                                     After
┌──────────────────────────────────┐   ┌──────────────────────────────────┐
│ Yesterday all stores sold        │   │ Yesterday: Rp 3.100.000, 155     │
│ Rp 3.100.000, 155 cups. Store 1  │   │ cups.                            │
│ sold Rp 1.240.000 with 62 cups,  │   │ • Store 1: Rp 1.240.000, 62 cups │
│ Store 2 Rp 1.060.000 with 53…    │   │ • Store 2: Rp 1.060.000, 53 cups │
└──────────────────────────────────┘   │ • Store 3: Rp 800.000, 40 cups   │
                                       └──────────────────────────────────┘
With a card: one line, the card shows the rest
┌──────────────────────────────────┐
│ Store 1 sold Rp 1.240.000. The   │
│ day is not closed yet.           │
│ ┌──────────────────────────────┐ │
│ │ Store 1 · Wed 23 Dec    Open │ │
│ └──────────────────────────────┘ │
└──────────────────────────────────┘
```

## The plan

1. `api/tests/evals/cases_test.go`: questions on the shape of an answer (a list for several numbers, numbered steps for "how do I", one or two sentences with a card, no list for one number), in both languages. Run before the change, to know they catch it.
2. `api/internal/assistant/instructions.md`: when to write a list and how one looks; with a card, only what was asked and what stands out.
3. `api/internal/tools/finance.go`: the note tells the truth about costs (the stores' expenses and pay come in by themselves, only the others are typed), and names the money nobody has checked yet.
4. The whole set of questions again: nothing that worked may break.
5. **Found while testing:** three tools could be misread. `day` said `open: false` for a day that was closed again (now `stillOpen`); `waiting` had no total for commissions and claims apart; `finance` kept what is not recorded, and what the owner took, where they could be read as extra costs or as money we still have. No weekday unless a tool or the person gave it: it once said Tuesday for a Wednesday.
6. **Thumbs up and down** in place of "Wrong?": under the newest answer, and Good answer and Bad answer in the hold menu. One tap, the other one changes it, the same one takes it back. A migration adds `assistant_turns.marked_good_at` beside `marked_wrong_at`; `PUT .../assistant/turns/{id}/rating`; PostHog counts `assistant_rated` with good, bad or none, never the text.
7. **Three small ones from the testing page:** no Seen by or Copy link in Inbox's hold menu; "Cancelled · name, amount" on a cancelled card; no "The note cannot be edited afterwards" when paying (untrue since task 108).
8. **The store day card, shorter** (owner picked plain rows, 2026-12-24): Sales and Expenses, a line, Expected and Counted cash and, when they differ, the Difference on its own row, a line, who sold and their cups. No "Opened by", orders, coloured tiles or "Who worked" heading. The same card in every chat that shows a store's day.
9. **Shorter still** (the owner, 2026-12-24: succinct, bullets and sub-bullets, easy on a phone): one line that answers, then the list, what belongs under a line two spaces in, a remark on its own line, and at most one short line after the list. Finance gives the four largest costs and the smaller ones as one line with their total; `details` names them all, and adds when the money was last counted and what the owner took, only when asked. Stores come with the largest sales first.
10. **An amount picks the claim** (found by the test questions): "reject Agus's 35rb claim" now and then made a card for both of that person's claims. `approve` takes an `amount`, so the card holds only the items of exactly that amount.

## Done when

- The new questions pass, and the whole set passes as often as before. (2026-12-24: the new questions 5 of 10 before, 10 of 10 after. The whole set, 93 by then, on the final wording: 91; both misses 5 of 5 when asked again. Honesty: 93 of 93.)
- Checks 3, 4, 5 and 6 are asked again on staging and scored again.

## Not in this task

- @, photos and dictation in the Assistant's box; turning one person's notifications off. Both are in the testing page's Improvements.

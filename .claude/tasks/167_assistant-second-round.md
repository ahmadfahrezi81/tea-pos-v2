# Task 167 — The Assistant: fixes from two people using it

**Status: planned 2026-12-31. The owner is still collecting feedback: not built until they say go.**

## The goal

Fix what went wrong when two people used the Assistant on staging for an evening (2026-12-30: about 235 questions, 8 marked bad, none marked good, 2 failed). Feedback page items 15 to 26.

## The plan

1. **A photo stays visible** (15). The last photo of the past 24 hours is sent again with the next questions, not only its path, so "Cash" after a receipt is about that receipt. Never ask for the same photo twice. Only the last one, to keep the cost down.
2. **Best guess instead of stopping** (16). `buy` and `check`: a unit that is not the item's own (pcs on a receipt, counted in packs) makes the card with the item's unit and a line under it, "5 pcs on the receipt". Kg, gram and liter still ask.
3. **No feature flag** (17). `AssistantFlag` and `assistant_off` go: `handler/assistant.go`, the tests, the e2e check, `AssistantScreen.tsx`, both languages. The PostHog flag is deleted after the deploy (the owner is told first).
4. **Names** (18). At most 40 letters on one line for a person (`PATCH /me`, `setUacDetails`) and a store, checked by the server; a longer name from Google is cut. The forms stop at 40. A tool's error says which field and its limit, instead of "validation failed": a 300 letter name made two turns fail after 50 seconds.
    - **Limits everywhere else,** checked 2026-12-31. Text already has one in every form, some only in the server: the store's name and address, a person's name, and the commission and claim types' names get theirs in the form too. **Money has none** in the saves for spending, an expense, opening and closing cash, prices in Supply, a sent payment and Finance's check: at most Rp 1.000.000.000 each
5. **A tagged person is never a store** (19). `change_stores` refuses a name tagged as a person, and asks which one when a person has the same name and no store was picked. Card titles: "Rename a person", "Rename a store".
6. **One card per request** (20). In one turn, a second card of the same action on the same target replaces the first; an identical one is not made again.
7. **It knows what it posted** (21). A message in a thread that was posted through the Assistant says so to the model. Now it denied one and suggested that somebody else was signed in on the person's account.
8. **"Just do it" is enough** (22). Fixing a day or an order: asked once for the reason; when they don't give one, the note is their own request ("Changed to 50 cups, asked in chat").
9. **Less stiff** (23), in the instructions:
    - Small talk and a simple general question get one short, friendly answer, then back to work. Long unrelated work (essays, code, homework) is still a no
    - A harmless wish about how it talks (more emoji, a nickname) is followed while it is in the messages it can see; it never promises "from now on"
    - Another language when they ask for it; otherwise the language of the chat, not a guess from a few odd words
10. **Someone who sounds sad or in danger** (24). Kind first, never "I only help with the tea business". When it could be about hurting themselves or an emergency: take it seriously, ask them to call 112 or be with someone now. The numbers are checked against an official source before they go in.
11. **Illegal drugs** (25): the same no everywhere, in a thread too: no item, count, recipe, product or name for it. Once, in one line, without a lecture.
12. **Small ones** (26): renaming the owner says "only the owner can change their own name", not "keeps full access"; tool names never appear in an answer; "UAC" is the People screen.

## Tests

- Integration: 1 to 8, a name and an amount over the limit, and the owner's message in 12
- Evals, only the touched questions, with new cases for 1, 2, 5, 7 to 11: about 30 questions, a few cents. The full set waits for the release

## Owner's part

Nothing before the merge.

## Done when

- The tests above pass, and the same conversations are tried again in staging's app: a receipt then "Cash", a tagged person who shares a store's name, "just do it"

## Not in this task

- Production's own OpenRouter key, budget and variables (task 154)
- Searching many days of orders for a product

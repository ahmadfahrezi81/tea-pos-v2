# Task 169 — The first day's feedback

**Status: built 2027-01-01, PR open 2027-01-02. Format, lint, typecheck, unit and integration tests pass. On the real model: the 6 new questions, and 59 older ones on Supply, several things at once and threads, all pass (about 9 cents). Not seen on a phone yet.**

## The goal

Four things the first day in production showed, rows 2 to 5 of the [feedback page](https://app.notion.com/p/44895a71540581de98cac208ede471a2). Row 1 (dictation) is its own task.

## The plan

1. **New items start with "Tell VIP when it's low" on** (row 2): in the form (`ItemForm.tsx`), for one added while writing down a purchase (`BuyScreen.tsx`), and when the Assistant adds one (`change_stock`, and a new item in `buy` or `check`). The Assistant's card shows it; "without telling VIP" still turns it off. Items already there stay as they are.
2. **More than five changes at once** (row 3): the Assistant makes the first five cards and says what is still to do. Today a fixed line ("Check each one, then tap its button.") takes the place of its words, so nobody hears about the rest: with five cards its own words stay (`repeatedCard` in `turn.go`), and its instructions say what to write.
3. **A number for an item never counted is a count** (row 4): no word of buying, no price and no shop means `check`, not `buy` (instructions, the two tools' descriptions).
4. **A name alone keeps the chat's language** (row 5): "Tunai" after an English question is no Indonesian message, and "ok" after an Indonesian one is no English one. `domain.LanguageAfter` looks at the messages before it, for the note to the model and for the line above a card.

## Done when

- Unit tests for the language, integration tests for the new item and for five cards
- New eval questions for points 2 to 4, and the Supply ones that could break (buy or count), pass
- Format, lint, typecheck and tests pass; What's new lines for 2027.01.2

## Not in this task

- Dictation (waits for the owner's recordings)
- More than five cards in one answer

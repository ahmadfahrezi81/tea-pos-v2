# Task 150 — Supply through the Assistant

**Status: in the PR into staging of 2026-12-29, built 2026-12-24, tests pass; to check with the owner. Task 158 replaced cups per unit, "thrown away" and "higher is a purchase" in its tools.**

## The goal

A whole shopping trip in one message or one photo, one card, one Save. The main way in. [RFC: Supply](https://app.notion.com/p/42f95a7154058124ae56e9eb84a4c0dd), items 9, 10, 11, 12, 20, 23, 24 and 32, flows 2 to 4.

## The plan

1. **Four tools** (`internal/tools/supply.go`), each with the access of its route in task 149:
   - `supply`: what is left and days left, all or by name; the last purchases; those without a price (with their ids); the list with its units
   - `buy`: lines (name, amount, unit), the date, new items, and the cost when it was said. Calls `POST /supply/entries/preview`
   - `check`: what is really there, several items. Calls `POST /supply/checks/preview`, with the moment of the message as when it was counted
   - `cost`: the price of purchases already saved: one total, or apart. Calls `POST /supply/costs/preview`. Office members only
2. **Names to items:** no list of words in the code. Go takes only a name on the business's own list (upper and lower case the same, or part of it). Anything else comes back with that list, so the model can see that "gula" is their Sugar and ask again with its name; the card always shows the item's own name. More than one fits: the tool names them, and the model asks. Still unknown: the card offers it as a new item only when the person said it is for the business
3. **One new kind of preview** (`internal/domain/preview.go`): `PreviewSupply`, holding the route (entries, checks or costs) and the exact body it takes, signed like the others. `Confirm` sends that body, so what was shown is what is saved. Its key is the preview's own, as today: a second tap saves nothing new. If the list changed since (an item gone, a purchase or a count by someone else), the answer is `preview_changed`; cups sold in between never cause it
4. **A corrected line:** "syrup was 2" makes a new card, and the old one in this chat ends as cancelled. New for every kind of card: `buy`, `check` and `cost` close the last open card of the same kind
5. **The card** (`packages/chat/cards.tsx`, `contract/assistant.go`): title, one line per item ("Sugar + 5 kg, about 11 days left after this"), what was left out, the warnings of the preview, total and paid from when known, **Save** and Cancel. The words of the box above 10 lines: the first 10 and "5 more", the sheet shows all. After Save: "✓ Saved 4 items"
6. **The price, asked once:** on the saved card itself, for an Office member and only when no price was given: "How much was it? You can skip this." A tap opens Supply's price form for those purchases; in the seller app, which has no Supply, it is only the question. Typing it in the box works everywhere, since the model is told how its earlier cards ended and `supply` gives it the ids. No turn runs by itself after a tap, so asking costs nothing
7. **Receipts:** the model reads the lines, leaves out what is not for the business (soap, snacks) and passes what is left; the total is what was left in, never the whole receipt. The card names what was left out; "the soap is for the store" makes a new card, where soap counts as money, not as stock. Lines that don't add up: the card says so
8. **The photo becomes the receipt in Finance:** `Session` gets the question's photos, as it has its tagged people. `POST /supply/costs` accepts a photo of the caller's own Assistant folder, or of a chat message the caller wrote (task 152: checked by that message's id, since chat's folder has no part per person), and copies it to the receipts bucket before saving (`files.Storage` gets `Copy`), because the Assistant's photos go after 30 days. When the copy fails, nothing is saved and the card can be tapped again
9. **Its instructions:** "Not ready yet" loses Supply (`about.md`), a line on what Supply is, a photo may now become a purchase, and the rules for units, for asking which date, and for never guessing an amount. The Tea-Center's people have no `cost`: a price they mention is left out, and the card says so
10. **The e2e test's list of tools** gets the four names; `/mcp` gets them too

## As built

- **What "changed since" means** is checked in the routes: a preview answers `seen`, a save sends it back as `expect`. An item renamed, gone or added by someone else, a newer count, or a purchase from before a count ends the card. Cups sold never do, and neither does another purchase of the same item: it adds up either way
- **The app a tool calls as:** the Office where the person's level there is enough, else the Tea-Center. So a price said by someone who only has the Tea-Center is left out, and the card says so
- **Asked before there is a card:** which item, how many in a sack, 4 cups or 4 packs, whether a purchase on the day of a count was already in it, where it was paid from the first time, and whether a pocket's missing money was this
- **The price question** stays on the saved card until there is a price (`assistant_messages.saved` keeps the purchases' ids). "Add the price" opens the no price page with them picked, in the Office only
- **A correction keeps the receipt:** a question without a photo still means the chat's last one, for a day
- **Found by the evals and fixed:** a photo sent without any words failed, for every question since task 142

## Checks

- **Integration:** each tool's card and its save, all lines or none; the closed old card; the second tap; the copied receipt; a guest, a Tea-Center member and a seller
- **Evals (paid, by hand; the number of calls told to the owner first):** about 25 new questions 3 times each, in both languages: long lists, spoken numbers ("setengah kilo", "2 pak"), two brands of tea, corrections, late purchases, 5 made-up receipts with things that are not for the business. Then all the old ones once

## Claude's choices, to strike out or change

- Nothing said about the date means today
- "Paid from" is the pocket used last for Supply; the first time the card asks
- A card holds at most 30 lines; more: "send it in two parts"

## Owner's part

- During the checks: photos of 2 or 3 real receipts, from both phones

## Done when

- The checks pass, and checks 37 to 42 of the testing page

## Not in this task

- Saying it in VIP's thread: task 152
- Any price list or shop comparison

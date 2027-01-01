# Task 159 — The recipe as free lines

**Status: in the PR into staging of 2026-12-29, built 2026-12-29, tested on the local copy (tests, end-to-end, screens at phone size).**

## The goal

The recipe is free, but not one box of text a model has to interpret. The owner, 2026-12-25: "we can't save this recipe in a type of db thing, recipe need to be free"; 2026-12-29: "I don't know what I feel about free text", JSONB. It replaces the recipe part of task 158. [RFC: Supply](https://app.notion.com/p/44195a7154058150a264dfe993e608e9).

## The plan

1. **Groups of lines, named by people** ("Every tea", "Flavoured tea"). A line has:
   - **what** it is, in their own words (the only thing needed: a line can be just a note)
   - **how much in one cup**, as people say it: "40 g", "about 2 g", "to taste"
   - **how much one holds**, also as people say it: "1 kg", "25 cups"
   - **which of our supply it is**: none, one or several (every syrup)
2. **Kept as JSONB** (`supply_recipes.groups`), so its shape can grow (cup sizes, one drink's own amount, steps) without a change of the table. The text, how the model read it and its status go away (a new migration)
3. **Plain rules read the amounts** (`internal/domain/recipe.go`, unit tested): the number, "about" or not, a comma or a dot, "40-50" as its middle, g and kg, ml and litres; other words ("scoops") only against the same word. What can't be read is no error: the line keeps its words, and the stock checks teach the app, as without a recipe
4. **The API:** `GET /supply/recipe` (guests of the Office) with, per line, how many cups one is enough for; `PUT` the whole recipe (members), with the time of the one they saw: someone else's change in between is refused (`supply_recipe_changed`), never overwritten. An item on two lines goes by the first
5. **The model no longer reads the recipe:** its job, prompt, status and evals go. Receipts stay as they are
6. **The screens:** Recipe shows the groups as cards, each line with its amount and "1 pack is about 25 cups". A tap on a line opens its own page (what, one cup, one holds, then our supply with square ticks), with Save and Remove. A group's 3 dots: rename, remove
7. Words in both languages, Help, tests

## Done when

- "40 g" with "1 kg" says 25 cups at once, without a model
- "to taste" and a note are saved and change nothing
- A syrup line with every syrup ticked counts for each of them
- Two people changing it at the same time never lose a line
- The Tea-Center still can't see it

## Not in this task

One drink's own amount, cup sizes, moving lines, the price of a cup.

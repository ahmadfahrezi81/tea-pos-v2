# Task 182 — The recipe for admins, in More; Low stock in Settings

**Status: built 2027-01-02 on `feat/recipe-admins-more`; tried on the local copy at phone size as an admin and as a member, all checks pass.**

## The goal

The owner: the recipe should also be in More's list, and only an admin may see it. Low stock stays in Supply, and is also under More, Settings, because it is rarely changed.

## The plan

1. **Recipe, admins only:** Go refuses `getSupplyRecipe` and `updateSupplyRecipe` to anyone under an Office admin. In Supply's ⋮ the row shows only for them, and the recipe's pages send anyone else back to Supply
2. **What tells the recipe:** an item's "By the recipe" (what a week would use by it) is left out for everyone else, as it already is for the Tea-Center
3. **The Assistant:** `supply` with the recipe and `change_recipe` only for admins; its words about members and guests say so
4. **More:** Recipe under Products, admins only
5. **Settings:** Low stock, the same page as Supply's. Settings is already admins only
6. Help's two topics and What's new (2027.01.4)

Supply still counts down by the recipe for everyone; only the recipe itself is hidden.

## Done when

- The permission, recipe, learning and tools tests cover a member and a guest being refused, and every check passes
- On the local copy at phone size: an admin finds both and Back returns to where they came from; a member sees neither

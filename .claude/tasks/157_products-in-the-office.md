# Task 157 — Products in the Office

**Status: in the PR into staging of 2026-12-29, built 2026-12-25, tests pass, waiting for the owner's check.**

## The goal

The Office shows what we sell, lets an admin change it, and says which supply goes in each drink. [RFC: Supply](https://app.notion.com/p/44195a7154058150a264dfe993e608e9), item 19. Task 158 needs the links to guess what is left.

## The plan

1. **The link:** a new table `supply_item_products` (item, product): which drinks an item goes in. Only which, no amounts. A migration of its own
2. **The API**, in the Office only:
   - `GET /tenants/{tenant}/catalog`: every product (name, price, photo, sold or not) with its supply; guests may read. The seller app's `/products` stays as it is
   - `POST` and `PUT /catalog/{id}`: name, price, photo, sold or not, its supply; admins only, `.Idempotent()`. No delete: "Stop selling" sets `is_active` and what v1 reads (`status` `inactive`)
   - An order keeps the price it was sold at (`store_order_items.unit_price`, already so)
3. **A changed price reaches the phones:** a change announces `product` to the business, and the seller app's product list refetches on it. A phone that missed it is already refused (`errProductChanged`); the app then refetches the list, so the next try has the new price
4. **The screens:** Products as a row in More.
   - The list: photo, name, price, and what goes in it. No longer sold is a section at the bottom
   - One product: its supply first, a tap opens the item. Edit (admins): name, price, photo, Stop selling. "What goes in it" has its own page (`/products/<product>/items`), opened with Change: search, what is in it on top, square ticks, Save (2026-12-26: a sheet inside the form was hard to use)
   - A new product starts with the supply that most drinks have ticked (cups, sugar, tea), so only its syrup is added; once saved, its page opens
   - A supply item shows and changes the same link from its side, "Used in": the same page (`/supply/<item>/uses`) with the drinks' photos and "All drinks" on top; not in its edit form
5. **Photos:** `PhotoInput` with the `product_image` purpose we have
6. Words in English and Indonesian, Help, What's new

## Suggestions (strike out what you don't want)

- Only admins change products; members and guests look
- Saving a new price asks once: "Sellers will charge Rp 6.500 from now on"

## Done when

- A price changed in the Office is on an open seller phone without a restart, and yesterday's orders keep the old price
- A product no longer sold leaves the seller app and stays in old orders and Insights
- Leci lists its syrup, and the syrup lists Leci
- Integration tests: who may write, a price change against an order with the old price, stop selling, the links

## Not in this task

Categories, the order of the products in the seller app, prices per store, and how much of an item goes in a cup (the recipe, task 158).

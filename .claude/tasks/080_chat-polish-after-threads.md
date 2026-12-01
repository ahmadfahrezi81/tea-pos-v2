# Task 080 — Chat polish after threads

**Status: built 2026-12-01 (the owner's go: the easy items first, one PR, then a release); the add-reaction sheet and the photo sheet tried on the owner's local server; who reacted and the rest: the owner tries on staging.**

## The goal

The easy items of [[Feedback] RFC: Chat polish after threads](https://app.notion.com/p/42995a7154058157bda5d229a4fbc735): items 1, 2, 3, 4 and 7.

## The plan

1. **Room under every row** (items 1, 2): `Row` in `packages/chat/ChannelScreen.tsx` gets space below as well as above, so a held row's highlight covers it evenly and joined rows (in a thread too) sit a little apart.
2. **The thread line is a real button** (item 3): full width of the message, a light border, the faces, "3 replies", the last time and a chevron.
3. **The add-reaction button** (item 4): looks like a button (bordered, the chips' size); a tap opens a small sheet with the six reactions (`packages/chat/reactions.tsx`), not the whole hold sheet.
4. **Who reacted** (owner, 2026-12-01, as WhatsApp): a tap on a reaction opens a sheet: All and each emoji with its count, then each person with photo, name and emoji; mine says "Tap to remove".
5. **A photo tapped** (owner, 2026-12-01, as WhatsApp): a sheet with the photo large and the name under it (nothing at the top), and the VIP badge; nothing more about the person. System's photo shows what System does, as Slack's for an app.
6. **The add-reaction button beside reactions** (owner, 2026-12-01, as Slack): wherever a message already has reactions, not only under a thread's first message.
7. **Light only what is pressed** (owner, 2026-12-01): a finger on a button in a message (Reply, a reaction, a photo) lights that button, not the whole message; a menu opened from a ⋮ leaves the message unlit. Holding the message still lights it.
8. **A header before every card** (item 7): a message from System, or one with a shared screen, never joins the one above; its name and photo always show.

## Done when

- Format, lint, typecheck and tests pass; the owner tries it on staging.

## Not in this task

Item 5 (photo previews): measured on the Galaxy M11 first. What chat says by itself: its own RFC.

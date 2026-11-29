# Task 079 — Chat v2.1: the Slack look

**Status: planned 2026-11-29, in build order (owner: "order it by execution; weather last, I'm still thinking"). Each group is drawn in ASCII and agreed before it is built.**

## The goal

[[Feedback] RFC: Chat v2.1, the Slack look](https://app.notion.com/p/42395a71540581bdb40bf22d71d55adc): chat looks and works like Slack's phone app. One PR per group, each released when ready.

## The plan, in order

1. **Fix: the payslip's receipt** (RFC item 8). The receipt lives in a private bucket (`payroll-proofs`); the payslip screen signs it, the chat's payslip screen shows the raw address, so the image is blocked. Sign it the same way (`resolveLinks` gets the file storage). Small, first.
2. **The Slack row** (items 1, 4, 11, 12): the foundation the rest sits on.
   - No bubbles: photo, **name** and time on one line, the text under it, full width. The same person within a few minutes joins under one header. Replaces 2026.11.19's one large bubble.
   - A shared screen (and System's) is a full-width card under the text, as Slack's link previews.
   - Store chats show the store's icon, not #.
   - My own name in a message has a yellow background; the row a light yellow tint.
   - Message text the size Slack and WhatsApp use (measured on the same phone first).
3. **The hold menu** (items 6, 2, 10): a sheet from the bottom, quick reactions on top, then actions with icons (Reply in thread, Copy, Edit, Delete). System's messages get it too (react, reply, copy; no edit or delete). Buttons in messages look like buttons.
4. **Photos and files** (items 7, 9): photos inline, full width up to a set height, several in a grid, tap for full screen; files as a row with name and size. Item 9's misbehaviour is noted when the owner shows it.
5. **Threads** (item 3): "3 replies" under a message opens the thread. Open question: does a thread reply also show in the channel (Slack's "also send to channel")?
6. **What chat says by itself, and weather** (items 13, 5), last (the owner is still thinking): read a week of the app's own messages, then keep, quiet (no push) or drop each kind.

## Done when

- Each group above is released, or moved to a later step with the owner's OK.

## Not in this task

Requests approved in chat (its own RFC; uses group 3's buttons); Step 71 (the sellers' move).

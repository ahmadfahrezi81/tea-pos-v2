# Task 089 — Forward a message

**Status: built 2026-12-05, to see on staging:** the integration test covers the copy surviving its original, open only for its chat's people, refused from a chat the sender cannot read and for a deleted message. A forward with no note says "Forwarded" in the chat list and its push says what it forwards. (086-088 are kept for the codebase cleanup RFC's own session.)

## The goal

Hold any message, Forward, pick a chat, add a note if wanted: it lands there as a short card of the original, as Slack's. Notion: [Feedback] RFC: Forward a message (items 1-5; the owner left the details to Claude, 2026-12-04).

## The plan

1. **Go, the contract:** `PostChatMessageInput.Body.Forward {channel, message}`; `ChatMessage.Forward` (`ChatForward`): the original's chat (id, kind, name), its id and its thread's first message, author and photo, System's event and data, text, when, its first photo, its shared screen, and `open` (the reader is in that chat).
2. **Go, the post:** the original is read only from a chat the sender may read, not deleted; a copy of it is saved in the new message's `metadata.forward` (a copy, not a peek: a later edit or delete does not change it). Text may be empty; the push as any message.
3. **Go, the reads:** messages, threads, Activity and the post's answer fill each forward: its photo signed, its screen resolved for who may, `open` for who is in that chat. One read per page.
4. **Phone:** Forward, a fourth tile in the hold sheet (not on a deleted message); the Share sheet's picker made general (a screen or a message), with its note; the card under the sender's text: the original's face and name · when, three lines of text (or System's event text), its first photo, its screen card, "in #chat ›" opening it (its thread, if a reply) only when `open`.
5. **Tests:** integration: forward into another chat, the copy survives the original's edit and delete, a reader outside the original's chat gets `open: false`, a chat the sender cannot read is refused.

## Done when

- A forwarded message shows its card in the chat it went to, in both apps; a reader in the original's chat can open it.
- `pnpm lint`, `pnpm typecheck`, the integration tests pass.

## Not in this task

Forwarding to several chats at once (one, as Slack's Share message).

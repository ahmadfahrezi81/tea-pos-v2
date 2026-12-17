# Task 124 — A pasted message link shows its preview in the box

**Status: in progress 2026-12-17 (branch `feat/developer-channel`): built and tested; checked on localhost (preview above the box, ✕ sends the plain link).**

## The goal

As Slack: paste a message's link into the message box and its preview shows above the box before sending, with ✕ to drop it. Today the box shows only the address; the preview appears once sent (task 089: the server copies the message into the new one, `messageLinkIn` in `internal/handler/chat.go`).

```
 ┌──────────────────────────────┐
 │ ▌from Developer · 06:00      │ ✕
 │ ▌Totals don't match          │
 │ ▌Pagelaran · Sun 19 Apr      │
 ├──────────────────────────────┤
 │ check this tea-pos.app/…|    │
 │ [+] [☺] [@]              [➤] │
 └──────────────────────────────┘
```

## The plan

1. **Go, a read** (`internal/contract/chat.go`, `internal/handler/chat_forward.go`): `GET /tenants/{tenant}/chats/preview?link=<url>`, `.InTenant()`, chat access. It runs what sending runs (`messageLinkIn`, `forwardFrom`, `fillForwards`) and returns the same `ChatForward`, so the preview is exactly what will be sent. A link the caller can't read, or not a message link: `link_not_found`, and the box shows nothing.
2. **The box** (`packages/chat/ChannelScreen.tsx`'s composer): while the text holds a message link (the same pattern as Copy link, `menu.tsx`), fetch its preview once (React Query, keyed by the link; 300 ms after typing stops) and show it above the text with `ForwardCard` (`packages/chat/forward.tsx`), smaller, and ✕.
3. **✕** drops the preview: the message is sent with `noPreview: true` and the server keeps the link as text, no copy. Removing the link from the text drops the preview too.
4. Only the first message link, as sending does today.
5. Integration test: a preview of a message the caller can read; `link_not_found` for one they can't.

## Owner's feedback, 2026-12-17 (localhost)

- **As Slack:** a pasted message link is taken out of the text and held above it as one slim, full-width line (face, who, which chat, the start of the message), not the full card. ✕ floats on its top-right corner and puts the link back as text. Send gives the same card as before.
- The box grows and shrinks with its text whenever it changes (a link taken out or put back too).

## Done when

- On staging, iPhone and Android: Copy link on a message, paste it in another chat: the preview shows above the box; Send gives the same card; ✕ then Send gives the plain link.
- A link from a chat the person isn't in shows no preview.
- `pnpm format:check`, `pnpm lint`, `pnpm typecheck`, `pnpm test` pass.

## Not in this task

- Previews of web addresses outside the app (other sites).

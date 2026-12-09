# Task 099 — Switches slide; search inside a chat; Activity filters; back from a link

**Status: done 2026-12-09, PR #225, released in 2026.12.7. Verified: the owner checked it on staging before the release.**

## The goal

Owner's feedback, 2026-12-09:

1. Switches (Chats' Messages / Activity, seller's POS / Kelola) feel native: the white pill slides to the picked side, and what it shows slides in from that side.
2. Chats loses its search bar at the top; each chat gets its own search instead, as WhatsApp (sketch B, picked): 🔍 in the chat's header opens a page whose whole top bar is the search box; the matches are a list, newest first; a tap opens the chat at that message, lit up.
3. Opened straight onto an inner screen (a notification, a link in a browser), back leaves the app (iPhone: an empty page). Back should walk up to the screen's parents first, on every phone and in a browser.
4. Activity gets Slack's filter chips, one line that scrolls sideways: All, Unread, @ Mentions, Replies, Reactions, System.
5. Activity shows others' reactions to your messages, as Slack: one row per message ("Dewi, Budi 👍❤️ reacted to your message"), at the latest one; gone when taken back; never unread, never a push.

## The plan

1. `packages/ui/form/Segmented.tsx`: one white pill behind the buttons, moved with a CSS animation from where it was (`--switch-from`); 3 px around it (owner: thinner). `useSwitchFrom` remembers the last choice; `group` carries it over a route change (POS and Kelola are two routes). `slideFrom` gives the content's class.
2. `packages/ui/styles/motion.css`: `switch-pill`, `slide-from-right`, `slide-from-left` (16 px and a fade, inside the page padding so nothing scrolls sideways; no forwards fill, so sheets stay fixed).
3. `packages/chat/ChatsScreen.tsx`, `apps/seller/src/home/{HomeHeader,POS,Manage}.tsx`: use them. Chats' search bar goes.
4. Go: `GET /tenants/{t}/chat/channels/{id}/search?q=` (chat access, the channel's own check): messages whose text holds `q` (2+ letters), not deleted, not in a thread, after a Clear chat; newest first, paged by `page.Input`.
5. `packages/chat/ChannelSearch.tsx`: the page; the search box in the header's title slot; a row per match (who, when, the text with the match in bold); a tap opens the chat with `?m=` (the jump Activity uses). A `search` kind in `HeaderActions` for the 🔍. Routes `chats/$channelId_.search` in both apps.
6. `packages/shell/session/app.tsx` `stackParents`: when the app's first history entry is an inner screen, the screens above it (each route's `parent`, any depth, until a tab or `lastRootTab`) go under it first, a tick apart (the history merges changes made in one tick). Moving around inside the app is untouched. `up` moves to `frame/routes.ts`.
7. `ListChatActivity` (`api/db/queries/chat.sql`): the visible channels once (`chans`), messages as before plus one row per own message others reacted to (`reacted`), and `@filter`. `filter` on `GET /chat/activity` (enum, default all); `reacted: {names, emojis}` on a reaction row.
8. `packages/chat/ActivityList.tsx`: the chips (`?filter=`, so back keeps it), the list per filter, the reaction row.

## Done when

- Switching in Chats and POS / Kelola slides both ways on a phone
- A word typed in a chat's search lists its messages; a tap lands on the message, lit up
- Opening a chat's info from a link: back goes to the chat, then Chats, then out
- Each chip lists only its kind; a reaction to my message shows under All and Reactions, and goes when taken back
- `pnpm lint`, `pnpm typecheck`, the chat integration tests pass (`TestChatSearch`, `TestChatActivityFilters`)

## Not in this task

- Opening with an earlier day still open: already handled by v1's database job (00:00 and 05:00 WIB, ends old sessions, never closes a day); a day that closes by itself is a later idea
- Searching every chat at once

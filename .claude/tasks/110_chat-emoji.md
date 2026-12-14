# Task 110 — Chat: emoji drawn by the app, the same on every phone

**Status: approved 2026-12-15 (owner: build it, with the typing line, one PR); in progress.**

## The goal

Chat draws every emoji from one set it ships (Twemoji), so an old phone shows the same as a new one. Reactions take any emoji, not only six. Typing `:` finds one. RFC: [Emoji drawn by the app, the same on every phone](https://app.notion.com/p/43695a715405810eb8f0f8bd6ec5ea34) (decided 2026-12-15).

## The plan

1. **The set, made once by a script** (`packages/chat/emoji/build.mjs`, run by hand, its output committed):
    - Reads Twemoji's SVGs and the emoji names (Slack's, from emojibase's `iamcal` list) as dev dependencies only; nothing of them ships in the bundle.
    - Writes `packages/chat/emoji/all.json` (every emoji without skin tones, about 1,700: the character and its file name) and `packages/chat/emoji/short.json` (the picker's short list, about 200: smileys, hearts, then 👍 ✅ 🙏 👏 🔥 🎉 🍵 🧋, each with its names).
    - Copies the SVGs to `packages/chat/emoji/svg/`. Each app that shows chat serves them at `/emoji/<code>.svg` (copied into its build by the shared Vite setup).
2. **Drawing:** `packages/chat/emoji/Emoji.tsx`: one emoji as an `<img>` of its SVG, its size kept while it loads (`1.2em`, no jump), `alt` the character, and on error the character itself. `withEmoji(text)` finds emoji in text (`Intl.Segmenter` by grapheme) and swaps each one in `all.json`; others stay as text. Used inside `withMentions` (`packages/chat/mentions.tsx`), so messages, replies, previews and the Activity list all get it.
3. **Kept on the phone:** the service worker (`packages/config/sw.ts`) keeps `/emoji/*.svg` once fetched (cache first). Not precached: only what a phone shows is ever fetched.
4. **Reactions, any emoji:**
    - Migration (`supabase migration new chat_reaction_any_emoji`): drop the six-emoji check on `chat_message_reactions.emoji`.
    - Go: the `{emoji}` path drops its six-value enum (`internal/contract/chat.go`) and is checked against `all.json`, embedded as a copy (`internal/chatevent/emoji.json`, copied by `generate`, checked by `generate:check`, as `whats-new.json`). An unknown emoji is a new `httpx.New` error (`errors.<code>` in both languages).
    - Hold menu (`menu.tsx`) and the add-reaction sheet (`reactions.tsx`): the quick row is the person's six most used, then a **+** that opens the picker. Counted on the phone (`localStorage`, per user), topped up with today's six (👍 ❤️ 😂 😮 😢 ✅). No migration, no request.
    - Chips under a message draw the reaction through `Emoji`.
5. **The picker** (`packages/chat/emoji/Picker.tsx`, a `lazySheet`): a search box, Recent (the same counts), then the short list's groups (Smileys, Hearts, More). Draws one group at a time; images `loading="lazy"`. Opened from the reactions' **+** and from a new emoji button beside the box's add button (`Composer`, `ChannelScreen.tsx`); a pick puts the character in the box at the cursor.
6. **Typing `:`** in the box: `:` and two letters shows up to six matches from `short.json` above the box (as mentions do today); a tap swaps `:te` for the emoji. `short.json` loads on the first `:`.
7. **The typing line, as Slack** (owner, 2026-12-15): over the box, on white, up to three small photos (overlapping) and the words in grey, nothing moving; the chat page no longer turns brand colour while it shows. Words as today ("Budi is typing…"). The Chats list's "typing…" stays.
8. **Credit:** one line in More → About for Twemoji's licence (CC-BY 4.0).
9. **What's new** (every app that shows chat): "Emoji look the same on every phone." / "You can react with any emoji." / "Type : to find an emoji." / "Who is typing shows their photo."

## Done when

- A message with emoji typed from the phone's keyboard shows Twemoji, the same in the iPhone simulator and an Android emulator.
- A reaction with an emoji outside the old six saves, shows and can be taken back; Go refuses a string that is not in the set.
- The quick row shows my most used after a few reactions, with no new request.
- The app's first screen is no bigger (`pnpm bundle-size`); opening a chat fetches only the emoji it shows; on the Galaxy M11 a chat with emoji scrolls as before.
- `pnpm lint`, `pnpm typecheck`, `pnpm test`, chat's integration tests pass.

## Not in this task

- The box itself showing our emoji while typing (RFC item 5: the phone's own until sent).
- Push notifications (the phone draws them).
- Custom emoji (RFC item 7: not doing).
- Skin tones.
- The mention bug (picking a mention closes the keyboard): its own card.

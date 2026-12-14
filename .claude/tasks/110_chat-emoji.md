# Task 110 — Chat: emoji drawn by the app, the same on every phone

**Status: approved 2026-12-15 (owner: build it, with the typing line, one PR); in progress.**

## The goal

Chat draws every emoji from one set it ships (Twemoji), so an old phone shows the same as a new one. Reactions take any emoji, not only six. Typing `:` finds one. RFC: [Emoji drawn by the app, the same on every phone](https://app.notion.com/p/43695a715405810eb8f0f8bd6ec5ea34) (decided 2026-12-15).

## The plan

1. **The set:** Twemoji's SVGs from `@twemoji/svg` (pinned, a dependency of `packages/config`). The shared Vite setup serves them at `/emoji/<version>/<code>.svg` (dev) and copies them into every app's build (about 1,900 files, 3.3 MB, skin tones left out), with `emoji/404.html` so a missing one answers 404. `scripts/emoji.mjs` (`pnpm emoji`, run by hand, output committed) writes `packages/chat/emoji/short.json`, the picker's list (160: smileys, hearts, then 👍 ✅ 🙏 👏 🔥 🎉 🍵 🧋, with Slack's names from emojibase's `iamcal` list, fetched by the script only).
2. **Drawing:** `packages/chat/emoji/Twemoji.tsx`: one emoji as an `<img>`, its size kept while it loads, `alt` the character, the character itself if the picture fails. `withEmoji(text)` finds emoji (`Intl.Segmenter`, `code.ts`'s `drawn`) and draws each; used in `withMentions` and wherever chat shows text (previews, quotes, Activity, search, forwards, Share). Not `@tea-pos/ui/Emoji` (the Fluent pictures for moods).
3. **Kept on the phone:** the service worker (`packages/config/sw.ts`) keeps each picture once fetched (cache first, only an SVG answer). Not precached.
4. **Reactions, any emoji:**
    - Migration `chat_reaction_any_emoji`: drops the six-emoji check on `chat_message_reactions.emoji`.
    - Go: the `{emoji}` path drops its enum and an added one must be in the picker's list (`internal/handler/emoji.json`, copied by `generate`, checked by `generate:check`); otherwise `unknown_emoji` (422). Taking one back needs no check.
    - Hold menu (`menu.tsx`) and the add-reaction sheet (`reactions.tsx`) share `useQuickReactions`: this phone's six most used (`emoji/used.ts`, `localStorage`, topped up with the old six), then **+** for the picker.
5. **The picker** (`emoji/Picker.tsx`, a `lazySheet`): a search box, Most used, then Smileys, Hearts, More; pictures load as scrolled near. Opened from the reactions' **+** and an emoji button beside the box's add button; a pick goes in the box where the caret was.
6. **Typing `:`** in the box: `:` and two letters shows up to six matches above the box, in the same card as the @ names; a tap swaps `:te` for the emoji. The list loads on the first `:`.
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

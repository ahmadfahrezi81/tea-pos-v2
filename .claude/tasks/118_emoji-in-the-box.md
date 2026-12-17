# Task 118 — Emoji: the keyboard stays, and the box shows ours

**Status: item 1 built 2026-12-17; item 14 waiting on the font download (owner's OK).**

## The goal

[Owner feedback round 3](https://app.notion.com/p/43795a71540581f7a556da2a3e2fbbe4), the last two items:

- **Item 1:** the 😀 button drops the keyboard and brings it back once a pick is made. As Slack, the keyboard stays up and the picker sits on it.
- **Item 14** (owner, 2026-12-17: do it now): an emoji in the message box shows as the phone's own, not ours (Twemoji).

## The plan

1. **Item 1:** `Drawer` gets `keepKeyboard` (it no longer blurs the box when it opens); the picker from the message box passes it, and its emoji buttons keep the focus on a tap (`preventDefault` on pointer down), so a pick goes in where the caret is with the keyboard still up.
2. **Item 14:** the box stays a plain text box and draws our emoji with a font made from the same set:
   - Mozilla's Twemoji font (COLR, the colour-font format Safari and Chrome both draw), cut down to the ~200 emoji of the picker's short list with `pyftsubset`, as WOFF2, in `packages/chat/emoji/`. Expected size: under 100 KB.
   - `@font-face` with a `unicode-range` of only those emoji, listed first in the box's `font-family`, so letters stay the app's font. Loaded only when a chat opens (the box is the only user), never with the first screen.
   - An emoji outside the short list, typed from the phone's keyboard, stays the phone's own in the box; sent messages show ours as today.
   - The build script that cuts the font lives beside it (`build-font.sh`), so it can be remade when the short list changes.
3. Tried on the iPhone simulator and the Android emulator on staging before the RFC card moves to Done.

## Owner's part

- OK to download Mozilla's Twemoji font (`Twemoji.Mozilla.ttf`, about 1.5 MB, from github.com/mozilla/twemoji-colr releases; code MIT, pictures CC-BY 4.0, already credited in More → About).

## Done when

- The keyboard stays up from tapping 😀 to the emoji landing in the box.
- 😂 picked or typed shows as Twemoji inside the box on iPhone and Android; the first screen's size is unchanged.

# Task 118 — Emoji: the keyboard stays up

**Status: done 2026-12-17 (PRs #269, #270); on staging, iPhone 17e and Android: the keyboard stays up, the picker sits on it, the emoji goes in at the caret. Item 14 not doing (owner, 2026-12-17).**

## The goal

[Owner feedback round 3](https://app.notion.com/p/43795a71540581f7a556da2a3e2fbbe4), the last two items:

- **Item 1:** the 😀 button drops the keyboard and brings it back once a pick is made. As Slack, the keyboard stays up and the picker sits on it.
- **Item 14:** an emoji in the message box shows as the phone's own, not ours (Twemoji). Skipped, see below.

## The plan

1. **Item 1:** `Drawer` gets `keepKeyboard` (it no longer blurs the box when it opens); the picker from the message box passes it, and its emoji buttons keep the focus on a tap (`preventDefault` on pointer down), so a pick goes in where the caret is with the keyboard still up.
2. **Item 14: not doing** (owner, 2026-12-17). A cut-down Twemoji font in the box would cost 60–100 KB per phone for a difference seen only while typing, with a risk iPhone Safari draws Apple's emoji anyway; Slack and Discord show the phone's own in the box too. Sent messages already show ours.
3. **Found on the iPhone (2026-12-17):** iOS moves the focus on mouse down, so `preventDefault` on pointer down alone lets the box lose it (the `@` button hid this: it focuses the box again). The 😀 button and the picker's emoji block mouse down too. Checked on a bare test page: with it, the keyboard stays even under a sheet.
4. Tried on the iPhone simulator on staging before the RFC card moves to Done.

## Done when

- The keyboard stays up from tapping 😀 to the emoji landing in the box.

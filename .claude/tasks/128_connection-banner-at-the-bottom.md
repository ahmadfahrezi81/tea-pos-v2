# Task 128 — Connection banner at the bottom

**Status: built 2026-12-19 (steps 0-4; the bottom room capped at 20 px, the owner's pick after the lab test). Step 5 waits on RFC item 9. Checked locally in the Browser pane; phones on staging after the merge.**

## The goal

The connection banner has been adjusted three times (feedback round 6, task 116, the round after). Settle it once: always at the very bottom, thin on phones with a home bar, hidden while typing. RFC: [Connection banner at the bottom](https://app.notion.com/p/43b95a7154058183bda3f18c6966ac60). This replaces task 116's special case.

## The plan

0. **Measure first** (RFC item 10): the page's `env(safe-area-inset-bottom)` in staging's Home Screen app on the iPhone 17e simulator and on the Android emulator (`tea-pos`, gesture navigation), and in a plain Safari tab on the iPhone. Write the numbers here before any code. If Android reads 0, its system bar sits under the banner in its own colour, which the page can't change: show the owner a screenshot before going on.

   Measured 2026-12-19 on a local test page (real footer, tabs and keyboard code; screenshots in the RFC's Test results):

   | Case | Inset | Banner (new rule) |
   | --- | --- | --- |
   | Browser, iPhone Safari tab, Android Chrome tab with 3 buttons | 0 | 32 |
   | iPhone installed | 34 | 46, colour under the home bar |
   | Android Chrome tab, swipe nav | 24 | 40 at 60%, 46 capped at 20 px, 50 at full |
   | Android installed, swipe or 3 buttons | 0 | 32, Android's own white strip below |
   | Keyboard open, both phones | - | hidden; the box sits on the keyboard |

   Android's installed app reads 0 in both modes, so there the banner sits above Android's strip, like a phone without gestures. The theme colour tints only the top bar.
1. `packages/shell/frame/MobileShell.tsx`: `<OfflineBanner />` moves after the tabs, the last thing in the footer, on every screen. The footer's `[&:has(>[data-edge])]:pb-0` goes (step 3 takes its place).
2. `packages/shell/frame/OfflineBanner.tsx`: the `edge` prop goes. The banner gets the class `connection-banner` and keeps only its colour, words and `pt-1.5`; its comment says it sits at the very bottom.
3. `packages/ui/styles/globals.css`, after the iOS 26 tab bar block (`@supports … anchor-name`), one place for all of it:
   ```css
   /* The connection banner, last in the footer: on a phone with a home bar that area is its bottom padding,
      in its colour; elsewhere (inset 0) the same small gap as above the words. */
   .connection-banner {
       padding-bottom: clamp(0.375rem, env(safe-area-inset-bottom), 1.25rem);
   }
   .shell-footer:has(> .connection-banner) {
       padding-bottom: 0;
   }
   :root[data-keyboard] .connection-banner {
       display: none;
   }
   ```
   - No JavaScript decides gesture or not: the phone reports the home bar area, 0 where there is none (a browser tab, Android with buttons).
   - The footer rule is plain CSS after the iOS 26 block, not a Tailwind `pb-0`: that block (`.shell-footer:has(> .tab-bar)`) is outside Tailwind's layer, so it would win over a utility and leave a white strip under the banner on tab screens.
   - **The keyboard slide (iPhone):** the banner folds with the frame's 250 ms slide instead of vanishing, or the chat box jumps down by its height and then slides up (the jump task 126 removed). So the keyboard rule is `max-height: 0; padding-block: 0; overflow: hidden` (base `max-height: 5rem`), with `transition: max-height, padding` only under `:root[data-keyboard-fit]` and the same curve as the frame, in the reduced-motion list too. On Android (`resizes-content`) nothing slides, so it goes at once, like the tab bar.
   - **The tabs on iOS 26:** inside the `@supports` block, `.tab-item` keeps its slim 4 px under the words only while there is no banner (`.shell-footer:not(:has(> .connection-banner)) .tab-item`); with the banner below, the normal 8 px.
4. `packages/shell/frame/OfflineBanner.tsx` (the owner said yes, 2026-12-19): Slow `bg-amber-700`, Back online `bg-green-700`. White small words on today's amber-600 and green-600 measure 3.2:1, under the 4.5:1 small words need; the 700s measure 5.0:1. No connection's gray-900 is 17.8:1.
5. `packages/shell/frame/ShellLayout.tsx` (RFC item 9, if the owner agrees): the previews run where `APP_VERSION` is `dev`, `preview` or `staging`, never on a release, instead of `import.meta.env.DEV` only. `preview.ts`'s comment says so.

```
gesture phone (tabs)        no home bar / browser       keyboard open
│ Home Tasks Chats   │      │ Home Tasks Chats   │      │ [message box]      │
│▓▓ No connection ▓▓▓│      │▓▓ No connection ▓▓▓│      │┌ keyboard ────────┐│
│▓▓▓▓▓ ───── ▓▓▓▓▓▓▓▓│      └────────────────────┘      (no banner)
└────────────────────┘
```

## Done when

All on staging's Home Screen app, with `?preview=offline`, `slow` and `back`, on the iPhone 17e simulator and the Android emulator, plus the Browser pane locally:

- A tab screen: the banner under the tabs, the tabs right above it with no gap of their own.
- A screen without tabs (Help) and a page with a Save button: the banner at the very bottom, under the button.
- iPhone: the home bar area in the banner's colour, words about 20 px above the edge, no extra padding.
- Browser pane (and Android, if step 0 reads 0): 6 px above and below the words.
- Chat with the keyboard up: no banner; it is back once the keyboard closes. On iPhone the message box slides with the keyboard both ways, no jump.
- A tab screen on iOS 26: the tabs keep 8 px under their words while the banner shows.
- POS (seller Home, cart bar), a Save button page and a list with the round +: all sit above the footer and move up with it.
- Back online: green, the same place and height, gone after 2 s.
- `pnpm lint`, `pnpm typecheck`, `pnpm test` pass; `/simplify` and `/code-review medium` run before the PR.
- One screenshot per case above, sent to the owner together, so the owner reviews once.

## Not in this task

- When the banner shows (`packages/api-client/connection.ts`) and its words.
- Where it doesn't show, as today: sign-in, the shut-out and update screens, the photo preview, behind an open sheet. Toasts are at the top and never meet it.
- An animation when it appears or goes: none, as today.
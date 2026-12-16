# Task 113 — Chat on a phone: testing with the owner

**Status: 2026-12-16: tried on iPhone except 13 (needs a second person); problems written under each item. Updated after every item.**

## The goal

Most of chat is built. Try it as an installed app on a phone, for what only a real phone shows: the keyboard going up and down, the screen's height with it, going in and out of screens, sheets opening and closing, the scroll keeping its place. Find what jumps, flickers, closes by itself or feels off, and hone it down. Notifications come later, in their own round.

## How

- **Where:** the iPhone 17e simulator, with staging's Tea-Office (`tea-office-staging.lykostech.app`) added to the Home Screen as **Tea-Office Dev**, so it runs full screen like the real app. The simulator's on-screen keyboard is on (not the Mac's keyboard), so it opens and closes as on a phone.
- **One item at a time:** Claude tries it on the simulator and shows a screenshot of anything odd; the owner tries it too and says OK or what is wrong. This file is updated after every item.
- **Status per item:** **to try**, **problem** (what was seen, written below the item), **OK**.
- **Problems** become rows in the Notion card "[Feedback] RFC: Owner feedback 2026-12-15, round 3", so fixes are planned in one place; a fix gets its own task file.
- Later: the same check on an Android emulator set like the Galaxy M11 (see the Notion RFC "Phone test lab").

## The items

### The keyboard

1. **Open a chat, tap the message box:** the keyboard comes up, the box sits right on it, the last message stays in view; nothing jumps or flashes.
   - **Status: OK** (2026-12-16, Claude on the simulator)
   - The box sits on the keyboard and the last message stays in view, every time. Above the keyboard iOS adds its own form bar (˄ ˅ ✓), which a web app gets in Safari; Slack, being native, has none.
2. **Close the keyboard** (tap the messages, scroll down, swipe it away): the box drops back to the bottom smoothly; no gap, no jump.
   - **Status: problem** (2026-12-16)
   - **A tap on a message opens its thread** instead of only putting the keyboard away. A tap on empty space between messages does put it away. Slack and WhatsApp: with the keyboard up, the first tap only closes it.
   - **Scrolling the messages does not put the keyboard away** (it stays up while scrolling up). In Slack and WhatsApp, dragging the messages down takes the keyboard down.
   - The ✓ on iOS's bar closes it; the box drops to the bottom cleanly and the scroll place stays.
3. **Send with the keyboard up:** the message appears at the bottom, the keyboard stays up, typing can go on.
   - **Status: problem** (2026-12-16)
   - **Sending closes the keyboard**, every time (tried 3 times). The send button already stops the tap from taking focus (`onPointerDown` → `preventDefault` in `ChannelScreen.tsx`), but iOS still drops it: to look into (likely the box re-rendering, or iOS needing the touch itself stopped).
   - The message does appear at the bottom at once; trailing empty lines are dropped.
4. **A long message** (several lines): the box grows, the messages move up with it, and shrinks back after sending.
   - **Status: problem** (2026-12-16)
   - **The box grows over the last messages** instead of pushing them up: with 4 lines, the newest messages are hidden behind it. After sending it shrinks back and the list is right again.
5. **Leave a chat with the keyboard up** (Back): the keyboard goes down, the chat list has no gap or wrong height; come back and nothing is left over.
   - **Status: OK** (2026-12-16): the list comes back at full height, no gap.

### Emoji, mentions, the `:` list

6. **The emoji button:** the picker opens, picking one keeps the keyboard up and the cursor in place (Notion round 3, item 1).
   - **Status: OK, one note** (2026-12-16)
   - The picker opens as a sheet in place of the keyboard; picking puts the emoji in and the keyboard comes straight back, cursor after it. So the keyboard goes down and up once per pick: fine, but not Slack's (Slack's picker sits where the keyboard was, with no bounce).
   - **Owner: an emoji in the message box shows as the phone's own emoji, not the app's (Twemoji).** A plain text box can only draw the phone's font; showing Twemoji while typing needs a different kind of box (a rich text field), a bigger change. Sent messages do show Twemoji.
7. **The `:` list while typing:** it appears above the box, picking keeps the keyboard up.
   - **Status: problem** (2026-12-16)
   - On its own it works: `:smi` shows six emoji above the box, picking puts 😄 in and the keyboard stays up.
   - **After a mention it never shows:** "Hi @Zaki Abd :smi" gives no list. Anything up to 30 letters after an @ still counts as asking for a name (`asked` in `ChannelScreen.tsx`), and the emoji list hides while a name is asked. Not phone-only.
8. **The @ list:** picking a person keeps the keyboard up and the words typed (Notion backlog: "picking a mention closes the keyboard").
   - **Status: OK** (2026-12-16): "Hi @" shows Zaki Abd and @everyone above the box; picking writes "@Zaki Abd " in green, the keyboard stays up, "Hi" is kept. The backlog card's problem did not happen here.

### Reactions and the hold menu

9. **Hold a message:** the menu opens without the page jumping; with the keyboard up, it goes down first or the menu fits above it.
   - **Status: OK** (2026-12-16): with the keyboard up, holding a message puts the keyboard down and opens the menu (reactions, Reply / Forward / Copy, rows). A tap outside closes it; the keyboard stays down (as WhatsApp), the chat is at the bottom.
10. **React:** the emoji show straight away (Notion round 3, item 2); the reaction appears on the message without the list moving.
    - **Status: problem** (2026-12-16)
    - Hold, then ❤️: the reaction shows at once. But at the bottom of the chat, the new row pushed the last line ("I") under the box: the list did not stay at the bottom.
    - ☺+ beside a reaction opens six quick emoji and +; + opens the full picker (round 3 item 2, already written down).
    - **The picker's search hides behind the keyboard:** tap Search emoji and the keyboard covers the sheet below the search box; type "He" and the sheet gets shorter with fewer results and drops fully behind the keyboard, the search box too, so you type blind. Only after ✓ are the results seen. Picking one works and the chat stays at the bottom.

### Moving around

11. **Chat list to a chat and back, several times:** the same scroll place each time, no blank flash, no double animation.
    - **Status: problem, small** (2026-12-16)
    - Reopening a chat from the list opens it at the newest message, not where you were (as Slack; fine).
    - **Switching tabs (Chats → Home → Chats) puts the chat list back at the top.** On iPhone, a tab keeps its scroll; only tapping the tab you are already on goes to the top.
    - **The floating day pill covers words:** at the top of a scrolled chat it sits over the first message's name and time ("Yesterday" over "@Zaki Abd … butt", "18 Nov" over a line), and in a short thread it shows even when nothing is scrolled ("Today" over "Goody Danny"). WhatsApp's pill also floats over content, but hides when the list is still and is not shown when everything fits.
12. **Open a thread, reply with the keyboard up, go back:** the chat is where it was.
    - **Status: OK** (2026-12-16): back from a thread lands exactly where you were, scrolled up or at the bottom; a new reply shows "1 reply" under the message at once. Sending in the thread also closes the keyboard (item 3). After a fast scroll, the first tap on Back only stops the scroll (iOS does this everywhere).
13. **A message arrives while reading older ones:** the list does not jump; while at the bottom, it shows the new one.
    - **Status: to try, needs a second person** sending into VIP while the simulator reads.
14. **Sheets** (channel info, search, share, photo): open and close with and without the keyboard up; nothing stays stuck or half-height.
    - **Status: OK, three small notes** (2026-12-16)
    - ⋯ with the keyboard up: Info opens as a page, keyboard down; back returns to the chat at the bottom. Photos load as grey boxes first, then fill in.
    - **Photo viewer:** the strip above it (clock, battery) stays light over a black viewer; swiping down does nothing (the X works; photo apps also close on a swipe down).
    - **Search** opens with no keyboard: one more tap on the box to type (a web app cannot open the keyboard by itself on a new screen). Results show as you type; tapping an old one jumps to it, with the ↓ button to come back.

### Photos

15. **Send a photo:** the picker, the preview and the sending state, with the keyboard up before and after.
    - **Status: OK, one note** (2026-12-16)
    - **+ → Gallery asks twice on iPhone:** our Add sheet (Camera / Gallery), then iPhone's own menu (Photo Library / Take Photo / Choose Files). Android goes straight to the gallery.
    - The picker took about 3 seconds to show in the simulator. The photo shows above the box with an X; sending while scrolled up goes to the bottom, the photo shows at once with a clock, the clock goes, nothing jumps.

## Also tried (2026-12-16)

- **Edit a message:** the box fills with the words and the keyboard comes up at once; saving shows "(edited)" and closes the keyboard (as item 3). The message being edited can be far up, out of sight.
- **Leave the app and come back** (Home, then the icon): the draft, the keyboard and the place are kept.
- **A draft survives leaving the chat:** "Hi" was still in the box after going to the list and back. The chat list does not show it (WhatsApp shows "Draft: …").
- **Back after a search jump goes in circles:** chat → Search → tap a result opens the chat again; Back then goes to Search (keyboard up), Back again to the chat, a third Back to the list.
- Seen once, unclear: Laladon STG's unread 1 went away without opening it (maybe read on another device).

## Notes on testing

- The simulator's "type text" tool does not reach the message box reliably (letters went missing); tapping the on-screen keys does. So typing is tested key by key, as a person would.

## Done when

Every item is OK, or its problem is written down and moved to Notion with a task to fix it.

## Not in this task

- Notifications (push), in a later round.
- Fixes themselves: each gets its own task file.

# Task 114 — Chat on a phone: the fixes

**Status: on staging 2026-12-16 (PRs #258, #260). Walked in the iPhone simulator on staging's app, the owner typing from a second phone: all pass. Android not tried yet.**

## The goal

Fix what trying chat on the iPhone found (task 113), high first. RFC: [Owner feedback 2026-12-15, round 3](https://app.notion.com/p/43795a71540581f7a556da2a3e2fbbe4), items 3–13. The skipped ones (113's photo viewer, search's extra tap, Draft in the list, Twemoji in the box) are not here.

## The plan

Each step is tried in the iPhone 17e simulator on a local build before the next (`pnpm backoffice`, on 5173), then on an Android emulator once at the end.

### High

1. **Sending keeps the keyboard up** (item 3), in a chat, a thread and after an edit.
    - First find what takes the focus: Safari's Web Inspector on the simulator, a `blur` listener on the box logging the stack. The send button's `onPointerDown` preventDefault is already there (`ChannelScreen.tsx`, the Composer's buttons), so something after the tap does it: the button turning `disabled` mid-click, the list moving, or iOS ignoring the pointer event.
    - Fix that cause. If it is iOS itself, the Composer notes on pointer down whether the box had focus and `submit` focuses it again in the same click (allowed: it is the person's tap).
2. **The `:` list after a mention** (item 4). `asked` (`ChannelScreen.tsx`) treats anything up to 30 letters after an @ as a name being asked for, so the emoji list hides. It stops being asked once the text after the @ starts with a member's full name and a space (a picked mention). Bug on every phone; a unit test for the two cases.
3. **Emoji search above the keyboard** (item 5). The sheets (`packages/ui/layout/Drawer.tsx`) are fixed to the bottom of the screen, outside the frame that shrinks with the keyboard (`packages/shell/frame/screen/keyboard.ts`), so on an iPhone before Safari 27.3 the keyboard covers them.
    - While a field inside a sheet has focus, the sheet sits on the keyboard: its bottom is the keyboard's height and its height at most what is left, from the same measure keyboard.ts already makes (a CSS variable beside `--keyboard-fit`).
    - The picker (`emoji/PickerView.tsx`) keeps its height while results change, so a short result list does not shrink the sheet.
    - Every sheet with a field gets this (search in a sheet, a name to type), not only the picker.

### Medium

4. **A tap on the messages only puts the keyboard away** (item 6). The row's `onClick` checks `document.activeElement`, but iOS has already moved focus off the box by the click. The screen notes on pointer down whether the box had focus; the row's tap then only puts the keyboard away. The next tap opens the thread.
5. **Back after a search result** (item 7). A result opens the chat with `replace` (`ChannelSearch.tsx`), so Back from the chat goes to the chat list, not to search and the chat again.
6. **A growing box keeps the newest message in view** (item 8). `useChannelScroll` (`scroll.ts`) keeps the bottom only when the list's own size changes. It also watches the messages and the box: at the bottom, it stays at the bottom when either grows.

### Low

7. **A reaction at the bottom** (item 9): step 6's rule covers it, a message growing is the messages growing.
8. **Each tab keeps its scroll** (item 10). The router keys scroll by history entry (`session/app.tsx`), and a tab tap is a new entry, so a tab opens at the top. Tab screens are keyed by their path instead (`getScrollRestorationKey`), so coming back to a tab finds it where it was. A tap on the tab you are already on still goes to the top.
9. **One photo menu on iPhone** (item 11). On iPhone, + opens the gallery input straight away: iPhone's own menu already offers Photo Library, Take Photo and Files. Android keeps our Camera / Gallery sheet.
10. **The date pill only for the person's scroll** (item 12). `FloatingDay` shows on every scroll, the app's own too (opening a chat, sending, the keyboard), so it sits over names with nothing scrolled. It shows only after a touch or wheel on the messages.
11. **Dragging the messages puts the keyboard away** (item 13), as WhatsApp: a drag down on the messages of more than a few pixels blurs the box.

### Last

12. **What's new** (backoffice, chat): "Sending a message keeps the keyboard open." / "The emoji search is no longer hidden by the keyboard." / "Type : after a mention to find an emoji." Indonesian the same, as people say it.
13. Walk task 113's items 1–15 again on the simulator and write each result there.

## Results (iPhone 17e simulator, staging's Tea-Office, 2026-12-16)

| Step | Result |
| --- | --- |
| 1 Send keeps the keyboard | Pass: sent, keyboard stayed up, the new message above the box |
| 2 `:` after a mention | Pass: "@Zaki Abd :sm" shows the emoji list |
| 3 Sheets on the keyboard | Pass: the picker's search sits on the keyboard; with "Cat" its height stays the same; picking puts the emoji in the box and the keyboard comes back |
| 4 Tap only puts the keyboard away | Pass: no thread opened |
| 5 Back after a search result | Pass: the result opens the chat at the message; one Back reaches the list; opening the chat again starts at the newest |
| 6, 7 Bottom kept | Pass: a reaction on the last message stays in view |
| 8 Tab scroll | **Fail**: Chats came back near the top, Home with a scroll it never had. The router set the place before the list rendered, so the short page cut it. Fixed with the shell's own memory per tab, set again each frame until the page is tall enough (`frame/tabScroll.ts`). After #260: **pass**, Chats → Home → Chats comes back where it was, Home at its top; a tap on the tab you are on goes to the top |
| 9 One photo menu | Pass: only iPhone's menu (Photo Library, Take Photo, Choose Files) |
| 10 Date pill | Pass: none on opening or sending; shows while dragging |
| 11 Drag puts the keyboard away | Pass |

Seen in passing, not changed: "Zaki is typing…" sits over the last line of the newest message (by design, task 101: the messages never move for it).

## Owner's feedback on staging (2026-12-16)

- **The emoji sheet is grey**, its search box white, so the box stands out on an all-white chat.
- **"Budi is typing…" over the box is grey.**
- **The chat list says who is typing** ("Zaki is typing…"), not only "typing…": the channel's people are fetched only while someone types in it.
- After #260: the emoji sheet is grey with a white search box (seen). With the owner typing from a second phone: the grey "Zaki is typing…" line sits in its own room, the reaction under the last message fully in sight; the chat list says "Zaki is typing…". Seen in passing: "Slow connection" stayed on through it (the simulator's network, or worth a look).
- **As Slack, the typing line covers nothing:** while someone types, the messages leave a line of room under the newest one (`TypingRoom`), and a reader at the bottom stays at the bottom.

## Done when

- In the iPhone simulator: three messages sent in a row without the keyboard going down; typing "Hi @Zaki Abd :smi" shows the emoji list; the picker's search and its results stay in sight while typing; a tap on a message with the keyboard up only puts it away.
- From a search result, one Back reaches the chat list.
- With a five-line message being typed, or a reaction added at the bottom, the newest message stays in view.
- Chats → Home → Chats keeps the list where it was.
- On Android (emulator): the same, and the photo + still shows Camera / Gallery.
- `pnpm lint`, `pnpm typecheck`, `pnpm test` pass; the first screen is no bigger (`pnpm bundle-size`).

## Not in this task

- Task 113 item 13 (a message arriving while reading older ones): needs a second person; tried when someone can send.
- RFC round 3 items 1 and 2 (the emoji button's down-and-up, reacting opening the emoji at once): their own decision first.
- The skipped ones listed above.

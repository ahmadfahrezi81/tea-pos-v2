# Task 079 — Chat v2.1: the Slack look

**Status: paused 2026-11-29, picked up next weekend. Done and released in 2026.11.22: steps 2b and 3 (#185, #187), with the fixes from trying it on staging (#189); steps 1 and 2 in 2026.11.21 (#183). Not done: step 4's files (non-photo files as a row), step 4b (the release message after the apps are live, with Update), step 5 (weather and what chat says, ASCII first). See "Where it stands" below.**

## The goal

[[Feedback] RFC: Chat v2.1, the Slack look](https://app.notion.com/p/42395a71540581bdb40bf22d71d55adc): chat looks and works like Slack's phone app. One PR per group, each released when ready.

## The plan, in order

1. **Fixes: the payslip's receipt, two lines, the store icon** (RFC items 8, 4).
   - The Chats list's message shows one line: `ListRow`'s title is `truncate` (one line), so `line-clamp-2` inside it never wraps. The message line opts out.
   - The store icon (as in group 2) on the list and the top bar.
   - **The app badge stays right across devices** (owner, 2026-11-29; RFC item 14). Today each app sets its icon's number only while open, and a push leaves it alone, so another device (an iPad, the other app) keeps an old number. Silent background updates are not allowed for web apps (iPhone and Chrome make every push show), so:
     - A: every push carries the person's unread total, and the service worker sets the badge from it, even with the app closed;
     - C: opening the app on any device sets the badge from the server and closes its lock-screen notifications for chats with nothing unread.
     - Left out for now: closing another device's old notifications as a push arrives (would need the read chats in every push).
   - **Held messages refresh** (found checking the receipt, 2026-11-29): a chat keeps what it read and asks only for newer messages; "read again after an hour" counted from the last fetch, so a busy chat never refreshed: old cards kept old data, and photo addresses (6 hours) expired. Now it counts from the last full read (`Thread.fetchedAt`). Likely the "photos misbehave" of RFC item 9 too.
   - The receipt (RFC item 8). The receipt lives in a private bucket (`payroll-proofs`); the payslip screen signs it, the chat's payslip screen shows the raw address, so the image is blocked. Sign it the same way (`resolveLinks` gets the file storage). Small, first.
2. **The Slack row** (items 1, 4, 11, 12), drawn and agreed 2026-11-29; the foundation the rest sits on.
   - No bubbles: photo, **name** and time on one line, the text under it, full width. The same person within a few minutes joins under one header. Replaces 2026.11.19's one large bubble.
   - A shared screen (and System's) is a full-width card under the text, as Jira's in Slack (owner, with screenshots): a plain card with a light border, no coloured edge, and its Open button below it on its own.
   - Store chats show the shop icon the Store tab uses (stores have no picture of their own), not #, on the list and in the chat's top bar.
   - Photos are attachments under the text, as Slack: one full width up to a set height; two or more under "2 attachments", side by side in a row that scrolls.
   - A thread under its message: the repliers' faces, "3 replies · last 09:40", tap to open.
   - My own name in a message has a yellow background; the row a light yellow tint.
   - Message text the size Slack and WhatsApp use (measured on the same phone first).
2b. **Polish after trying 2026.11.21's build** (owner, 2026-11-29; RFC item 16), before threads:
   - **White, on chats only:** the chat screen's page and its top bar are white (the owner first kept the grey; now white). Other screens keep theirs.
   - **The message box: a grey border along its rounded top only,** full width, as Slack's (owner: not a box inset with a border all round).
   - **One header on every card, in every kind** (as Jira's card in Slack): an icon, a title and one line under it, and a **⋮** at its top right that opens a bottom sheet with more details and **Refresh**. A day, a pay period, a payslip, a release, the weather: all the same, so every app's and System's cards look alike. Drawn in ASCII before it is built.
   - **No emoji in what System says** (📊 🌧 ☀️ 💰 💼 🎉): the card's icon says what it is. In Go's text (pushes) and the phone's.
   - **Photos:** one photo alone, several sent at once under "2 attachments" (as Slack: photos sent one by one are separate messages). Built in step 2; checked on the phone after 2026.11.21.
3. **Threads and the hold sheet, together** (items 3, 6, 2, 10): the sheet's Reply opens a thread, so they ship as one.
   - **The hold sheet, as Slack's**, drawn and agreed 2026-11-29:
     - The six reactions in a row at the top; three big tiles: **Reply** (opens the thread), **Copy**, **Seen by**; then **Edit message** (one's own), and **Delete message** in red (one's own, or a chat admin).
     - **Reply only** (owner: "simple"): today's quote-reply in the chat is dropped; old quoted messages still show their quote.
     - System's messages get the same sheet: reactions, Reply, Copy, Seen by; no Edit or Delete.
     - Buttons in messages look like buttons.
   - **Threads:** Reply on any message, System's too, opens its thread; the message shows the repliers' faces and "3 replies · last 09:40". Agreed (owner, 2026-11-29):
     - A thread reply stays in the thread; it does not show in the chat (Slack's "also send to channel" can come later).
     - Only the thread's people are notified: who wrote the message, and who replied.
     - Thread replies do not add to the chat's unread number; they show in Activity.
4. **Photos and files** (item 7): photos inline, full width up to a set height, several in a grid, tap for full screen; files as a row with name and size. Item 9 turned out to be the receipt that does not load (owner, 2026-11-29): fixed in step 1.
4b. **The release message after the apps are live, with an update button** (owner, release 2026.11.21; RFC item 15), agreed 2026-11-29. Today the worker posts "What's new in …" as it starts, and a deploy starts the worker before the apps (`deploy.yml`: API, then the apps), so the message comes about a minute before the new build can be loaded. Decided:
   - The worker posts it only once the apps serve the new version: it reads each app's `version.json` (static, never cached) until it shows the release, then posts. No new link between the deploy and the worker.
   - The message gets two buttons: **Open What's new** and **Update the app**, which loads the new build at once (the shell's update, as the header's update does).
5. **What chat says by itself, and weather** (items 13, 5), last. The owner's direction (2026-11-29), drawn in ASCII before it is built:
   - **One weather message per store per day that updates itself**, as Jira's messages in Slack change when the issue does; each change also goes into that message's thread. So weather stops taking the chat's height.
   - **Rain at 90%** (not 20%); while it keeps raining, keep posting in the thread; and say ahead of time when it is about to stop.
   - Then the other kinds (day summary, payout paid, pay total, release): keep, quiet (no push) or drop.

## Where it stands (2026-11-29)

Done:
- Step 1: the receipt, two lines, the store icon, the app badge (A and C), held messages refresh.
- Step 2: the Slack row, cards as Jira's, photos as attachments, mentions in yellow.
- Step 2b: white chat page and top bar, the box's top border, one card header with ⋮, no emoji.
- Step 3: threads (the `in_thread` migration; replies stay in the thread, only its people are notified, they count in Activity, not the chat's unread), a tap on a message opens its thread, the thread screen as Slack's, the replies line under messages, the hold sheet as Slack's, quote-reply dropped, Activity and pushes open the thread.
- Found on the way: going back from a chat starts the screen at the top (the iPhone showed black). To check on the owner's iPhone after 2026.11.22.
- Fixes after trying it on staging (#189): a thread's first reply shows its name and photo; back from a thread lands at the chat's newest; deleting a reply updates its thread's count; a deleted thread message takes no more replies.

Not done, next weekend:
- Step 4: files that are not photos, as a row with name and size (not designed yet).
- Step 4b: the release message once each app's `version.json` shows the release, with Open What's new and Update the app.
- Step 5: one weather message per store per day that updates itself, changes in its thread; rain at 90%; a warning before it stops. Then the other kinds (keep, quiet or drop). Drawn in ASCII first.

## Done when

- Each group above is released, or moved to a later step with the owner's OK.

## Not in this task

Requests approved in chat (its own RFC; uses group 3's buttons); Step 71 (the sellers' move).

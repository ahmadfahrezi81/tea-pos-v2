# Task 085 — Week 49: testing with the owner

**Status: the list grows as week 49's work is built (task 084). At the end, the owner and Claude go through it one by one: Claude opens each screen in the local app, the owner gives feedback.**

## How

- Local app on staging (`pnpm backoffice`, `pnpm seller`), production's data read only where a thing only shows there (`pnpm backoffice:prod`).
- One item at a time: Claude navigates to it and says what to look at; the owner's feedback is written under the item, fixed, and checked again.

## The changes to try

### Chat (task 083)
1. **Back from a thread lands where you were** — General, scroll up far, open a thread, go back.
2. **Safari's blank after a jump** — same steps, on the iPhone.
3. **Sharper photo previews** — send a new photo in a chat; compare with an old one.
4. **A past weather day's recap** — a store chat: yesterday's card says "The day is over" and when it rained; today's shows the hours.

### The release message (task 084, item 2)
5. **Posted only once both apps serve the release** — seen on the next production release: the message comes after the apps update, not before.
6. **Update the app** — General, the newest What's new card: the second button; gone on cards of releases this phone already has.

### The repo (task 084, item 4)
7. **README** — on GitHub, the repo's front page.

### Store delete (task 084, item 3)
8. **Delete store** — Store settings, a store, Delete store at the bottom: the red confirmation; once deleted, gone from the pickers, the Store tab and chat's list; in v1, shown as inactive. Try it on a demo store on staging.

### Still to build (task 084)
9. **More, cleaner, both apps, and Flags** (item 5).
10. **Payouts as one message, a payslip card per line, the receipt as an attachment** (item 6).
11. **Help centre** (item 7).

## Feedback

Written here as it comes.

- **6, Update the app (2026-12-04):** red, as More's Update now, with its download icon. Done.
- **6, Update the app (2026-12-04):** only on the message of the release the server has now, and only while this phone has not updated or downloaded it. Done. Locally the button never shows (the local app has no release number): seen on staging or production.
- **3, photo previews (2026-12-04):** old photos stay as they are (their 240 px previews, light); the owner can clear a chat any time, nobody uses it yet. New photos: 720 px previews.

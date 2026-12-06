# Task 085 — Week 49: testing with the owner

**Status: 2026-12-04: 1, 3, 4, 6, 7, 8 OK. 2026-12-06: the weekend's build gone through on the local app on staging's code, the backoffice first, then the seller: 9, 11, 12, 13, 14, 15, 16 OK after fixes (PR feat/weekend-feedback); 10 on production; 17 (Forward) and 18 to see on staging; 2 (iPhone) and 5 (the release) still to see. Updated after every item.**


## How

- Local app on staging (`pnpm backoffice`, `pnpm seller`), production's data read only where a thing only shows there (`pnpm backoffice:prod`).
- One item at a time: Claude opens the screen and says what to look at; the owner's feedback goes under the item, is fixed, and the item's status says where it stands.
- Status per item: **to try**, **feedback** (being fixed), **OK** (the owner is happy), **on staging** (only seen there or on a phone).

## The changes

### Chat (task 083)

1. **Back from a thread lands where you were** — General, scroll up far, open a thread, go back.
   - **Status: OK** (2026-12-04).
2. **Safari's blank after a jump** — the same steps, on the iPhone.
   - **Status: on staging** (the owner's iPhone, after the merge).
3. **Sharper photo previews** — send a new photo in a chat; compare with an old one.
   - **Status: OK** (2026-12-04).
   - Feedback: the old photos still looked blurry (their previews are 240 px). Tried swapping in the full photo for them; the owner chose to keep them as they are, light: nobody uses chat yet and a chat can be cleared. New photos get 720 px previews.
4. **A past weather day's recap** — a store chat: yesterday's card says "The day is over" and when it rained; today's shows the hours.
   - **Status: feedback, fixed** (2026-12-04), to see on staging tonight:
     - the card shows the 3 hours before now too, dimmed, then Now, then 3 after (it showed only now and after);
     - a finished day: a **Done** badge on the card, its rain under the title ("Rained 13:00–19:00", "No rain this day"), no hours; cards from before say "The day is over" (they said "Its rain was not kept", which read oddly).

### The release message (task 084, item 2)

5. **Posted only once both apps serve the release** — on the next production release, the message comes after the apps update, not before.
   - **Status: on staging** (seen on the release).
6. **Update the app** — the What's new message's second button.
   - **Status: OK** (2026-12-04), after two changes:
     - red, as More's Update now, with its download icon;
     - only on the message of the release the server has now, and only while this phone has not updated or downloaded it (it showed on every What's new card). Locally it never shows (the local app has no release number): seen on staging or production.

### The repo (task 084, item 4)

7. **README** — on GitHub, the repo's front page (after the push), or `README.md` here.
   - **Status: OK** (2026-12-04): simple, as the owner wants. Checked for anything secret (the repo is public): no keys, tokens, passwords or private addresses; only tool names, the public app addresses, and a laptop-only test database URL that CLAUDE.md shows too.

### Store delete (task 084, item 3)

8. **Delete store** — Store settings, a store, Delete store at the bottom: the red confirmation; once deleted, gone from the pickers, the Store tab and chat's list; in v1, shown as inactive. Tried on a local copy of staging with the migration applied (`scripts/local-db.sh backoffice`, launch entry `backoffice-localdb`): staging itself lacks `stores.deleted_at` until the merge, and the local app on staging's database fails on /me with this branch's Go.
   - **Status: OK** (2026-12-04), after:
     - the Delete button under the form, with Save below it, looked messy: Delete moved into the header's ⋯ menu (as chat's), the page keeps only the form and Save;
     - latitude and longitude moved under the address (they were under the status).

### Still to build (task 084)

9. **More, cleaner, both apps, and Flags** (item 5).
   - **Status: built** (2026-12-05), to see on the PR preview: one More in `packages/shell` with You, App, Owner. Seller: Work Days, You (My Pay, My Claims, My Stores), App, Owner → **Flags** (a page; "Look past the POS gate" is its first switch). Backoffice: App only: Settings (was Advanced, admins; now at `/settings`), Patch Notes, App info; the Weather row and its sheet are gone (rain comes through chat). The Help row comes with the Help centre (item 11).
   - **Backoffice: OK** (2026-12-06): App reads Help, Settings, Patch Notes, App info; no Weather, no dot. No Flags in the backoffice (expected: Flags is the seller's Owner group). **Seller: OK** (2026-12-06): Work Days, You (My Pay, My Claims, My Stores), App (Help, Patch Notes, App info); Flags not seen (signed in as a seller, not the owner).
10. **Payouts as one message, a payslip card per line, the receipt as an attachment** (item 6).
   - **Status: built** (2026-12-05), to see on staging: in VIP, paying someone is a line in the pay period's thread (with their payslip card), not a new message; the period's message is posted then if the morning's has not come yet; "Everyone is paid" ends the thread once nobody is left. The payslip card is one row (Orders, Cups, Total pay), its receipt under the card as a photo. The person's own Notifications message is unchanged. Thread lines of one change keep their order (stamped by the clock).
   - **Status: on production** (2026-12-06): staging had only one unpaid week (21–27 Sep); the owner chose to see it on the first real payout after the release.
11. **Help centre** (item 7).
   - **Status: built** (2026-12-05), to see on staging: More → App → **Help** in both apps: a search (titles and every point), the pages under their area. Backoffice: How stores work, How pay works, How access works (moved in; their ⓘ rows open them at `/help/store`, `/help/pay`, `/help/access`) and a new How chat works; the seller app: How chat works, in English and Indonesian. One shared Help (`@tea-pos/shell/Help`); a page is a line in each app's `src/help.ts`.
   - **Feedback, fixed** (2026-12-06): Help lives only in More now: the How stores / pay / access works rows at the bottom of the Store, Pay and People tabs are gone. The centre lists every topic as a row under its area (Stores · 4, Pay · 4, People · 7, Chats · 6), no See all; a row opens that topic alone (`/help/<area>/<topic>`); search shows the matching topics. Headings reworded to read on their own ("Picking dates", "Paying someone", "Turning someone off"), English and Indonesian.
   - **Status: OK** (2026-12-06, backoffice).

### UI feedback (2026-12-04, to build tomorrow)

12. **Settings lists like People** — Store settings first, then every settings list (pay settings, claim types, ...): a search box and a filter on top; each row taller, read top to bottom like People's (name, then its badges, then the details line), the chevron on the right at the top instead of the status badge there. Both apps.
    - **Status: built** (2026-12-05): one search box and filter for settings lists (`@tea-pos/shell/ListFilter`, kept in the address as People's). Store settings: filter by status; rows read name, status badge, hours, address; the chevron top right. Commission and claim types: filter On / Off; rows read name, badges (On/Off, how often, Auto), then the rate or amount; the whole row opens Edit for admins (the TRUE/FALSE text and the pencil are gone). To see on staging.
    - Store settings: **feedback, fixed** (2026-12-06): hours and address on one line with a dot between ("08:00 – 22:00 · Jalan Cirata No.1"), as the pay lists' rows; otherwise good.
    - Commission and claim types: **feedback, fixed** (2026-12-06): the rate and the code on one line with a dot ("Rp 650 / cup · SELLER_650"); the badge and the filter say Enabled / Disabled (Aktif / Nonaktif), not On / Off.
    - **Status: OK** (2026-12-06, backoffice).
13. **No dot for Patch Notes** — drop the dot on More's Patch Notes row and on the More tab: it looks ugly and pushes the label off centre, and General already posts every release, so nothing needs marking as unread. Both apps.
    - **Status: OK** (2026-12-06, backoffice): no dot on the More tab or Patch Notes. Built 2026-12-05: the dot, the "More •" label and what remembered the last release seen are gone.
14. **The sales card's spacing and font** — the card with Orders, Cups, Total Sales and the hourly chart (both apps): the card's padding around the three tiles and the chart is bigger than the gap between the tiles; make it the same as that gap. The tiles' text (the labels Orders, Cups, Total Sales and their numbers) is too small next to the day summary card below it (Opening Balance, Total Sales, ...): make it bigger, at least that size, so it stands out (owner, 2026-12-04).
    - **Status: built** (2026-12-05): one shared card (`@tea-pos/shell/SalesCard`) for the four that were copies (seller Orders and Analytics, backoffice Orders and Analytics); its padding is the tiles' gap (6 px); labels 14 px, numbers 20 px extra bold (the day summary's are 12 and 18). To see on the PR preview.
    - **Status: OK** (2026-12-06, both apps; seen with zeros: staging had no sales those days).
15. **Seller's My Pay touched up** — with More's cleanup (item 9), one of the last this weekend: My Pay's week card (the tiles) and inside a week (the day picker, Daily Breakdown) made closer to the backoffice's pay screens. My Claims and My Stores are fine.
    - **Status: built** (2026-12-05): a week card now reads as the backoffice's person card (the week, its status and approved count, the total top right, then Cups, Commission, Claims tiles); inside a week, the seller sees the same payslip as the backoffice (`@tea-pos/shell/PayslipView`, read only: no approve buttons), so the two copies became one. To see on staging.
    - **Feedback, fixed** (2026-12-06): the dates sat in the badges' row and pushed the total down, so Total and its amount floated. Now the week on its own line, then a grid: the badges with Total, the dates with the amount. Rows on one text baseline, 2 px apart (the gap looked off). Inside a week, the payslip's top card padding 12 px (was 16), as the week cards; the backoffice's payslip shares it.
    - **Status: OK** (2026-12-06).
16. **A chat's details: Photos, Shared and Members as sub-pages** (WhatsApp style) — the details page shows each only as a short preview that takes little height (a row of a few photos, the first one or two shared, the first members), each with See all that opens its own sub-page with everything. Now the page lists them in full and runs long.
    - **Status: built** (2026-12-05): the info page shows 4 photos, 2 shared and 3 members, each section with its count; See all opens its own page (`/chats/<id>/info/photos`, `shared`, `members`; Members with its search). To see on staging.
    - **Feedback, fixed** (2026-12-06): Photos and Shared sat loose on the page; Photos now sit in a white card with the tiles' padding (6 px); Shared is one white list card with a line between rows, as Members (cards inside a card looked bad, with too much space on top and too little between).
    - **Status: OK** (2026-12-06, backoffice). See all shows past 4 photos, 2 shared, 3 members.

### Forward (task 089)

17. **Forward a message** — hold a message, Forward, pick a chat, a note; the card of the original in that chat opens it; the Chats list says "Forwarded".
    - **Feedback, fixed** (2026-12-06): the held message's menu had four tiles (Reply, Copy, Forward, Seen by); now three, as Slack: Reply, Forward, Copy. Seen by moved to the rows under them, above Edit and Delete. The rule for every menu: three tiles at most, the rest as rows (`MAX_TILES`).

### UI feedback (2026-12-06)

18. **The connection banner down to the screen's edge** — with gesture navigation, the strip under the "No connection" / "Slow connection" / "Back online" banner stayed white; now the banner takes that safe area, so its colour runs to the bottom edge. Both apps.
    - **Status: built** (2026-12-06), checked with `?preview=offline` (the footer's own bottom padding drops while the banner shows); to see on a phone.

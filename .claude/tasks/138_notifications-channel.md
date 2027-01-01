# Task 138 — Notifications, a channel you only read, and Developer moves into it

**Status: merged into staging 2026-12-23 (#298). Still to see on staging.**

**Renamed Inbox (Indonesian too), with a tray icon (the owner, 2026-12-23):** Notifications was too close to Activity, which has the bell, and to the phone's own notifications. Below, Notifications means Inbox.

Built a little differently: the move of the old messages (items 6 and 7) is one worker job, `move_developer`, on every start and each morning, instead of a migration and a job doing the same. The read mark goes just before the oldest message still unread in either channel. Remove the job once production has run it.

## The goal

Everyone sees a Notifications channel in Channels, view only, with what the app tells them alone. Today that is one thing: "Your pay for … was paid". The owner, 2026-12-22: "i rather build a notification channel as well, but view only".

The channel already exists for each person (kind `personal`) and nobody can post in it. The Channels list leaves it out, so its messages show only in Activity: on production 9 of the 10 are unread, and each adds to the count on the Chats tab with no channel to find it in.

The Developer channel goes away: its cards are posted to the owner's own Notifications, which only the owner can read (the owner, 2026-12-22). This replaces item 1 of [RFC: Developer chat](https://app.notion.com/p/43995a715405814c9360fd585e2662ac); the cards themselves do not change.

## Sketches

```txt
Channels, for someone who was paid     Notifications, view only
┌──────────────────────────────────┐   ┌──────────────────────────────────┐
│ Personal                         │   │ ‹ [bell] Notifications           │
│ [bell] Notifications           1 │   │          Only you see this       │
├──────────────────────────────────┤   │──────────────────────────────────│
│ Channels                         │   │ [✳] System [BOT]  16:23          │
│ [⌂]  Store 1               14:30 │   │     Your pay for 14-20 Dec was   │
│      Weather today…            2 │   │     paid: Rp 850.000             │
│      from 15:00                  │   │     ┌──────────────────────────┐ │
│                                  │   │     │ Payslip                ›  │ │
└──────────────────────────────────┘   │     └──────────────────────────┘ │
                                       │──────────────────────────────────│
                                       │      Only the app posts here     │
                                       └──────────────────────────────────┘
```

## The plan

1. **In the list:** `ChatsScreen.tsx` stops leaving out `personal`. It sits in a section of its own above the shared channels, titled Personal (Pribadi), and shows only once it has a message, so nobody gets an empty channel or an empty section (the owner, 2026-12-23; item 4 of the RFC). The shared channels follow under Channels. The Assistant's row, and the section with it, come first (task 137); Notifications goes under it.
2. **Its row** is smaller than a channel's: the icon, the name and the unread count, without the last message or members. Inside, the top bar says "Only you see this", without search or ⋯, and tapping the name opens nothing (items 34 and 36).
3. **The payslip opens in the seller app.** Today a payout's link opens only in the backoffice. Go (`chat_links.go`) also opens it for the person it belongs to, never anyone else's, and in the seller app it goes to `/more/earnings/{payoutId}`, a screen that exists.
4. **No threads there:** a tap on a message opens nothing. The switch for every chat is its own task (items 23, 24 and 27 of [The Assistant in chat](https://app.notion.com/p/43e95a7154058176904cf9ee74c2adc1)).
5. **Developer's cards move.** `chatevent.Developer()` posts to the Notifications of the tenant's owner (`tenants.owner_id`), made first if missing. The cards, their job and their once-only keys stay as they are, so no card is posted twice.
6. **The old messages move too,** in a migration: the Developer channel's messages go to the owner's Notifications, with the last message and read mark kept right. Safe to run twice: a card already in Notifications (the same `event_key`) is not moved again, and the copy left behind is soft deleted. Nothing is hard deleted: the empty channel's row stays, archived.
7. **The kind `owner` leaves the code** once nothing posts there: the membership rules in `chat.sql` and `push.sql`, `EnsureChatChannels`, the contract, `labels.ts`, `ChannelInfo.tsx`, `readOnly` (`handler/chat.go`) and `channelNames` (`tools/post.go`). **One rule stays:** the old row is never returned to anyone, in the list, by its id, in Activity or in the unread count. Today `NOT IN ('personal', 'owner')` is what hides it from chat admins; without it they would see the empty channel, and the app has no icon for its kind. The API deploys after the migration, so between the two the old API may still make or post to a Developer channel: the migration comes in the same PR, and the move also runs for messages that arrive in between (a second run, when the worker starts after the deploy; only `release` runs at start today, so this adds a small job with `OnStart`).
8. **Nothing else changes:** Activity, the phone notification and the unread count work as now. Opening the channel marks it read.
9. **What's new,** one line in both languages: sellers will notice.
10. **Tests:** integration: the person's own payslip opens, someone else's does not; a Developer card reaches the owner's Notifications and nobody else's (an admin, a VIP, a seller), the moved messages are there after running the move twice, also with the same card posted again in between; a chat admin never gets the old channel.

## Done when

- On staging, mark a payout paid: the person sees Notifications under Personal, above the channels, with 1 unread, opens it, taps the payslip, and the count is gone.
- Someone never paid sees no Notifications and no Personal section.
- The owner's Notifications holds the Developer cards, old and new, with Let them in still working; there is no Developer channel.

## Not in this task

New kinds of notifications (a claim approved or rejected, a schedule change), DMs and announcements.

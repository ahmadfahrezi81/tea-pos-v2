# Task 139 — Phone notifications follow access

**Status: built 2026-12-23, in the same PR as 137 to 141. Still to try on staging with a real phone.**

Also: the person's page shows this to admins only (it says when they last opened the app), and only for someone with chat.

## The goal

A phone gets chat notifications only while its person may use that app and is signed in to it. The owner can see who has them on. Items 28 and 30 of [RFC: The Assistant in chat](https://app.notion.com/p/43e95a7154058176904cf9ee74c2adc1).

## What is wrong today (found 2026-12-22)

`ChatPushTargets` (`api/db/queries/push.sql`) checks that the person is still in the business and still has chat, never the app the phone signed up in. So:

- Someone whose backoffice access was removed is still sent chat notifications through the backoffice app.
- Signing out, or being signed out in UAC, does not stop them either. On a shared phone, the message can show on the lock screen.

Removing chat access, or the person from the business, does stop them.

## The plan

1. **Access:** `ChatPushTargets` also asks for access to the phone's app (`push_subscriptions.app`) in the chat's business, by the app's own rule (`auth.LevelIn`): the owner always, else a level row, else `users.role`, but only for someone whose levels were never set (`has_levels` in `me.sql`) and never for Tea-Center. So someone whose apps were all taken away gets nothing. Access given back works again by itself.
2. **Sign out:** a migration adds `push_subscriptions.session_id`, removed together with its session, so signing out, or being signed out of one phone or all of them in UAC, stops that phone. A session that ran out stays in the table, so both the push and People also check `expires_at`. The app already saves its sign-up on every start, which fills it in; until then a row without one needs any live session of that person in that app.
3. **One app per phone** stays: of two apps on one phone, the one used last is sent it, now only among those that still may.
4. **In People** (28), a person's page says it for each app they use: "On · seen 21 Dec" or "Off". Read only.
5. **Tests:** integration: app access removed, signed out, signed out by an admin, a session that ran out, access given back, both apps taken away but chat kept (quiet), the owner without a level row, someone with a chat level and only `users.role`.
6. **What's new,** one line in both languages: admins will notice People.

```txt
A person's page, in UAC
┌──────────────────────────────────┐
│ Notifications                    │
│ Seller         On · seen 21 Dec  │
│ Backoffice     Off               │
└──────────────────────────────────┘
```

## Owner's part

Done 2026-12-22, by hand in Supabase (production): the one sign-up left in an app its person can no longer open is removed.

## Done when

- On staging: remove someone's backoffice access, post in General, and their phone stays quiet; give it back and it rings.
- Sign out, post again: quiet.
- People shows on or off for each app.

## Not in this task

Asking people to turn them on, which is in [RFC: Notifications that always arrive](https://app.notion.com/p/43e95a715405810a819cde3011c3f318). Muting a chat, and a button for the owner to turn someone's notifications off: access and signing out do it.

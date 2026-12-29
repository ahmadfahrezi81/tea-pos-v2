# Task 144 — Turn a person's notifications off from the backoffice

**Status: merged 2026-12-24 (PR 300), tested and tried on a local copy of staging. Still to try on staging with a real phone.**

## The goal

An admin turns chat notifications off for one person, for each app. Today the person's page only shows whether they are on (task 139).

## Sketch

```txt
A person's page, in UAC
┌──────────────────────────────────┐
│ Notifications                    │
│ Tea-POS      seen 21 Dec   [ on] │
│ Tea-Office   not set up    [off] │
└──────────────────────────────────┘
```

## The plan

1. **A migration:** a table with one row per business, person and app that is turned off. No row means on, so nothing changes for anyone at first.
2. **`ChatPushTargets`** leaves out a phone whose app has such a row. Messages and unread counts stay as they are: only the ringing stops.
3. **A route** for admins only, saved like the person's other settings, and the switch on the person's page.
4. **It lasts:** signing out, a new phone or allowing notifications again does not turn it back on. Only an admin does.
5. **Tests:** off in one app and on in the other; signed in again; another business not touched; a guest is refused.
6. **What's new:** one line for the backoffice.

## Decided (the owner, 2026-12-24)

1. **A phone rings only when both are on:** the person's own phone and the backoffice's switch. Off on either side is off, messages about their own pay included. No exceptions.
2. **The person sees it:** their Notifications screen says a manager turned them off, or they will think the app is broken.

## Done when

- On staging, a message rings on a phone, the switch goes off, the next one does not, and the message is still there in Chats.

# Task 140 — Turned off or signed out leaves nothing on the phone

**Status: built 2026-12-23, in the same PR as 137 to 141. Signing out and Back checked in a browser; the swipe back and being turned off are still to try on staging with a real phone.**

## The goal

Turning someone inactive in UAC signs them out everywhere, and no way of going back (Android's Back, an iPhone's swipe, reopening the app, no internet) shows them the app again. Asked by the owner, 2026-12-22, who saw the screens after going back about two weeks earlier.

This replaces one choice of task 111 (2026-12-15): that someone turned off stays signed in.

## What happens today (read in the code 2026-12-22, not yet tried on a phone)

- **Turned off in UAC:** the server refuses them everything and the app shows "Your account is turned off", but their sessions stay.
- **Signed out from UAC, or a session that ran out:** the app goes to sign in with `location.assign("/login")` (`packages/api-client/index.ts`, `me.ts`), so Back returns to the screen before it, and nothing saved on the phone is removed. That is the difference with tapping Sign out, which clears it (`session.ts`).
- **So, going back or reopening:** the app draws the copy saved on the phone (up to a day old: the screens and the last data seen) until `/me` answers. With no internet nothing answers, and it stays.

## The plan

1. **Inactive ends every session** (`setUacPerson`): in the same save, when they are active in no other business, all their sessions go and their phones are told (`signed_out`). The sessions are deleted with the save's own queries, so both happen or neither does, and the memory of them is dropped after it (`ForgetUser`). Sign out everywhere does it outside the save (`Sessions.DeleteAll`), so that is not copied. v1's admin app can still turn someone off by its own route until it retires: that refuses them everything, as today, but ends no session. Use UAC. Signing in again shows "Your account is turned off", as now.
2. **One way out of the app,** for every cause (Sign out, signed out from UAC, a session that ran out, turned off): forget the saved copy, the saved person and the chat drafts, then go to sign in. Before that, look at what may still be waiting to send (chat's outbox, photos) and say in the PR what happens to it.
3. **Going back shows nothing:** `location.replace` instead of `assign`, and a page the phone wakes from memory (`pageshow`, `persisted`) with nobody signed in goes straight to sign in before it is seen.
4. **Turned off while the app was closed, then opened with no internet:** the phone cannot know yet, so it draws the saved copy, a day old at most, until it is online. Said here, not solved.
5. **Losing one app** (not inactive): the page that says so stays, and the saved copy goes too.
6. **CLAUDE.md:** its sentence from task 111, that someone turned off in UAC stays signed in, changes with it.
7. **Tests:** integration: turning someone off ends their sessions in every app; not when they are active in another business; turning them on lets them sign in. On the Android emulator and the iPhone simulator, on staging: turned off with the app open, then Back or swipe.

## Done when

- Turned off with the app open: the phone goes to sign in by itself, and Back or a swipe never shows a screen of the app, online or offline.
- The same after Sign out, and after Sign out from UAC.

## With task 139

Its notifications go with the session, so turning someone off stops those too.

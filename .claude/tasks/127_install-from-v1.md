# Task 127 — Install from inside the old app

**Status: done 2026-12-18 (PR #278, release 2026.12.16). Checked on the Android emulator against production: from the installed old app, the button opens the install card and Install works. A phone that opened the new app before may show its saved older copy (sign in) once; the second tap shows the card.**

## The goal

The old seller app (v1) now shows a block screen whose button opens Tea-Seller's `/install` (v1 task 072). Tested on the Android emulator with v1 installed as an app: Chrome keeps the link inside the old app, where `/install` thinks it is the installed Tea-Seller (`display-mode: standalone`) and sends the seller to sign in instead of showing the install card. RFC: Sunset v1, item 1.

## The plan

1. `apps/seller/src/routes/install.tsx`: a `from` search value; with `from=v1`, `/install` shows the card even when the page looks installed.
2. v1's button links to `/install?from=v1` (a v1 PR).
3. Test on the emulator, v1 installed as an app: the button shows the install card, and Install puts Tea-Seller on the phone.

## Done when

- From the installed v1 app on the emulator, the button lands on the install card, not sign-in, and installing works.

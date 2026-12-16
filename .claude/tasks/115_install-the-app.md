# Task 115 — Install the app in one tap

**Status: planned 2026-12-16, waiting on the owner's review.**

## The goal

A seller installs Tea-POS from one link, as easily as from the Play Store, and the owner shares that link from Tea-Office instead of setting up each phone. RFC: [Install the app in one tap](https://app.notion.com/p/43895a7154058149ad6dd5ffe04bec7a), items 1–8, 10, 12–15 as decided on 2026-12-16. It comes before v1's block screen (item 16, the v1 repo, later), which sends every v1 seller here.

## The plan

### The install (shared shell, switched on for Tea-POS)

1. **Catch Chrome's offer early.** `packages/shell/lib/install.ts`: listens for `beforeinstallprompt` and `appinstalled` from the first line `startApp` runs (Chrome fires it once, often before React draws), keeps the event, and offers a small store (`useInstall()`): `ready` (one tap possible), `installed`, `install()` (shows Chrome's dialog, then forgets the event: Chrome allows one ask per load).
2. **Which steps, per phone:** a pure function in the same file, unit tested: from the user agent and what the page knows, one of `chrome`, `samsung`, `iphone`, `inApp` (Instagram, Facebook, Line, TikTok), `other`.
3. **The install card** (`packages/shell/frame/InstallCard.tsx`), our `Callout` with the app's icon: "Put Tea-POS on your Home Screen" and one big **Install app** button.
    - `ready`: the button shows Chrome's dialog.
    - Not ready, or the seller cancelled: the button opens the **steps sheet** (our `Sheet`, like `PermissionHelpView`): the two or three steps for that browser, words only (Chrome ⋮ → Install app; Samsung ≡ → Add page to → Home screen; iPhone Share → Add to Home Screen). On Android not in Chrome (Samsung, an in-app tab), the sheet opens with **Open in Chrome** first, reusing `openInChrome()` (moved from `PermissionHelpView.tsx` to `@tea-pos/ui/permissions`).
    - `inApp`: no install button; "Open in Chrome" (Android) or "Copy link, paste it in Safari" (iPhone, our `CopyButton`).
    - After `appinstalled`: "Done. Open Tea-POS from your Home Screen."
    - Already installed but opened in the browser: "Tea-POS is already on this phone" (`navigator.getInstalledRelatedApps`, with the manifest's `related_applications` pointing at itself; where the browser cannot tell, the card stays).
    - Never shown inside the installed app.
4. **The link:** `/install` in Tea-POS (`apps/seller/src/routes/install.tsx`), public: the card alone, big, with the app's name; signed in or not. Inside the installed app it goes to `/`. Not on the sign-in screen (owner, 2026-12-16: only signed-out people see it, and they come by the link).
5. **Install app in More:** a row in the App group (`MoreScreen.tsx`), only when `isInstalled()` is false and `app.config.ts` has `install: true` (Tea-POS only); it opens the same card in a `Sheet`. For anyone who ends up using the app in a browser.

### What the owner sees (PostHog)

6. **Install events:** a new `AppEvent` type `install` with a `step` (`shown`, `asked`, `installed`, `cancelled`, `steps`, `openInChrome`, `alreadyInstalled`) and the steps kind (`api/internal/contract/events.go`). Signed out nothing is sent today, so these wait on the phone (localStorage, at most 20) and go with the first batch after sign-in; on Android the installed app shares Chrome's storage, so they arrive under the seller's name.
7. **Opened as an app:** `Device` gains `installed` (display mode), so every visit says browser or app.

### Share from Tea-Office

8. **Get the apps** (`packages/shell/screens/GetAppsScreen.tsx`, a route in backoffice under More, admins only with `useAccess()`): one card per app (Tea-POS, Tea-Office, Tea-Center), each with **Share** (`navigator.share`, the phone's share menu: WhatsApp, forward) and **Copy** (`CopyButton`). Where `navigator.share` is missing (a laptop), Share copies. Each app's address is this app's own with the name swapped, so staging shares staging's links and production production's.
9. **The message**, always Indonesian, short: "Pasang aplikasi Tea-POS: https://tea-pos.lykostech.app/install".

### Words and notes

10. The card's and sheet's words in a new `install` area (loaded by `/install` and the More row); Get the apps' words in the backoffice area. What's new in the same PR: Tea-Office "You can now share the app's install link from More"; Tea-POS "You can install the app from More".

## Testing

On staging's Tea-POS (`tea-pos-staging.lykostech.app`), after the PR merges:
- **Android emulator through ADB**, the link opened straight in Chrome (`adb shell am start -a android.intent.action.VIEW -d <link>`), no WhatsApp (owner, 2026-12-16: the point is that it installs): install, cancel then tap again, close mid-install, offline, already installed, signed in after install. Samsung Internet only if its APK installs in the emulator.
- **A real Samsung, if one is at hand** (ADB over USB): the link from a WhatsApp message. Otherwise the first seller's install is the check.
- **Only in the browser**: on the emulator and the iPhone simulator, the More row shows in the browser and not inside the installed app; `/install` inside the app goes to Home.
- **iPhone simulator**: the steps sheet shows.
- **Tea-Office** in the iPhone simulator: Share opens the share menu; Copy copies.
- PostHog shows the install events under the right person.

## Owner's part

- Install Android Studio on the laptop with an emulator on a **Google Play** system image (Chrome needs it to make the real app) and ADB (Android Studio's platform tools). Nothing is installed yet.
- For the real phone: turn on USB debugging (Settings → About phone → tap Build number 7 times → Developer options → USB debugging).

## Done when

- On the Android emulator, a fresh Tea-POS link in Chrome installs in one tap and opens as an app, signed in after one Google sign-in.
- Every "When it goes wrong" row ends at a button that works.
- Tea-Office's Get the apps shares the link to WhatsApp.
- PostHog shows `install` events with the seller's name.
- `pnpm lint`, `pnpm typecheck`, `pnpm test`, `pnpm format:check` pass.

## Not in this task

- v1's block screen (RFC item 16): the v1 repo, after this is on production, when the owner says.
- The Play Store and Chrome's `<install>` element (items 9, 11).
- The More row in Tea-Office and Tea-Center (`install: true` switches them on later).

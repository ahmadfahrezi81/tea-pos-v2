# Task 115 — Install the app in one tap

**Status: built and on staging 2026-12-17 (PR #262); install tested on Android and iPhone; the done screen (item 14) in its own PR.**

## The goal

A seller installs Tea-POS from one link, as easily as from the Play Store, and the owner shares that link from Tea-Office instead of setting up each phone. RFC: [Install the app in one tap](https://app.notion.com/p/43895a7154058149ad6dd5ffe04bec7a), items 1–8, 10, 12–15 as decided on 2026-12-16. It comes before v1's block screen (item 16, the v1 repo, later), which sends every v1 seller here.

## The plan

### The install (shared shell, switched on for Tea-POS)

1. **Catch Chrome's offer early.** `packages/shell/lib/install.ts`: listens for `beforeinstallprompt` and `appinstalled` from the first line `startApp` runs (Chrome fires it once, often before React draws), keeps the event, and offers a small store (`useInstall()`): `ready` (one tap possible), `installed`, `install()` (shows Chrome's dialog, then forgets the event: Chrome allows one ask per load).
2. **Which steps, per phone:** a pure function in the same file, unit tested: from the user agent and what the page knows, one of `chrome`, `samsung`, `iphone`, `android` (any other browser). It lives in `@tea-pos/ui/permissions` as `browserOf`, beside `isIPhone` and `isSamsungInternet`.
3. **The install card** (`packages/shell/frame/InstallCard.tsx`), our `Callout` with the app's icon: "Put Tea-POS on your Home Screen" and one big **Install app** button.
    - `ready`: the button shows Chrome's dialog.
    - Not ready, or the seller cancelled: the button opens the **steps sheet** (our `Sheet`, like `PermissionHelpView`): the two or three steps for that browser, words only (Chrome ⋮ → Install app; Samsung ≡ → Add page to → Home screen; iPhone Share → Add to Home Screen). On Android not in Chrome (Samsung, an in-app tab), the sheet opens with **Open in Chrome** first, reusing `openInChrome()` (moved from `PermissionHelpView.tsx` to `@tea-pos/ui/permissions`).
    - After `appinstalled`: "Done. Open Tea-POS from your Home Screen."
    - Under the button, always: "Already installed? Open it from your Home Screen."
    - Never shown inside the installed app.
4. **The link:** `/install` in Tea-POS (`apps/seller/src/routes/install.tsx`), public: the card alone, big, with the app's name; signed in or not. Inside the installed app it goes to `/`. Not on the sign-in screen (owner, 2026-12-16: only signed-out people see it, and they come by the link).
5. **Install app in More:** a row in the App group (`MoreScreen.tsx`), only when `isInstalled()` is false and `app.config.ts` has `install: true` (Tea-POS only); a tap shows Chrome's dialog where it offers one, else the steps sheet (no sheet inside a sheet). For anyone who ends up using the app in a browser.

### What the owner sees (PostHog)

6. **App or browser, per person:** `Device` gains `openedAs` (`app` or `browser`, from the display mode; `api/internal/contract/events.go`, PostHog property `opened_as`), sent with every signed-in batch, so PostHog knows per person whether they open the installed app. Who opened it as an app has installed; who only used a browser has not; who never opened v2 is still on v1. The owner asks Claude for the list (PostHog is connected).
7. Cut (owner, 2026-12-16): step-by-step install events from before sign-in, "already installed" detection, the inside-Instagram/Facebook screen, the close-mid-install and offline tests.

### Share from Tea-Office

8. **Get the apps** (`apps/backoffice/src/more/GetApps.tsx`, route `get-apps` under More, the row shown to admins and the owner): one card per app (Tea-POS, Tea-Office, Tea-Center), each with **Share** (`navigator.share`, the phone's share menu: WhatsApp, forward) and **Copy** (`CopyButton`). Where `navigator.share` is missing (a laptop), Share copies. Each app's address is this app's own with the name swapped, so staging shares staging's links and production production's.
9. **The message**, always Indonesian, short: "Pasang aplikasi Tea-POS: https://tea-pos.lykostech.app/install".

14. **The done screen** (owner, 2026-12-17): once Chrome says it installed, `/install` shows a big tick, "Installed!", then two steps: press the phone's Home button, tap this icon (the app's own icon and name, as on the Home Screen). A page cannot press Home or open the installed app itself (Chrome keeps links inside Chrome, and the installed app's name differs per phone), so it points the way instead.

### Words and notes

10. The card's and sheet's words in a new `install` area (loaded by `/install` and the More row); Get the apps' words in the `more` area. What's new in the same PR, Tea-Office only: "Send someone an app to install: More → Get the apps, then Share to WhatsApp." No Tea-POS line: no seller uses v2 in a browser, so none would see the row.

## Testing tools (owner, 2026-12-17)

11. **One Android phone, driven from the terminal:** `scripts/android.sh` (`pnpm android <command>`): starts the one emulator `tea-pos` (Pixel 8, Google Play image; made by the script the first time) and waits until it is ready; opens a link in Chrome; screenshot; taps a button by its words; types; back; lists and uninstalls installed web apps; stops; restarts cold when it hangs.
12. **How we test on phones:** `docs/phone-testing.md`: the one iPhone simulator (iPhone 17e) and the one Android emulator, staging only, who signs in, the commands. One line in CLAUDE.md points to it.
13. **The phone in the browser pane** (owner, 2026-12-17): `pnpm android web` serves the emulator's screen at `http://localhost:5180` (`scripts/android-web.mjs`, Node only, no packages): the picture refreshes as fast as the phone can take screenshots; a click taps, a drag swipes, typing types, buttons for Back and Home. Port 5180: no sign-in happens on it, so 5173–5175 stay the apps'. In `.claude/launch.json` as `android`, so it opens beside the chat.

## Testing

On staging's Tea-POS (`tea-pos-staging.lykostech.app`), after the PR merges:
- **Android emulator through ADB**, the link opened straight in Chrome (`adb shell am start -a android.intent.action.VIEW -d <link>`), no WhatsApp (owner, 2026-12-16: the point is that it installs): install, cancel then tap again, signed in after install. Samsung Internet only if its APK installs in the emulator.
- **A real Samsung, if one is at hand** (ADB over USB): the link from a WhatsApp message. Otherwise the first seller's install is the check.
- **Only in the browser**: on the emulator and the iPhone simulator, the More row shows in the browser and not inside the installed app; `/install` inside the app goes to Home.
- **iPhone simulator**: the steps sheet shows.
- **Tea-Office** in the iPhone simulator: Share opens the share menu; Copy copies.
- PostHog shows `opened_as` `app` for the emulator's visits in the app and `browser` in Chrome, under the right person.

## Results on staging (2026-12-17, emulator `tea-pos`, Chrome, no Google account)

- `/install` loads: logo, Tea-Seller, Install app. ✅
- Install app shows Chrome's own dialog in one tap. ✅
- Cancel, then Install app again: Chrome offers its dialog again (no steps sheet needed). ✅
- Install: with no Google account on the phone, Chrome adds a Home Screen icon with a small Chrome badge instead of a full app (Chrome needs a Google account to make the full app). It opens full screen, no address bar. ✅ Recheck with a Google account on the phone: the icon should have no badge and show in the app list.
- Chrome's own menu: ⋮ shows Add to Home screen, then a sheet with Install (and Create shortcut): matches our Chrome steps. ✅
- A link from a text message (Messages' notification, Open link) opens Chrome at `/install`; one tap installs. ✅
- An in-app tab (Custom Tab, as Gmail and many chat apps open links): Install app shows Chrome's dialog in one tap. ✅
- Tapping Install app the moment the page shows, and a first visit on a very slow network (EDGE, 30 s to load): still Chrome's dialog. ✅
- Open in Chrome (the intent link Samsung and webviews get) opens Chrome at `/install`. ✅
- Remove the app from the Home Screen, open the link again, install again: works. ✅
- After a Home Screen shortcut, `/install` still offers Install (Chrome does not count a shortcut as installed; a second icon at worst). With the full app it would not offer.
- Seen once: when the emulator's network broke (Chrome showed No internet connection), Install returned accepted and the page said installed, but no icon appeared. A cold restart fixed the network and the install. Only matters offline; noted, not changed.
- Not reached on the emulator: the steps sheet in Chrome (Chrome offered its dialog every time) and incognito (the emulator's incognito could not reach staging). The steps sheet is walked on the iPhone instead.
- iPhone 17e simulator, Safari (iOS 27): `/install` loads; Install app opens the steps sheet (no Open in Chrome). Safari's menu button is ≡ beside the address, then Share: the first step said ⋯, now says ≡ or ⋯. ✅ after the fix
- The done screen (item 14), emulator, after PR #264: Install app → Install → Add to home screen shows the tick, "Installed!" and the two steps with the icon. ✅ The phone first showed the old one-line message from its saved copy; a Chrome restart loaded the new one. No button can open the app or go Home from inside Chrome (Chrome keeps same-site links in the tab and blocks Home); the owner kept the steps (2026-12-17).
- Still to walk: signed in after install, the More row only in the browser, `/install` inside the app goes Home, Tea-Office Get the apps, PostHog `opened_as`.

## Owner's part

- Install Android Studio on the laptop with an emulator on a **Google Play** system image (Chrome needs it to make the real app) and ADB (Android Studio's platform tools). Nothing is installed yet.
- For the real phone: turn on USB debugging (Settings → About phone → tap Build number 7 times → Developer options → USB debugging).

## Done when

- On the Android emulator, a fresh Tea-POS link in Chrome installs in one tap and opens as an app, signed in after one Google sign-in.
- Cancelling, Samsung and iPhone end at the steps sheet, never a dead button.
- Tea-Office's Get the apps shares the link to WhatsApp.
- PostHog tells app from browser per person.
- `pnpm lint`, `pnpm typecheck`, `pnpm test`, `pnpm format:check` pass.

## Not in this task

- v1's block screen (RFC item 16): the v1 repo, after this is on production, when the owner says.
- The Play Store and Chrome's `<install>` element (items 9, 11).
- The More row in Tea-Office and Tea-Center (`install: true` switches them on later).

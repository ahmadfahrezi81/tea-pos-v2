# Testing on phones

Phone behaviour (installing, the keyboard, gestures, scroll, sheets) is seen on a phone before it reaches production. One iPhone and one Android phone, always the same two, so staging's apps stay installed on them. Both are set up on the owner's Mac.

## Start a test

1. The change is merged into `staging` and deployed (the PR's staging comment is ✅, or `curl -s https://tea-pos-staging.lykostech.app/version.json` shows the merge's commit).
2. **iPhone:** the iOS Simulator tool, `device: "iPhone 17e"`: attach (it boots the simulator and shows it beside the chat), then `open_url`, screenshot, tap. A fresh boot takes a few seconds before Safari loads anything.
3. **Android:** `pnpm android` (starts the `tea-pos` phone and waits until it is ready), then the browser pane's `android` server (`.claude/launch.json`) to show it beside the chat. Drive it with the commands below.
4. Write what you saw in the task file's results, item by item.

## The rules

- **Staging only.** Test the deployed staging apps, never a localhost build on a phone. The one exception is how the app updates (below): staging cannot swap versions on demand.
- **The owner signs in.** Google sign-in, the phone's Google account, and anything that accepts terms (Chrome's first open, an app's first screen) are the owner's to tap. Claude never types a password.
- **No other phones.** If one breaks, fix or remake that one (`pnpm android fresh`; the simulator's Erase), don't add a second.

## The iPhone: iPhone 17e simulator

- The simulator on the Mac named **iPhone 17e** (iOS 27). Safari's menu is ≡ beside the address; Share and Add to Home Screen are inside it.
- Staging's apps on its Home Screen, added from Safari (≡ → Share → Add to Home Screen): Tea-Office (`tea-office-staging.lykostech.app`), and Tea-Seller (`tea-pos-staging.lykostech.app`) when a test needs it.

## The Android phone: the `tea-pos` emulator

- One emulator, **`tea-pos`**: a Pixel 8 on the newest Google Play system image (Google Play, so Chrome can install a web app as a real app). It has no Google account: Chrome then adds a Home Screen shortcut with a small Chrome badge instead of the full app; it still opens full screen.
- Chrome's first screen is done ("Use without an account").
- Claude drives it from the terminal with `pnpm android` (`scripts/android.sh`):

```
pnpm android                start the phone, wait until ready (first time: makes it)
pnpm android install [app]  staging's /install in Chrome (seller, office, center)
pnpm android open <link>    a link or seller / office / center in Chrome
pnpm android shot [file]    screenshot; prints the file
pnpm android ui             what is on screen, as words and places
pnpm android tap <words>    tap what says <words>; or tap <x> <y>
pnpm android type <text>    type into the focused field
pnpm android show           the phone in a normal window, kept on top (needs scrcpy)
pnpm android web            the phone in a browser tab: http://localhost:5180
pnpm android back | home    the phone's buttons
pnpm android apps           installed web apps
pnpm android uninstall      remove them, to install again
pnpm android stop           shut it
pnpm android fresh          cold restart, when it hangs or its network breaks
```

- **Where to watch it:** the browser pane at `http://localhost:5180` (`pnpm android web`, or the `android` server in `.claude/launch.json`): click to tap, drag to swipe, type to type, about 5 pictures a second. For smooth scrolling, `pnpm android show` opens a normal window kept on top. The emulator's own window is off (`-no-window`) when scrcpy is installed. Port 5180 is only this page: no sign-in happens on it.
- **Look before tapping:** `shot`, then read the picture. `tap` finds a button by its words; use `tap <x> <y>` only when the words are not on screen. Incognito screens can't be screenshotted: read them with `ui`.
- **Handy for install tests:** a text message with a link: `adb -e emu sms send 5551234 "<text with link>"`, then the notification's Open link. An in-app tab like Gmail's: `adb -e shell am start -a android.intent.action.VIEW -d <link> -p com.android.chrome --es android.support.customtabs.extra.SESSION x`. A slow network: `adb -e emu network speed edge` and `adb -e emu network delay edge` (back: `full`, `none`, then `pnpm android fresh` if Chrome still says No internet connection). `adb` is `~/Library/Android/sdk/platform-tools/adb`.
- **Removing the app:** long-press its icon on the Home Screen → Remove (`pnpm android uninstall` removes full apps only, not shortcuts).

### Setting it up again (once, the owner)

Only if the Mac is new or the phone was deleted.

1. `brew install --cask android-studio` and `brew install scrcpy`, open Android Studio, pick **Standard**, accept both licences (the second is for the Google Play image).
2. In Android Studio: **More Actions → SDK Manager → SDK Tools**, tick **Android SDK Command-line Tools**, Apply.
3. `pnpm android`: it makes the `tea-pos` phone and starts it (a few minutes the first time).
4. In the phone: open Chrome once and tap **Use without an account**.

A real Android phone, when one is at hand: turn on USB debugging (Settings → About phone → tap Build number 7 times → Developer options → USB debugging), plug it in, and `adb devices` shows it. `pnpm android` drives only the emulator.

## Updates, on both

`pnpm update-test` tries every way an update can go wrong, in Chrome on the Mac (task 160). The same on the phones:

- **Android:** `adb -e forward tcp:9333 localabstract:chrome_devtools_remote`, `adb -e reverse tcp:5173 tcp:5173`, then `pnpm update-test --android http://localhost:9333` (about 7 minutes, Chrome open in front).
- **iPhone:** `pnpm update-test --serve`, then in Safari `http://localhost:5173/__login?to=/test-a/home`. Swap its version with `/__set?host=localhost&state={"build":"b"}` (the fields are in `scripts/update-test/server.mjs`), and read what it asked for at `/__asked?host=localhost`.

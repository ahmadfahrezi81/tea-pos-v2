# Testing on phones

Phone behaviour (installing, the keyboard, gestures, scroll, sheets) is seen on a phone before it reaches production. One iPhone and one Android phone, always the same two, so staging's apps stay installed and signed in on them.

## The rules

- **Staging only.** Test the deployed staging apps, never a localhost build on a phone. The flow: push, PR into `staging`, the owner merges and says it deployed, then test.
- **The owner signs in.** Google sign-in, the phone's Google account, and anything that accepts terms (Chrome's first open) are the owner's to tap. Claude never types a password.
- **Write what you saw** in the task file's testing part, item by item.

## The iPhone: iPhone 17e simulator

- The simulator on the Mac named **iPhone 17e**. Use no other.
- Staging's apps are on its Home Screen, added from Safari (Share → Add to Home Screen): Tea-Office (`tea-office-staging.lykostech.app`), and Tea-Seller (`tea-pos-staging.lykostech.app`) when a test needs it.
- Claude drives it with its iOS Simulator tool (`device: "iPhone 17e"`): attach first so the owner can watch, then screenshot, tap and type.

## The Android phone: the `tea-pos` emulator

- One emulator, **`tea-pos`**: a Pixel 8 on the newest Google Play system image (Google Play, so Chrome can install a web app as a real app). Use no other.
- Staging's Tea-Seller stays installed on it.
- It runs in its own window on the Mac, so the owner watches; Claude drives it from the terminal with `pnpm android` (`scripts/android.sh`):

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
pnpm android fresh          cold restart, when it hangs
```

- **Beside the chat:** the browser pane's `android` server (`.claude/launch.json`, `pnpm android web`) shows the phone at `http://localhost:5180`: click to tap, drag to swipe, type to type. It refreshes as fast as the phone takes screenshots, a few times a second; for smooth scrolling use `show`. Port 5180 is only this page: no sign-in happens on it.
- Look before tapping: `shot`, then read the picture. `tap` finds a button by its words; use `tap <x> <y>` only when the words are not on screen as text.

### Setting it up (once, the owner)

1. `brew install --cask android-studio scrcpy`, open Android Studio, pick **Standard** setup. (scrcpy shows the phone in a window that snaps beside the editor; the emulator's own window does not.)
2. In Android Studio: **Settings → Android SDK → SDK Tools**, tick **Android SDK Command-line Tools**, Apply.
3. `pnpm android`: it makes the `tea-pos` phone and starts it (a few minutes the first time).
4. In the phone: open Chrome once and accept its first screen; sign in to a Google account if the install asks for one.

A real Android phone, when one is at hand: turn on USB debugging (Settings → About phone → tap Build number 7 times → Developer options → USB debugging), plug it in, and `adb devices` shows it. `pnpm android` drives only the emulator.

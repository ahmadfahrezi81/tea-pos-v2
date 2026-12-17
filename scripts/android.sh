#!/usr/bin/env bash
# The one Android phone we test on (docs/phone-testing.md): pnpm android <command>.
set -euo pipefail

AVD=tea-pos
SDK="${ANDROID_HOME:-$HOME/Library/Android/sdk}"
ADB="$SDK/platform-tools/adb"
EMULATOR="$SDK/emulator/emulator"
SDKMANAGER="$SDK/cmdline-tools/latest/bin/sdkmanager"
AVDMANAGER="$SDK/cmdline-tools/latest/bin/avdmanager"
LOG="${TMPDIR:-/tmp}/tea-pos-emulator.log"
# sdkmanager needs Java; Android Studio brings its own.
STUDIO_JAVA="/Applications/Android Studio.app/Contents/jbr/Contents/Home"
[[ -z "${JAVA_HOME:-}" && -d "$STUDIO_JAVA" ]] && export JAVA_HOME="$STUDIO_JAVA"

# -e: the emulator, even with a real phone plugged in.
adb() { "$ADB" -e "$@"; }

# Staging's apps by short name; anything else is taken as a link. (No bash 4 maps: macOS has 3.2.)
link() {
    case "$1" in
    seller) echo https://tea-pos-staging.lykostech.app ;;
    office) echo https://tea-office-staging.lykostech.app ;;
    center) echo https://tea-center-staging.lykostech.app ;;
    *) echo "$1" ;;
    esac
}

die() {
    echo "android: $*" >&2
    exit 1
}

need() {
    [[ -x "$ADB" && -x "$EMULATOR" ]] ||
        die "no Android SDK at $SDK. Install Android Studio and run its Standard setup."
}

running() { "$ADB" devices | grep -q '^emulator-.*device$'; }

wait_ready() {
    adb wait-for-device
    until [[ "$(adb shell getprop sys.boot_completed 2>/dev/null | tr -d '\r')" == 1 ]]; do
        sleep 1
    done
    # Unlocks the screen, so taps land on the app.
    adb shell input keyevent 82 >/dev/null 2>&1 || true
    echo "ready"
}

make_phone() {
    [[ -x "$SDKMANAGER" ]] ||
        die "first time only: in Android Studio, Settings → Android SDK → SDK Tools, tick Android SDK Command-line Tools, Apply."
    local image dir
    # The Google Play image Android Studio's setup already downloaded, else the newest offered.
    dir=$(ls -d "$SDK"/system-images/*/google_apis_playstore/arm64-v8a 2>/dev/null | sort -V | tail -1)
    if [[ -n "$dir" ]]; then
        image="system-images;$(basename "$(dirname "$(dirname "$dir")")");google_apis_playstore;arm64-v8a"
    else
        image=$("$SDKMANAGER" --list 2>/dev/null |
            grep -oE 'system-images;android-[0-9.]+;google_apis_playstore;arm64-v8a' |
            sort -V | tail -1)
    fi
    [[ -n "$image" ]] || die "no Google Play system image found"
    echo "making $AVD from $image (one time, a few minutes)"
    "$SDKMANAGER" "$image" "platform-tools" "emulator"
    echo no | "$AVDMANAGER" create avd -n "$AVD" -k "$image" -d pixel_8
    # The Mac's keyboard types into the phone.
    echo "hw.keyboard=yes" >>"$HOME/.android/avd/$AVD.avd/config.ini"
}

start() {
    need
    if running; then
        echo "already running"
        return
    fi
    "$EMULATOR" -list-avds | grep -qx "$AVD" || make_phone
    # With scrcpy, its window is the only one: the emulator's own cannot snap beside the editor.
    local window=()
    command -v scrcpy >/dev/null && window=(-no-window)
    nohup "$EMULATOR" -avd "$AVD" -no-boot-anim -netdelay none -netspeed full ${window[@]+"${window[@]}"} "$@" >"$LOG" 2>&1 &
    echo "starting $AVD (log: $LOG)"
    wait_ready
    [[ ${#window[@]} -gt 0 ]] && show
    return 0
}

show() {
    on
    command -v scrcpy >/dev/null || die "brew install scrcpy"
    pgrep -qf "scrcpy .*--window-title tea-pos" && return
    ADB="$ADB" nohup scrcpy -e --always-on-top --window-title "tea-pos" --max-size 1200 --stay-awake \
        >"${TMPDIR:-/tmp}/tea-pos-scrcpy.log" 2>&1 &
    echo "showing tea-pos in its own window"
}

on() {
    need
    running || die "not running: pnpm android"
}

open_link() {
    on
    adb shell am start -a android.intent.action.VIEW -d "'$1'" com.android.chrome >/dev/null
    echo "opened $1"
}

# Taps the first thing on screen whose words or label contain $1 (any case).
tap_text() {
    on
    adb shell uiautomator dump /sdcard/ui.xml >/dev/null
    local point
    point=$(adb exec-out cat /sdcard/ui.xml | python3 -c '
import re, sys, xml.etree.ElementTree as ET
want = sys.argv[1].lower()
for n in ET.fromstring(sys.stdin.read()).iter("node"):
    words = (n.get("text", "") + " " + n.get("content-desc", "")).lower()
    if want in words:
        x1, y1, x2, y2 = map(int, re.findall(r"\d+", n.get("bounds")))
        print((x1 + x2) // 2, (y1 + y2) // 2)
        break
' "$1")
    [[ -n "$point" ]] || die "nothing on screen says \"$1\" (pnpm android shot to look)"
    # shellcheck disable=SC2086
    adb shell input tap $point
    echo "tapped \"$1\" at $point"
}

cmd="${1:-start}"
shift || true
case "$cmd" in
start) start ;;
show) show ;;
web)
    # The screen in a browser tab (the browser pane: .claude/launch.json "android").
    exec node "$(dirname "$0")/android-web.mjs"
    ;;
ui)
    # What is on screen, with where: for screens a screenshot cannot see (incognito).
    on
    adb shell uiautomator dump /sdcard/ui.xml >/dev/null
    adb exec-out cat /sdcard/ui.xml | python3 -c '
import sys, xml.etree.ElementTree as ET
for n in ET.fromstring(sys.stdin.read()).iter("node"):
    words = " / ".join(w for w in (n.get("text"), n.get("content-desc")) if w)
    if words:
        print(words, n.get("bounds"))
'
    ;;
stop)
    on
    adb emu kill >/dev/null
    echo "stopped"
    ;;
fresh)
    need
    running && adb emu kill >/dev/null && sleep 3
    start -no-snapshot-load
    ;;
install) open_link "$(link "${1:-seller}")/install" ;;
open)
    url="${1:?pnpm android open <link | seller | office | center>}"
    open_link "$(link "$url")"
    ;;
shot)
    on
    file="${1:-${TMPDIR:-/tmp}/android-$(date +%H%M%S).png}"
    adb exec-out screencap -p >"$file"
    echo "$file"
    ;;
tap)
    [[ $# -gt 0 ]] || die "pnpm android tap <words> | tap <x> <y>"
    if [[ $# -eq 2 && "$1" =~ ^[0-9]+$ && "$2" =~ ^[0-9]+$ ]]; then
        on
        adb shell input tap "$1" "$2"
    else
        tap_text "$*"
    fi
    ;;
type)
    on
    # input text takes %s for a space; the quotes keep the phone's shell off the rest.
    text="${*// /%s}"
    adb shell input text "'${text//\'/}'"
    ;;
back)
    on
    adb shell input keyevent 4
    ;;
home)
    on
    adb shell input keyevent 3
    ;;
apps)
    on
    adb shell pm list packages | grep -i webapk | sed 's/^package://' || echo "no installed web apps"
    ;;
uninstall)
    on
    pkgs=$(adb shell pm list packages | grep -i webapk | sed 's/^package://' | tr -d '\r' || true)
    [[ -n "$pkgs" ]] || {
        echo "no installed web apps"
        exit 0
    }
    for p in $pkgs; do adb uninstall "$p" >/dev/null && echo "removed $p"; done
    ;;
*)
    cat <<'EOF'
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
EOF
    ;;
esac

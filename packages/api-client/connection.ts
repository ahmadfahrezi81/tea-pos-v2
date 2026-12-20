import { useSyncExternalStore } from "react";

/**
 * How well the phone reaches the API (task 129). Learnt from the requests the app makes anyway; only
 * while in trouble does it ask `/health` itself, so a healthy phone sends nothing extra.
 * `failing`: requests fail on the way or run out of time; `offline`: the phone says it has no network.
 */
export type Level = "good" | "slow" | "failing" | "offline";

const SAMPLES = 5;
const SAMPLE_MAX_AGE = 30_000;
const SLOW_MS = 1000;
// Slow is left only below 80 % of its line, so a speed sitting on it does not flicker.
const MARGIN = 0.8;
// A read still waiting this long shows Slow until it settles.
const WAIT_MS = 8000;
// Trouble shows after this many failures in a row, or once the first is this old.
const FAILS = 2;
const FAIL_MS = 3000;
// While in trouble: checks after 2, 4, 8, 16 s, then every 30 s.
const CHECK_FIRST_MS = 2000;
const CHECK_MAX_MS = 30_000;

interface Env {
    offline?: boolean;
    hidden?: () => boolean;
}

export function createConnection({
    offline: startOffline = false,
    hidden = () => false,
}: Env = {}) {
    let offline = startOffline;
    let failures = 0;
    let failTimer: ReturnType<typeof setTimeout> | undefined;
    let slow = false;
    let waiting = 0;
    let samples: { at: number; ms: number }[] = [];
    let check: (() => Promise<unknown>) | undefined;
    let checkTimer: ReturnType<typeof setTimeout> | undefined;
    let checking = false;
    let step = 0;
    const listeners = new Set<() => void>();

    const make = (): Level => {
        if (offline) return "offline";
        if (failures >= FAILS) return "failing";
        return slow || waiting > 0 ? "slow" : "good";
    };
    let level: Level = make();

    function update() {
        const next = make();
        if (next !== level) {
            level = next;
            listeners.forEach((fn) => fn());
        }
        schedule();
    }

    function schedule() {
        if (level === "good") {
            clearTimeout(checkTimer);
            checkTimer = undefined;
            step = 0;
            return;
        }
        if (checkTimer || checking || hidden()) return;
        const wait = Math.min(CHECK_FIRST_MS * 2 ** step++, CHECK_MAX_MS);
        checkTimer = setTimeout(() => {
            checkTimer = undefined;
            void runCheck();
        }, wait);
    }

    async function runCheck() {
        if (!check || checking || hidden()) return;
        checking = true;
        try {
            await check();
        } catch {
            // The client already noted it.
        } finally {
            checking = false;
            schedule();
        }
    }

    return {
        level: () => level,
        subscribe(fn: () => void) {
            listeners.add(fn);
            return () => void listeners.delete(fn);
        },

        /** The API answered, after `wayMs` on the way there and back. An answer also proves the network. */
        noteAnswer(wayMs?: number) {
            offline = false;
            failures = 0;
            clearTimeout(failTimer);
            if (wayMs !== undefined && wayMs >= 0) {
                const t = Date.now();
                samples = [
                    ...samples.filter((s) => t - s.at < SAMPLE_MAX_AGE),
                    { at: t, ms: wayMs },
                ].slice(-SAMPLES);
                const sorted = samples.map((s) => s.ms).sort((a, b) => a - b);
                const median = sorted[Math.floor(sorted.length / 2)]!;
                slow = median > (slow ? SLOW_MS * MARGIN : SLOW_MS);
            }
            update();
        },

        /** A request failed on the way, or ran out of time. */
        noteTrouble() {
            if (failures === 0) {
                failTimer = setTimeout(() => {
                    failures = Math.max(failures, FAILS);
                    update();
                }, FAIL_MS);
            }
            failures++;
            update();
        },

        /** Call when a read leaves; call what it returns when it settles. */
        watchRead() {
            let late = false;
            const timer = setTimeout(() => {
                late = true;
                waiting++;
                update();
            }, WAIT_MS);
            return () => {
                clearTimeout(timer);
                if (!late) return;
                waiting--;
                update();
            };
        },

        /** The phone's own word: its online and offline events. */
        setOffline(value: boolean) {
            offline = value;
            update();
        },

        /** How to ask the API, set by the client; asked at once if already in trouble. */
        setCheck(fn: () => Promise<unknown>) {
            check = fn;
            if (level !== "good") void runCheck();
        },

        /** A moment worth asking again (back online, back to the front, network changed), if in trouble. */
        checkNow() {
            if (level === "good") return;
            clearTimeout(checkTimer);
            checkTimer = undefined;
            void runCheck();
        },
    };
}

const connection = createConnection({
    offline: typeof navigator !== "undefined" && !navigator.onLine,
    hidden: () => typeof document !== "undefined" && document.hidden,
});

export const { noteAnswer, noteTrouble, watchRead, setCheck } = connection;
export const connectionLevel = connection.level;
export const onConnection = connection.subscribe;

if (typeof window !== "undefined") {
    window.addEventListener("offline", () => connection.setOffline(true));
    window.addEventListener("online", () => {
        connection.setOffline(false);
        connection.checkNow();
    });
    document.addEventListener("visibilitychange", () => {
        if (!document.hidden) connection.checkNow();
    });
    (navigator as Navigator & { connection?: EventTarget }).connection?.addEventListener(
        "change",
        () => connection.checkNow(),
    );
}

// Local previews: the banner shows this level until released; the connection itself is untouched.
let preview: Level | undefined;
const previewListeners = new Set<() => void>();

export function hold(value: Level | undefined) {
    preview = value;
    previewListeners.forEach((fn) => fn());
}

function subscribeShown(fn: () => void) {
    previewListeners.add(fn);
    const off = connection.subscribe(fn);
    return () => {
        previewListeners.delete(fn);
        off();
    };
}

export function useConnection(): Level {
    return useSyncExternalStore(subscribeShown, () => preview ?? connection.level());
}

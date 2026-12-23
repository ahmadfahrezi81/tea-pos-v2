import { clear } from "idb-keyval";

// What this phone keeps about the person signed in, and the one way out of the app (task 140).

const USER_KEY = "tea-pos:user";

let leaving: Promise<void> | undefined;

/** The last signed-in user on this phone; it picks whose saved cache opens. */
export function savedUser(): string | undefined {
    try {
        return localStorage.getItem(USER_KEY) ?? undefined;
    } catch {
        return undefined;
    }
}

export function rememberUser(id: string | undefined) {
    if (id && leaving) return;
    try {
        if (id) localStorage.setItem(USER_KEY, id);
        else localStorage.removeItem(USER_KEY);
    } catch {
        /* private mode: the cache just stays anonymous */
    }
}

/** Chat's unsent drafts (packages/chat/draft.ts) go with the session. */
export function forgetDrafts() {
    try {
        for (const k of Object.keys(localStorage))
            if (k.startsWith("tea-pos:chat-draft:")) localStorage.removeItem(k);
    } catch {
        /* storage off: nothing was kept */
    }
}

/** Sign in must come even if the phone's storage never answers. */
const CLEAR_MS = 1000;

/** Whether this page is on its way out: nothing of it is saved or shown again. */
export const isLeaving = () => !!leaving;

const hide = () => {
    document.body.style.visibility = "hidden";
};

/**
 * Out of the app, whatever ended the session: everything saved on the phone is forgotten, for
 * every user, then sign in takes this screen's place, so going back never returns to it.
 */
export function leave(): Promise<void> {
    leaving ??= (async () => {
        rememberUser(undefined);
        forgetDrafts();
        await Promise.race([
            clear().catch(() => {}),
            new Promise((done) => setTimeout(done, CLEAR_MS)),
        ]);
        // The copy the phone may keep in memory for Back is kept blank.
        window.addEventListener("pagehide", hide);
        window.location.replace("/login");
    })();
    return leaving;
}

/** A page the phone wakes from memory (Back, a swipe): never one of someone no longer signed in. */
export function guardWokenPages(shownUser: () => string | undefined) {
    window.addEventListener("pageshow", (e) => {
        if (!e.persisted || window.location.pathname === "/login") return;
        let now: string | null;
        try {
            now = localStorage.getItem(USER_KEY);
        } catch {
            // Storage off: only the server knows who is signed in.
            hide();
            window.location.reload();
            return;
        }
        const shown = shownUser();
        if (now && !leaving && (!shown || shown === now)) return;
        hide();
        if (now) window.location.reload();
        else window.location.replace("/login");
    });
}

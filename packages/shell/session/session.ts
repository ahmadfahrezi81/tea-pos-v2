import { api } from "@tea-pos/api-client";
import { clearCache } from "@tea-pos/api-client/query";
import type { QueryClient } from "@tanstack/react-query";

const USER_KEY = "tea-pos:user";

/** The last signed-in user on this phone; it picks whose saved cache opens. */
export function savedUser(): string | undefined {
    try {
        return localStorage.getItem(USER_KEY) ?? undefined;
    } catch {
        return undefined;
    }
}

export function rememberUser(id: string | undefined) {
    try {
        if (id) localStorage.setItem(USER_KEY, id);
        else localStorage.removeItem(USER_KEY);
    } catch {
        /* private mode: the cache just stays anonymous */
    }
}

/** Chat's unsent drafts (packages/chat/draft.ts) go with the session. */
function forgetDrafts() {
    try {
        for (const k of Object.keys(localStorage))
            if (k.startsWith("tea-pos:chat-draft:")) localStorage.removeItem(k);
    } catch {
        /* storage off: nothing was kept */
    }
}

/** Ends the session, forgets everything saved on the phone, and returns to sign-in. */
export async function signOut(queryClient: QueryClient) {
    await api.POST("/auth/logout");
    await leave(queryClient);
}

async function leave(queryClient: QueryClient) {
    await clearCache(queryClient);
    rememberUser(undefined);
    forgetDrafts();
    window.location.assign("/login");
}

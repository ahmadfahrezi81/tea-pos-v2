import { createAsyncStoragePersister } from "@tanstack/query-async-storage-persister";
import { onlineManager, QueryClient } from "@tanstack/react-query";
import { clear, del, get, set } from "idb-keyval";

import { connectionLevel, onConnection } from "./connection";
import { isLeaving } from "./leave";

export { PersistQueryClientProvider } from "@tanstack/react-query-persist-client";

/**
 * How long a screen's data counts as fresh. A hook names a tier only when it
 * leaves the default (WARM), so a reviewer sees a decision, not a copied number.
 */
export const STALE = {
    /** A list that moves while someone watches it. */
    HOT: 5_000,
    /** A queue someone is working through. */
    QUICK: 10_000,
    /** The default. Today's orders and today's summary sit here. */
    WARM: 30_000,
    /** Changes a few times a day. */
    COOL: 60_000,
    /** Configuration: changes when an admin decides it does. */
    COLD: 300_000,
    /** A closed month cannot change. */
    STATIC: 900_000,
} as const;

const DAY = 24 * 60 * 60 * 1000;

/** Answers that asking again cannot change: maintenance, a too-old app, not signed in, not allowed, braked. */
const FINAL = new Set([
    "maintenance",
    "app_too_old",
    "not_signed_in",
    "not_allowed",
    "not_in_tenant",
    "too_many_requests",
]);

/** A network blip is tried 3 times; an answer that will not change is not, so its screen shows at once. */
export function retry(count: number, error: unknown): boolean {
    const e = error as { code?: string; message?: string } | null;
    return count < 3 && !FINAL.has(e?.code ?? e?.message ?? "");
}

// Paused queries follow our connection (task 129), not the phone's events alone: the moment an
// answer or a check shows the network is back, they fetch again.
onlineManager.setEventListener((setOnline) => {
    const follow = () => setOnline(connectionLevel() !== "offline");
    follow();
    return onConnection(follow);
});

export function createQueryClient() {
    return new QueryClient({
        defaultOptions: {
            queries: {
                staleTime: STALE.WARM,
                // Kept as long as the saved copy, or a cold open would find nothing to draw.
                gcTime: DAY,
                refetchOnWindowFocus: false,
                retry,
            },
        },
    });
}

/**
 * The saved cache is kept per user and tenant, so a phone handed to another
 * staff member never shows the previous person's data. No user before sign-in.
 */
export function cacheKey(userId?: string, tenantId?: string): string {
    return userId ? `tq:${userId}:${tenantId ?? "none"}` : "tq:anon";
}

/** The query cache saved in IndexedDB, so a cold open draws the last data at once. */
export function createPersister(key: string) {
    return createAsyncStoragePersister({
        storage: {
            getItem: get,
            // Leaving: what is still in memory must not be saved again.
            setItem: (k: string, v: string) => (isLeaving() ? Promise.resolve() : set(k, v)),
            removeItem: del,
        },
        key,
        throttleTime: 1000,
    });
}

/** Saved copies older than this are dropped. */
export const CACHE_MAX_AGE = DAY;

/** Another person on this phone: forget everything, in memory and on the phone, for every user. */
export async function clearCache(queryClient: QueryClient) {
    queryClient.clear();
    await clear();
}

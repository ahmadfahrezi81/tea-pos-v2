import { useEffect } from "react";

import { $api, type components } from "./index";
import { STALE } from "./query";

export type ChatChannel = components["schemas"]["ChatChannel"];

/**
 * The caller's chat channels (made by Go on the first ask). Light, so the shell reads it for the
 * Chats tab's count while the chat screens themselves load only when opened.
 */
export function useChatChannels(tenant: string, enabled = true) {
    return $api.useQuery(
        "get",
        "/tenants/{tenant}/chat/channels",
        { params: { path: { tenant } } },
        {
            enabled: enabled && !!tenant,
            staleTime: STALE.QUICK,
            meta: { live: ["chat", "assistant", "assistant_read"] },
        },
    );
}

/**
 * Unread across the caller's channels (not a chat admin's Other ones, nor archived groups, which Chats
 * leaves out) and the Assistant's answers,
 * as the tab and the app icon show it.
 */
export function unreadTotal(
    data: components["schemas"]["ChatChannelsOutputBody"] | undefined,
): number {
    return (data?.channels ?? []).reduce(
        (n, c) => n + (c.mine && !c.archived ? c.unread : 0),
        data?.assistant?.unread ?? 0,
    );
}

/**
 * Opening the app: the lock screen's notifications of chats with nothing unread are closed, so a
 * chat read on another phone (or the other app) stops showing there (task 079). Each push is
 * tagged with its chat's id.
 */
export async function clearReadNotifications(channels: readonly ChatChannel[] | undefined) {
    if (!channels || !("serviceWorker" in navigator)) return;
    const reg = await navigator.serviceWorker.getRegistration();
    if (!reg?.getNotifications) return;
    const unread = new Set(channels.filter((c) => c.mine && c.unread > 0).map((c) => c.id));
    for (const n of await reg.getNotifications()) if (!unread.has(n.tag)) n.close();
}

/** The unread count on the app's icon (Android, and an iPhone with notifications allowed). */
export function useAppBadge(count: number) {
    useEffect(() => {
        const nav = navigator as Navigator & {
            setAppBadge?: (n?: number) => Promise<void>;
            clearAppBadge?: () => Promise<void>;
        };
        if (!nav.setAppBadge) return;
        void (count > 0 ? nav.setAppBadge(count) : nav.clearAppBadge?.())?.catch(() => {});
    }, [count]);
}

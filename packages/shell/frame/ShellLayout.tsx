import { useMe } from "@tea-pos/api-client/me";
import { useMaintenance } from "@tea-pos/api-client/status";
import { useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { lazy, Suspense, useEffect, useRef, useState } from "react";

import type { MessageKey } from "@tea-pos/i18n";
import { ToastHost } from "@tea-pos/ui/toast";

import { PermissionHelpHost } from "./PermissionHelp";

import { ErrorSheetHost } from "./ErrorSheet";
import { MoreHorizontal, type LucideIcon } from "lucide-react";

import { avatar } from "@tea-pos/ui/avatarUrl";
import { BootScreen } from "../screens/BootScreen";
import { MobileShell } from "./MobileShell";
import type { Tab } from "./routes";
import { TenantProvider, useSlug, useTenant } from "../session/tenant";
import {
    clearReadNotifications,
    unreadTotal,
    useAppBadge,
    useChatChannels,
} from "@tea-pos/api-client/chat";
import { hideSplash } from "../lib/splash";
import { useErrorToasts } from "./useErrorToasts";
import { useHasPainted } from "./useHasPainted";
import { useMeSync } from "../session/useMeSync";

/** One of an app's own tabs, under the tenant (`""` is the tenant's first screen); More is added last. */
export interface AppTab {
    path: string;
    labelKey: MessageKey;
    icon: LucideIcon;
    /** Other screens (under the tenant) that light this tab up. */
    also?: string[];
    /** Its other face inside part of the app (seller's POS shows as Manage in manage). */
    variant?: { path: string; labelKey: MessageKey; icon: LucideIcon };
    /** Chats: the unread count on it for someone with a chat level; anyone else sees no access. */
    chat?: true;
}

// Seen by someone this app lets in no further, so kept out of everyone else's first screen.
const ShutOutScreen = lazy(() => import("../screens/ShutOutScreen"));

/** The layout route every app's screens sit in, with the app's tabs. */
function ShellLayout({ tabs }: { tabs: AppTab[] }) {
    // Ready once /me is known (saved on the phone or answered) and the shell has painted under the splash.
    const me = useMe();
    useMeSync(me.data, me.isFetchedAfterMount);
    const painted = useHasPainted();
    // Once shown, kept: /me asked again with nothing saved is loading, not unready, and hiding the
    // screens would remount them, and each mount asks /me again (a loop seen on 2026-11-04).
    const [shown, setShown] = useState(false);
    const ready = shown || (painted && (me.data !== undefined || me.isError));
    const shutOut = !!me.data?.shut;
    if (ready && !shown) setShown(true);
    useEffect(() => {
        if (!ready) return;
        // For app_ready (events.ts): drawn from the phone's copy when that copy is older than this load.
        globalThis.__readyMe ??=
            me.dataUpdatedAt > 0 && me.dataUpdatedAt < performance.timeOrigin ? "saved" : "network";
        // The shut-out page is fetched first; it lifts the splash itself, so no blank page between.
        if (!shutOut) hideSplash();
    }, [ready, me.dataUpdatedAt, shutOut]);
    const maintenance = useMaintenanceWatch(me.refetch);
    useErrorToasts();
    // No profile, saved or answered: the screens would be blank, so say so and offer a retry.
    const noProfile = me.isError && me.data === undefined && !maintenance;
    useEffect(() => {
        if (!import.meta.env.DEV) return;
        const name = new URLSearchParams(location.search).get("preview");
        if (name)
            void import("../lib/preview").then((m) => setTimeout(() => m.showPreview(name), 600));
    }, []);
    const timedOut = noProfile && (me.error as Error | null)?.name === "TimeoutError";
    useEffect(() => {
        // Queued with the page views (lib/events.ts), as index.html's watchdog does.
        if (timedOut)
            globalThis.__events?.push({
                type: "error",
                name: "BootStuck",
                message: "/me timed out",
                stack: "",
                path: location.pathname,
                at: new Date().toISOString(),
            });
    }, [timedOut]);
    if (me.data?.shut)
        return (
            <>
                <Suspense>
                    <ShutOutScreen me={me.data} />
                </Suspense>
                <ToastHost />
                <ErrorSheetHost />
            </>
        );
    return (
        <TenantProvider me={me.data}>
            <Frame tabs={tabs} ready={ready} avatarUrl={me.data?.user.avatarUrl} />
            {maintenance && <BootScreen state="maintenance" />}
            {noProfile && (
                <BootScreen state="failed" error={me.error} onRetry={() => void me.refetch()} />
            )}
            <ToastHost />
            <PermissionHelpHost />
            <ErrorSheetHost />
        </TenantProvider>
    );
}

/** The app's tabs and More, under the tenant in the address. */
function Frame({
    tabs: own,
    ready,
    avatarUrl,
}: {
    tabs: AppTab[];
    ready: boolean;
    avatarUrl?: string;
}) {
    const slug = useSlug();
    const navigate = useNavigate();
    const hasChat = !!useTenant()?.tenant.access.chat;
    const channels = useChatChannels(slug, hasChat && own.some((t) => t.chat));
    const unread = hasChat ? unreadTotal(channels.data?.channels) : 0;
    useAppBadge(unread);
    const channelList = channels.data?.channels;
    useEffect(() => {
        if (channelList) void clearReadNotifications(channelList).catch(() => {});
    }, [channelList]);
    useEffect(() => {
        // Loaded after the first screen, and only for someone with chat.
        if (hasChat)
            void import("@tea-pos/api-client/push").then((m) => m.renewPush()).catch(() => {});
    }, [hasChat]);
    const root = slug ? `/${slug}` : "/";
    const under = (path: string) => (path ? `${root}/${path}` : root);
    const tabs: Tab[] = slug
        ? [
              ...own.map((t) => ({
                  path: under(t.path),
                  labelKey: t.labelKey,
                  icon: t.icon,
                  matchPaths: [t.path, ...(t.also ?? [])].map(under),
                  variant: t.variant && { ...t.variant, pathContains: under(t.variant.path) },
                  badge: t.chat ? unread : undefined,
              })),
              {
                  path: `${root}/more`,
                  labelKey: "nav.more",
                  icon: MoreHorizontal,
                  matchPaths: [`${root}/more`],
              },
          ]
        : [];
    const home = tabs[0]?.path ?? "/";
    return (
        <MobileShell
            // A tab's other face (seller's POS as Manage) is a home too: the avatar, no back.
            rootTabPaths={tabs.flatMap((t) =>
                t.variant ? [t.path, t.variant.pathContains] : [t.path],
            )}
            tabs={tabs}
            homePath={home}
            avatarUrl={avatarUrl ? avatar(avatarUrl) : null}
            onAccount={slug ? () => void navigate({ to: `${root}/account` }) : undefined}
            ready={ready}
        />
    );
}

/** How often the maintenance screen asks whether it is over. */
const MAINTENANCE_RETRY_MS = 15_000;

/** While Go answers "maintenance", ask again every few seconds; once over, reload every screen's data. */
function useMaintenanceWatch(retry: () => unknown): boolean {
    const maintenance = useMaintenance();
    const queryClient = useQueryClient();
    const was = useRef(false);
    useEffect(() => {
        if (maintenance) {
            was.current = true;
            const handle = setInterval(retry, MAINTENANCE_RETRY_MS);
            return () => clearInterval(handle);
        }
        if (was.current) {
            was.current = false;
            void queryClient.invalidateQueries();
        }
    }, [maintenance, retry, queryClient]);
    return maintenance;
}

/** The options for each app's `/_shell` route, with its tabs. */
export const shellRoute = (tabs: AppTab[]) => ({
    component: () => <ShellLayout tabs={tabs} />,
    staticData: { holdsSplash: true },
});

import {
    CACHE_MAX_AGE,
    cacheKey,
    createPersister,
    createQueryClient,
    PersistQueryClientProvider,
} from "@tea-pos/api-client/query";
import { APP_TAG } from "@tea-pos/api-client/status";
import type { AppConfig } from "@tea-pos/config/app";
import { loadMessages, type Locale } from "@tea-pos/i18n";
import { pickLocale } from "@tea-pos/i18n/pick";
import { I18nProvider } from "@tea-pos/i18n/react";
import { createRouter, RouterProvider, type AnyRoute } from "@tanstack/react-router";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";

import { AppContext } from "./AppContext";
import { AppUpdateProvider } from "../frame/update/AppUpdate";
import { refreshAll } from "../frame/refresh/refreshAll";
import { whenIdle } from "../lib/idle";
import { savedUser } from "./session";
import { hideSplash } from "../lib/splash";
import { trackFirstLoads } from "../lib/trackFirstLoads";
import { API_CONTRACT } from "../lib/version";
import { up } from "../frame/routes";

const queryClient = createQueryClient();
trackFirstLoads(queryClient);

/** The router every app uses; the app registers its type and passes it to `startApp`. */
export function createAppRouter<TRouteTree extends AnyRoute>(routeTree: TRouteTree) {
    return createRouter({
        routeTree,
        context: { queryClient },
        // Per history entry: back returns to where you were, a new screen starts at the top. A
        // chat and a thread place themselves (first unread, else newest): the router's reset would undo it.
        scrollRestoration: ({ location }) =>
            !/\/chats\/[^/]+(\/thread\/[^/]+)?$/.test(location.pathname),
        scrollToTopSelectors: ["#shell-scroll"],
        // events.ts loads after the first screen, off the startup path.
        defaultOnCatch: (error) => void import("../lib/events").then((m) => m.reportError(error)),
    });
}

/** Opened straight onto an inner screen: its parents go under it, so every back walks up (task 099). */
async function stackParents(router: ReturnType<typeof createAppRouter>) {
    const state = window.history.state as { __TSR_index?: number } | null;
    if (state?.__TSR_index) return;
    const chain: string[] = [];
    let path = location.pathname;
    for (let i = 0; i < 8; i++) {
        const [routes] = router.getMatchedRoutes(path);
        const parent = routes.findLast((r) => r.options.staticData?.shell)?.options.staticData
            ?.shell?.parent;
        if (!parent || parent === "lastRootTab") break;
        path = parent.startsWith(".") ? up(path, parent) : parent;
        chain.unshift(path);
    }
    if (!chain.length) return;
    chain.push(location.pathname + location.search + location.hash);
    for (const [i, p] of chain.entries()) {
        if (i === 0) router.history.replace(p);
        else router.history.push(p);
        // The history merges changes made in one tick into one entry.
        await new Promise<void>((r) => queueMicrotask(r));
    }
}

/** `?screen` in the address (any build) turns on the screen check for the visit (task 073). */
function screenCheckWanted(): boolean {
    try {
        const key = "tea-pos:screen-check";
        if (new URLSearchParams(location.search).has("screen")) sessionStorage.setItem(key, "1");
        return sessionStorage.getItem(key) === "1";
    } catch {
        return false;
    }
}

/** Loads the active language only, then draws the app. */
export async function startApp(router: ReturnType<typeof createAppRouter>, app: AppConfig) {
    await stackParents(router);
    // A screen that is ready on first draw (sign-in, not found) lifts the splash at once.
    const offRendered = router.subscribe("onRendered", () => {
        offRendered();
        if (!router.state.matches.some((m) => m.staticData.holdsSplash)) hideSplash();
    });
    whenIdle(() => void import("../lib/events").then((m) => m.startEvents(router, APP_TAG)));
    if (screenCheckWanted()) void import("../lib/screen-check").then((m) => m.startScreenCheck());
    // A notification tapped while the app is open: the worker asks for the chat here, so the
    // screen changes in place instead of the whole page loading again (task 077).
    navigator.serviceWorker?.addEventListener("message", (event) => {
        const data = event.data as { type?: string; url?: string } | null;
        if (data?.type !== "OPEN" || !data.url) return;
        const to = new URL(data.url, location.origin);
        if (to.origin === location.origin) void router.navigate({ href: to.pathname + to.search });
    });
    whenIdle(
        () =>
            void import("@tea-pos/api-client/live").then((m) =>
                m.startLive(queryClient, () => refreshAll(queryClient)),
            ),
    );
    // index.html already picked it, to preload that file; the same rule as pickLocale.
    const locale =
        (document.documentElement.dataset.locale as Locale | undefined) ?? pickLocale(app.locales);
    const messages = await loadMessages(locale);

    createRoot(document.getElementById("root")!).render(
        <StrictMode>
            <AppContext value={app}>
                <I18nProvider locale={locale} messages={messages}>
                    <PersistQueryClientProvider
                        client={queryClient}
                        persistOptions={{
                            persister: createPersister(cacheKey(savedUser())),
                            maxAge: CACHE_MAX_AGE,
                            // Saved data survives deploys until the API's shapes change.
                            buster: API_CONTRACT,
                        }}
                    >
                        <AppUpdateProvider>
                            <RouterProvider router={router} />
                        </AppUpdateProvider>
                    </PersistQueryClientProvider>
                </I18nProvider>
            </AppContext>
        </StrictMode>,
    );
}

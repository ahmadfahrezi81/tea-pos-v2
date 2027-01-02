/// <reference lib="webworker" />
// The app's service worker, for every app. Workbox names the saved files; saving, serving and
// cleaning up are ours: Workbox saves an update's files one at a time (tens of seconds on a phone)
// and trusts whatever answers. Every way an update can go wrong is tried by `pnpm update-test` (task 160).
import { cleanupOutdatedCaches, PrecacheController } from "workbox-precaching";
import { NavigationRoute, registerRoute } from "workbox-routing";

declare const __APP_TAG__: string;
declare const self: ServiceWorkerGlobalScope & {
    __WB_MANIFEST: { url: string; revision: string | null }[];
};

/** How many files download at once: enough to hide a phone's round trip, few enough for its memory. */
const AT_ONCE = 8;
/** Files another version cleaned up meanwhile are fetched again, this many times. */
const PASSES = 3;

const precache = new PrecacheController();
precache.addToCacheList(self.__WB_MANIFEST);
/** Each file's address → the name it is saved under. */
const files = precache.getURLsToCacheKeys();
const FRONT_PAGE = new URL("/index.html", self.location.origin).href;
const saved = () => caches.open(precache.strategy.cacheName);

const isPage = (r: Response) => !!r.headers.get("Content-Type")?.includes("text/html");

/** A saved file, unless it is the app's page saved as code, as before task 160: that one is fetched again. */
async function savedFile(cache: Cache, url: string, key: string) {
    const file = await cache.match(key);
    return file && isPage(file) === url.endsWith(".html") ? file : undefined;
}

/** Pages redirects /index.html to /, and a redirected answer cannot open a screen: the same answer, plain. */
const plain = async (r: Response) =>
    r.redirected
        ? new Response(await r.blob(), {
              headers: r.headers,
              status: r.status,
              statusText: r.statusText,
          })
        : r;

/**
 * A file of this build from the network, or an error: never a page that answered in a missing file's
 * place, nor the front page of another build (a newer version went out during the download).
 */
async function fetchFile(url: string, key: string): Promise<Response> {
    // A file named by its content is safe from the browser's cache; index.html and the like are not.
    const response = await fetch(url, {
        cache: key.includes("__WB_REVISION__") ? "reload" : "default",
        credentials: "same-origin",
    });
    if (!response.ok) throw new Error(`precache ${url}: ${response.status}`);
    if (isPage(response) !== url.endsWith(".html")) throw new Error(`precache ${url}: a page`);
    if (url === FRONT_PAGE) {
        const html = await response.clone().text();
        for (const [, src] of html.matchAll(/(?:src|href)="(\/assets\/[^"]+)"/g))
            if (!files.has(new URL(src!, self.location.origin).href))
                throw new Error(`precache ${url}: another build`);
    }
    return plain(response);
}

self.addEventListener("install", (event) => {
    event.waitUntil(
        (async () => {
            const cache = await saved();
            // Ready only once every file is really there: a version going in may have cleaned some up.
            for (let pass = 0; ; pass++) {
                const here = await Promise.all(
                    [...files].map(async ([url, key]) => !!(await savedFile(cache, url, key))),
                );
                const missing = [...files].filter((_, i) => !here[i]);
                if (missing.length === 0) return;
                if (pass === PASSES) throw new Error(`precache: ${missing.length} files missing`);
                let next = 0;
                const worker = async () => {
                    while (next < missing.length) {
                        const [url, key] = missing[next++]!;
                        await cache.put(key, await fetchFile(url, key));
                    }
                };
                await Promise.all(Array.from({ length: AT_ONCE }, worker));
            }
        })(),
    );
});

// Drops files this build no longer lists, unless a newer one is being saved: some would be its own.
// That one cleans up when it goes in.
self.addEventListener("activate", (event) => {
    event.waitUntil(
        (async () => {
            const cache = await saved();
            const mine = new Set(files.values());
            for (const request of await cache.keys()) {
                if (self.registration.installing || self.registration.waiting) return;
                if (!mine.has(request.url)) await cache.delete(request);
            }
        })(),
    );
});
cleanupOutdatedCaches();

// AppUpdate tells the waiting worker when to take over; never on its own (a reload mid-order drops the cart).
self.addEventListener("message", (event) => {
    if (event.data?.type === "SKIP_WAITING") void self.skipWaiting();
    if (event.data?.type === "BUILD") event.ports[0]?.postMessage(__APP_TAG__);
});

// A file the phone lost is fetched and saved again.
registerRoute(
    ({ url, request }) => request.mode !== "navigate" && files.has(url.href),
    async ({ url }) => {
        const key = files.get(url.href)!;
        const cache = await saved();
        const file = await savedFile(cache, url.href, key);
        if (file) return file;
        const response = await fetchFile(url.href, key);
        void cache.put(key, response.clone());
        return response;
    },
);

// A page of the version before, opened just as this one went in: its own code is gone, so it would wait
// on the splash for good (task 179). Its main file answers with a reload, which opens this version.
const RELOAD = `var s=document.getElementById("splash"),k="tea-pos:old-page",t=+(sessionStorage.getItem(k)||0);
if(s&&s.dataset.leaving===undefined&&Date.now()-t>10000){sessionStorage.setItem(k,Date.now());location.reload()}
else throw new TypeError("Failed to fetch the app's code")`;
registerRoute(
    ({ url }) =>
        url.origin === self.location.origin &&
        /^\/assets\/index-[^/]+\.js$/.test(url.pathname) &&
        !files.has(url.href),
    async ({ request }) => {
        const response = await fetch(request);
        if (response.ok && !isPage(response)) return response;
        return new Response(RELOAD, { headers: { "Content-Type": "text/javascript" } });
    },
);

// Chat's emoji (task 110): fetched the first time a phone shows one, then always from here. Their
// address holds the set's version, so a newer set is fetched anew.
const EMOJI_CACHE = "emoji";
registerRoute(
    ({ url }) => url.origin === self.location.origin && url.pathname.startsWith("/emoji/"),
    async ({ request }) => {
        const cache = await caches.open(EMOJI_CACHE);
        const saved = await cache.match(request);
        if (saved) return saved;
        const response = await fetch(request);
        // Only a picture: never a page that answered in its place.
        if (response.ok && response.headers.get("Content-Type")?.startsWith("image/svg"))
            void cache.put(request, response.clone());
        return response;
    },
);

/** The last resort, with no saved copy and no network: a page that says so and tries again. */
function offline() {
    const html = `<!doctype html><meta name="viewport" content="width=device-width,initial-scale=1"><body style="font:16px system-ui;margin:0;display:grid;place-items:center;height:100vh;text-align:center;padding:0 24px"><div><p>No connection right now.<br>Tidak ada koneksi.</p><p><a href="" onclick="location.reload();return false" style="display:inline-block;padding:12px 24px;border-radius:12px;background:#111;color:#fff;text-decoration:none">Try again · Coba lagi</a></p></div>`;
    return new Response(html, { headers: { "Content-Type": "text/html; charset=utf-8" } });
}

// Every screen is index.html, saved; without the saved copy the network's front page, never the
// browser's error page (task 077: a tapped notification showed ERR_FAILED).
registerRoute(
    new NavigationRoute(
        async () => {
            try {
                const page = await (await saved()).match(files.get(FRONT_PAGE)!);
                return await plain(page ?? (await fetch("/", { cache: "reload" })));
            } catch {
                return offline();
            }
        },
        { denylist: [/^\/api\//] },
    ),
);

// Chat's notifications (Step 68): one line per channel that updates (the tag), not one per message.
self.addEventListener("push", (event) => {
    const m = (event.data?.json() ?? {}) as {
        title?: string;
        body?: string;
        tag?: string;
        url?: string;
        icon?: string;
        badge?: number;
        renotify?: boolean;
    };
    // The app's icon shows the unread total even with the app closed (task 079).
    const nav = self.navigator as WorkerNavigator & {
        setAppBadge?: (n?: number) => Promise<void>;
        clearAppBadge?: () => Promise<void>;
    };
    if (typeof m.badge === "number" && nav.setAppBadge)
        void (m.badge > 0 ? nav.setAppBadge(m.badge) : nav.clearAppBadge?.())?.catch(() => {});
    event.waitUntil(
        self.registration.showNotification(m.title ?? "", {
            body: m.body,
            tag: m.tag,
            // A person's message rings again over the chat's earlier one; the app's own do not.
            renotify: !!m.renotify && !!m.tag,
            // The sender's photo where the phone shows one (Android); iOS always shows the app's.
            icon: m.icon || "/icons/icon-192x192.png",
            badge: "/icons/badge-96x96.png",
            data: { url: m.url ?? "/" },
        } as NotificationOptions),
    );
});

// A tap opens the chat: in the app's open window if there is one, else a new one.
self.addEventListener("notificationclick", (event) => {
    event.notification.close();
    const url = new URL(
        (event.notification.data as { url?: string })?.url ?? "/",
        self.location.origin,
    ).href;
    event.waitUntil(
        (async () => {
            const windows = await self.clients.matchAll({
                type: "window",
                includeUncontrolled: true,
            });
            const open = windows.find((w) => new URL(w.url).origin === self.location.origin);
            if (open) {
                // The open app changes screen itself (shell's startApp): no reload, which failed
                // on a Samsung M11 with ERR_FAILED (task 077).
                await open.focus().catch(() => {});
                return open.postMessage({ type: "OPEN", url });
            }
            await self.clients.openWindow(url);
        })(),
    );
});

// One phone: a Chrome of its own on its own address, looked at five times a second.
const wait = (ms) => new Promise((r) => setTimeout(r, ms));

/** What must never be on the screen, whatever happens. */
const NEVER = [/Something went wrong!\s*Show Error/i, /site can.t be reached/i];

export async function phone(browser, { host, port, state, android, log }) {
    const origin = `http://${host}:${port}`;
    // A real phone's Chrome has no contexts and its own screen: apart by address alone.
    const context = android ? browser : await browser.createBrowserContext();
    const page = await context.newPage();
    if (android) await page.bringToFront();
    else await page.setViewport({ width: 390, height: 844, isMobile: true, hasTouch: true });
    let opened = 0;
    let last = "";
    let ended = false;
    const broke = [];
    page.on("domcontentloaded", () => {
        if (page.url().startsWith(origin)) opened++;
    });
    const look = () =>
        page
            .evaluate(() => ({
                build:
                    /@[\w.-]+\+(aaaaaaa|bbbbbbb|ccccccc)/.exec(document.head.innerHTML)?.[1][0] ??
                    "?",
                path: location.pathname,
                splash: !!document.getElementById("splash"),
                grey: document.querySelectorAll(".skeleton").length,
                text: document.body.innerText.replace(/\s+/g, " ").slice(0, 400),
            }))
            .catch(() => null);
    const started = Date.now();
    const watching = (async () => {
        while (!ended) {
            const s = await look();
            if (s) {
                const line = `${s.build} ${s.path}${s.splash ? " splash" : ""}${s.grey ? " grey" : ""} ${s.text.slice(0, 60)}`;
                if (line !== last) log(`${((Date.now() - started) / 1000).toFixed(1)}s ${line}`);
                last = line;
                const bad = NEVER.find((r) => r.test(s.text));
                if (bad && !broke.length) broke.push(`showed "${s.text.slice(0, 70)}"`);
            }
            await wait(200);
        }
    })();
    const until = async (what, secs, test) => {
        const end = Date.now() + secs * 1000;
        let s;
        while (Date.now() < end) {
            s = await look();
            if (s && !s.splash && test(s)) return;
            await wait(150);
        }
        throw new Error(`${what} (now: ${last || "nothing"})`);
    };
    const go = async (path) => {
        await page.goto(origin + path, { waitUntil: "load", timeout: 20_000 }).catch((e) => {
            throw new Error(`the app could not open: ${e.message.slice(0, 60)}`);
        });
    };
    const registered = (test, secs) =>
        page.waitForFunction(test, { timeout: secs * 1000, polling: 200 });

    const p = {
        page,
        wait,
        set: (next) => Object.assign(state, next),
        /** Opens the app from closed. */
        open: async (path) => {
            await page.goto("about:blank");
            await wait(300);
            opened = 0;
            await go(path);
        },
        reopen: async (path) => {
            await page.goto("about:blank");
            await wait(500);
            await go(path);
            await until("the app opened", 15, (s) => s.text.length > 20);
            await wait(1500);
        },
        /** The first version on the phone, saved, as after a few days of use. */
        install: async (path, { signedIn = true } = {}) => {
            await go(signedIn ? `/__login?to=${path}` : path);
            await registered(async () => {
                const r = await navigator.serviceWorker.getRegistration();
                return !!r?.active && !r.installing;
            }, 40);
            await page.reload({ waitUntil: "load" });
            await until(
                "the first version opened",
                15,
                (s) => s.build === "a" && s.text.length > 20,
            );
            await wait(1500);
        },
        becomes: (build, secs) =>
            until(`version ${build} within ${secs} s`, secs, (s) => s.build === build),
        is: (build) => until(`still version ${build}`, 1, (s) => s.build === build),
        at: (path) => until(`at ${path}`, 10, (s) => s.path === path && !s.grey),
        says: (text, secs = 12) =>
            until(`says "${text}"`, secs, (s) => s.text.toLowerCase().includes(text.toLowerCase())),
        loads: (most) => {
            if (opened > most) throw new Error(`the page loaded ${opened} times, at most ${most}`);
        },
        tap: async (text) => {
            const el = await page.waitForFunction(
                (t) =>
                    [...document.querySelectorAll("button")].find((b) =>
                        b.innerText.toLowerCase().includes(t.toLowerCase()),
                    ),
                { timeout: 10_000 },
                text,
            );
            await el.click();
        },
        tapTab: async (text) => {
            await page.waitForFunction(() => !document.getElementById("splash"), {
                timeout: 15_000,
            });
            await page.evaluate(
                (t) =>
                    [...document.querySelectorAll(".tab-item")]
                        .find((b) => b.innerText.includes(t))
                        .click(),
                text,
            );
        },
        /** Drops saved files, as a phone short of space or a half-saved update does. */
        forget: (files) =>
            page.evaluate(async (source) => {
                for (const name of await caches.keys()) {
                    const cache = await caches.open(name);
                    for (const r of await cache.keys())
                        if (new RegExp(source).test(r.url)) await cache.delete(r);
                }
            }, files.source),
        updateNow: () =>
            page.evaluate(async () => {
                await (await navigator.serviceWorker.getRegistration()).update().catch(() => {});
            }),
        /** A finished download waits to go in. */
        waiting: () =>
            registered(
                async () => !!(await navigator.serviceWorker.getRegistration())?.waiting,
                20,
            ),
        /** Another open page takes the update; this one stays on the old version. */
        swapBehind: () =>
            page.evaluate(async () => {
                const r = await navigator.serviceWorker.getRegistration();
                void r.update();
                const pause = () => new Promise((x) => setTimeout(x, 50));
                for (let i = 0; i < 300 && !r.waiting; i++) await pause();
                const w = r.waiting;
                w?.postMessage({ type: "SKIP_WAITING" });
                for (let i = 0; i < 100 && w && w.state !== "activated"; i++) await pause();
                await new Promise((x) => setTimeout(x, 500));
            }),
        end: async () => {
            const pages = await page
                .evaluate(async () => {
                    let bad = 0;
                    for (const name of await caches.keys()) {
                        const cache = await caches.open(name);
                        for (const r of await cache.keys())
                            if (
                                new URL(r.url).pathname.endsWith(".js") &&
                                (await cache.match(r))?.headers
                                    .get("content-type")
                                    ?.includes("html")
                            )
                                bad++;
                    }
                    return bad;
                })
                .catch(() => 0);
            ended = true;
            await watching;
            await (android ? page : context).close();
            if (pages) broke.push(`${pages} code files on the phone are really the web page`);
            return broke;
        },
    };
    return p;
}

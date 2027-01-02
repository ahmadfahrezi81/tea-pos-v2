// Every way an update can go, each on its own phone. A case throws when the app did not do what it
// should; `phone.mjs` also fails it for a raw error page, a dead address or a page saved as code.
const CHAT = "/test-a/chats/0000e2e0-0000-0000-00c1-00000000000a";
const HOME = "/test-a/home";

/** Opens Home's store sheet, which nothing may close by itself. */
const openSheet = (p) => p.tap("All Stores");
const sheetOpen = (p) => p.page.evaluate(() => !!document.querySelector("[role=dialog]"));

export const cases = {
    // The ordinary ways.
    "an update goes in on Home": async (p) => {
        await p.install(HOME);
        p.set({ build: "b" });
        await p.open(HOME);
        await p.becomes("b", 12);
        p.loads(2);
    },
    "an update goes in inside a chat, and stays there": async (p) => {
        await p.install(HOME);
        p.set({ build: "b" });
        await p.open(CHAT);
        await p.becomes("b", 12);
        await p.at(CHAT);
        p.loads(2);
    },
    "an update goes in on the sign in page": async (p) => {
        await p.install("/login", { signedIn: false });
        p.set({ build: "b" });
        await p.open("/login");
        await p.becomes("b", 12);
    },
    "two versions behind goes straight to the newest": async (p) => {
        await p.install(HOME);
        p.set({ build: "c" });
        await p.open(HOME);
        await p.becomes("c", 12);
        p.loads(2);
    },

    // What it must wait for.
    "a message being typed is not interrupted, and is kept": async (p) => {
        await p.install(HOME);
        p.set({ build: "b" });
        await p.open(CHAT);
        await p.page.waitForSelector("[data-chat-box]");
        await p.page.focus("[data-chat-box]");
        for (let i = 0; i < 8; i++) {
            await p.page.type("[data-chat-box]", "word ");
            await p.wait(1000);
        }
        await p.is("a");
        await p.page.evaluate(() => document.activeElement.blur());
        await p.becomes("b", 8);
        await p.page.waitForFunction(
            () => document.querySelector("[data-chat-box]")?.value.startsWith("word word"),
            { timeout: 8000 },
        );
    },
    "an open sheet is not closed": async (p) => {
        await p.install(HOME);
        p.set({ build: "b", delay: 60 });
        await p.open(HOME);
        await openSheet(p);
        await p.wait(12_000);
        await p.is("a");
        if (!(await sheetOpen(p))) throw new Error("the sheet closed by itself");
        await p.page.evaluate(() => document.querySelector(".drawer-frame").click());
        await p.becomes("b", 8);
    },
    "a form that was touched is not lost": async (p) => {
        await p.install(HOME);
        await p.open("/test-a/products/new");
        await p.page.waitForSelector("#shell-scroll input, #shell-scroll textarea");
        await p.page.type("#shell-scroll input, #shell-scroll textarea", "Clean the jug");
        await p.page.evaluate(() => document.activeElement.blur());
        p.set({ build: "b" });
        await p.updateNow();
        await p.wait(10_000);
        await p.is("a");
        await p.page.evaluate(() => history.back());
        await p.becomes("b", 12);
    },

    // A bad signal.
    "a slow signal": async (p) => {
        await p.install(HOME);
        p.set({ build: "b", delay: 300 });
        await p.open(HOME);
        await p.becomes("b", 40);
    },
    "the signal is lost halfway and comes back": async (p) => {
        await p.install(HOME);
        p.set({ build: "b", delay: 60, cut: 60 });
        await p.open(HOME);
        await p.wait(6000);
        await p.is("a");
        p.set({ cut: null });
        await p.becomes("b", 25);
    },
    "no signal at all": async (p) => {
        await p.install(HOME);
        p.set({ build: "b", off: true });
        await p.open(HOME);
        await p.tapTab("Chats");
        await p.at("/test-a/chats");
        await p.is("a");
    },
    "the version file answers slowly": async (p) => {
        await p.install(HOME);
        p.set({ build: "b", versionDelay: 6000 });
        await p.open(HOME);
        await p.becomes("b", 20);
    },

    // Versions close together.
    ...Object.fromEntries(
        [20, 80, 160].map((after) => [
            `a third version after ${after} files of the second`,
            async (p) => {
                await p.install(HOME);
                // Slow enough that the third is still being saved when the second goes in.
                p.set({ build: "b", delay: 40, then: { after, build: "c", delay: 200 } });
                await p.open(HOME);
                await p.wait(18_000);
                p.set({ delay: 0 });
                await p.reopen(HOME);
                await p.becomes("c", 25);
                await p.reopen(HOME);
                await p.is("c");
            },
        ]),
    ),
    "a third version while the second waits to go in": async (p) => {
        await p.install(HOME);
        p.set({ build: "b" });
        await p.open(HOME);
        await openSheet(p);
        await p.waiting();
        p.set({ build: "c", delay: 200 });
        await p.updateNow();
        await p.wait(300);
        await p.page.evaluate(() => document.querySelector(".drawer-frame").click());
        await p.wait(9000);
        p.set({ delay: 0 });
        for (let i = 0; i < 2; i++) await p.reopen(HOME);
        await p.becomes("c", 25);
        await p.reopen(HOME);
        await p.is("c");
    },
    "a version is taken back": async (p) => {
        await p.install(HOME);
        p.set({ build: "b", delay: 60 });
        await p.open(HOME);
        await p.wait(1500);
        p.set({ build: "a" });
        await p.wait(12_000);
        await p.reopen(HOME);
        await p.becomes("a", 20);
        p.loads(5);
    },
    "a release that is only half out": async (p) => {
        await p.install(HOME);
        p.set({ says: "b" });
        await p.open(HOME);
        await p.wait(14_000);
        await p.is("a");
        p.loads(1);
        p.set({ says: "", build: "b" });
        await p.reopen(HOME);
        await p.becomes("b", 12);
    },

    // Files gone from the phone.
    "a screen's file is gone, with an update out": async (p) => {
        await p.install(HOME);
        await p.forget(/chats-|ChatsScreen/);
        p.set({ build: "b" });
        await p.open(HOME);
        await p.tapTab("Chats");
        await p.becomes("b", 15);
        await p.at("/test-a/chats");
    },
    "a screen's file is gone, no update": async (p) => {
        await p.install(HOME);
        await p.forget(/chats-|ChatsScreen/);
        await p.open(HOME);
        await p.tapTab("Chats");
        await p.at("/test-a/chats");
        await p.says("Channels");
    },
    "a screen's file is gone, no signal: says so, and Try again works": async (p) => {
        await p.install(HOME);
        await p.open(HOME);
        await p.forget(/chats-|ChatsScreen/);
        p.set({ off: true });
        await p.tapTab("Chats");
        await p.says("Retry");
        if (!(await p.page.$(".tab-item"))) throw new Error("the tabs are gone");
        p.set({ off: false });
        await p.tap("Retry");
        await p.at("/test-a/chats");
        await p.says("Channels");
    },
    "a phone with the web page saved as code heals": async (p) => {
        await p.install(HOME);
        await p.page.evaluate(async () => {
            for (const name of await caches.keys()) {
                const cache = await caches.open(name);
                for (const r of await cache.keys())
                    if (r.url.endsWith(".js"))
                        await cache.put(
                            r,
                            new Response("<html>", { headers: { "Content-Type": "text/html" } }),
                        );
            }
        });
        await p.reopen(HOME);
        await p.is("a");
        p.set({ build: "b" });
        await p.reopen(HOME);
        await p.becomes("b", 15);
        await p.reopen(HOME);
        await p.is("b");
    },
    "the front page is gone": async (p) => {
        await p.install(HOME);
        await p.forget(/index\.html/);
        for (let i = 0; i < 2; i++) await p.reopen(HOME);
        await p.is("a");
    },
    "the old page opens just as the new version goes in": async (p) => {
        await p.install(HOME);
        p.set({ build: "b" });
        await p.open(HOME);
        await p.becomes("b", 15);
        await p.forget(/index\.html/);
        p.set({ front: "a" });
        await p.open(HOME);
        await p.becomes("b", 10);
    },
    "an old page left open after another one updated": async (p) => {
        await p.install(HOME);
        await p.open(HOME);
        // This page holds its own update, so that only the other one takes it.
        await p.page.evaluate(() => document.body.setAttribute("data-hold-update", ""));
        p.set({ build: "b" });
        await p.swapBehind();
        await p.is("a");
        await p.page.evaluate(() => document.body.removeAttribute("data-hold-update"));
        await p.tapTab("Chats");
        await p.becomes("b", 12);
        await p.at("/test-a/chats");
    },

    // Too old to be allowed.
    "too old, on Home": async (p) => {
        await p.install(HOME);
        p.set({ build: "b", tooOld: "aaaaaaa" });
        await p.open(HOME);
        await p.becomes("b", 15);
    },
    "too old, in a chat": async (p) => {
        await p.install(HOME);
        p.set({ build: "b", tooOld: "aaaaaaa" });
        await p.open(CHAT);
        await p.becomes("b", 15);
        await p.at(CHAT);
    },

    // Never grey for ever.
    "a chat that can't be read says so": async (p) => {
        await p.install(HOME);
        p.set({ apiFail: "/chat/channels" });
        await p.open(CHAT);
        await p.says("Retry", 20);
        p.set({ apiFail: "" });
        await p.tap("Retry");
        await p.page.waitForFunction(() => !!document.querySelector("[data-chat-box]"), {
            timeout: 8000,
        });
    },
};

import { execSync } from "node:child_process";
import { createHash } from "node:crypto";
import { readdirSync, readFileSync } from "node:fs";
import { createRequire } from "node:module";
import { dirname, join } from "node:path";

import babel from "@rolldown/plugin-babel";
import tailwindcss from "@tailwindcss/vite";
import { tanstackRouter } from "@tanstack/router-plugin/vite";
import react, { reactCompilerPreset } from "@vitejs/plugin-react";
import { defineConfig, type Plugin, type ProxyOptions } from "vite";
import { VitePWA } from "vite-plugin-pwa";

import { pickLocale } from "@tea-pos/i18n/pick";

import type { AppConfig } from "./app";

// The shell's header colour (slate-100): the status bar and the install splash match it.
const SHELL_COLOR = "#f1f5f9";

// Where the shared service worker (sw.ts) lives, for every app's build.
const SHARED = new URL(".", import.meta.url).pathname;

const contract = createHash("sha256")
    .update(readFileSync(new URL("../../api/openapi.yaml", import.meta.url)))
    .digest("hex")
    .slice(0, 12);

// Locally the checkout's own commit, so App info reads as on a phone.
const localCommit = () => {
    try {
        return execSync("git rev-parse --short=7 HEAD", { encoding: "utf8" }).trim();
    } catch {
        return "dev";
    }
};
const APP_COMMIT = (process.env.APP_COMMIT ?? localCommit()).slice(0, 7);
// The release's version, "staging" or "preview" (deploy.yml, pages.yml); "dev" locally.
const APP_VERSION = process.env.APP_VERSION ?? "dev";
// X-App-Version, on every request: "seller@2026.10.3+a1b2c3d".
const appTag = (app: AppConfig) => `${app.id}@${APP_VERSION}+${APP_COMMIT}`;

// If the app has not lifted the splash in 20 s (a file or /me that never arrives), the splash offers
// a Reload. Each time is remembered and reported by the next load (and by this one, if it recovers).
const STUCK_KEY = "tea-pos:boot-stuck";
const WATCHDOG =
    `setTimeout(function(){var s=document.getElementById("splash");if(!s||s.dataset.leaving!==undefined)return;` +
    `var at=new Date().toISOString();try{localStorage.setItem("${STUCK_KEY}",at)}catch(e){}` +
    `__events.push({type:"error",name:"BootStuck",message:"splash still up after 20 s",stack:"",path:location.pathname,at:at});` +
    `var id=document.documentElement.lang==="id";var p=document.createElement("p");p.className="boot-stuck";` +
    `p.textContent=id?"Lama sekali. Coba muat ulang.":"Taking too long. Try reloading.";` +
    `var b=document.createElement("button");b.className="boot-reload";b.textContent=id?"Muat ulang":"Reload";` +
    `b.onclick=function(){location.reload()};s.appendChild(p);s.appendChild(b)},20000);` +
    `try{var w=localStorage.getItem("${STUCK_KEY}");if(w){localStorage.removeItem("${STUCK_KEY}");` +
    `__events.push({type:"error",name:"BootStuck",message:"the last open stayed on the splash",stack:"",path:location.pathname,at:w})}}catch(e){}`;

// Errors from the very start, kept until the shell sends them with the page views (shell/events.ts).
// At most 20 a page load, so an error in a loop cannot flood. And whether the page was ever hidden
// while it loaded: such an open time is not the app's (app_ready leaves it out).
const EARLY_EVENTS =
    'window.__wasHidden=document.hidden;addEventListener("visibilitychange",function(){if(document.hidden)__wasHidden=true});' +
    'window.__events=[];(function(){var n=0;function k(e,m,s){if(n++<20)__events.push({type:"error",name:e||"Error",' +
    'message:String(m||"").slice(0,2000),stack:String(s||"").slice(0,8000),path:location.pathname,at:new Date().toISOString()})}' +
    'addEventListener("error",function(e){var r=e.error;k(r&&r.name,r?r.message:e.message,r&&r.stack)});' +
    'addEventListener("unhandledrejection",function(e){var r=e.reason;k(r&&r.name||"UnhandledRejection",r&&r.message||r,r&&r.stack)})})()';

// The routes drawn on first open; the bundle-size check counts what this preloads.
const FIRST_SCREEN = [
    /src\/routes\/_shell\.tsx/,
    /src\/routes\/_shell\/index\.tsx/,
    /src\/routes\/_shell\/\$tenant\.tsx/,
    /src\/routes\/_shell\/\$tenant\/index\.tsx/,
    // Each app's first tab: backoffice Store, seller POS.
    /src\/routes\/_shell\/\$tenant\/store\/index\.tsx/,
    /src\/routes\/_shell\/\$tenant\/pos\.tsx/,
];

// Everything the first screen needs is requested with the main JavaScript, not after
// it runs: its route code and the font. The language is preloaded by pickLanguage below.
function preloadFirstScreen(): Plugin {
    return {
        name: "tea-pos:preload-first-screen",
        transformIndexHtml: {
            order: "post",
            handler(_html, ctx) {
                const tags = [];
                for (const file of Object.values(ctx.bundle ?? {})) {
                    if (file.type === "asset") {
                        if (/inter-latin-wght-normal.*\.woff2$/.test(file.fileName)) {
                            tags.push({
                                tag: "link",
                                attrs: {
                                    rel: "preload",
                                    href: `/${file.fileName}`,
                                    as: "font",
                                    type: "font/woff2",
                                    crossorigin: "",
                                },
                                injectTo: "head" as const,
                            });
                        }
                        continue;
                    }
                    const id = file.facadeModuleId ?? "";
                    if (FIRST_SCREEN.some((pattern) => pattern.test(id))) {
                        tags.push({
                            tag: "link",
                            attrs: { rel: "modulepreload", href: `/${file.fileName}` },
                            injectTo: "head" as const,
                        });
                    }
                }
                return tags;
            },
        },
    };
}

// Picks the language before any JavaScript loads (the same pickLocale the app uses)
// and preloads only that file; startApp reads the choice from <html data-locale>.
function pickLanguage(app: AppConfig): Plugin {
    return {
        name: "tea-pos:pick-language",
        transformIndexHtml: {
            order: "post",
            handler(_html, ctx) {
                const files: Record<string, string> = {};
                for (const file of Object.values(ctx.bundle ?? {})) {
                    const id = file.type === "chunk" ? (file.facadeModuleId ?? "") : "";
                    for (const locale of app.locales) {
                        if (id.endsWith(`/i18n/${locale}.json`))
                            files[locale] = `/${file.fileName}`;
                    }
                }
                const script =
                    `(function(){var l=(${String(pickLocale).replace(/\s+/g, " ")})(${JSON.stringify(app.locales)});` +
                    `var r=document.documentElement;r.dataset.locale=l;r.lang=l;` +
                    `var f=${JSON.stringify(files)}[l];if(f){var p=document.createElement("link");` +
                    `p.rel="modulepreload";p.href=f;document.head.appendChild(p)}})()`;
                return [{ tag: "script", children: script, injectTo: "head" }];
            },
        },
    };
}

// The stylesheet goes inside index.html: a <link> would hold the first paint, the
// splash included, for a whole round trip on slow 4G. The HTML is precached anyway.
function inlineCss(): Plugin {
    return {
        name: "tea-pos:inline-css",
        apply: "build",
        transformIndexHtml: {
            order: "post",
            handler(html, ctx) {
                return html.replace(
                    /<link rel="stylesheet"[^>]*href="\/([^"]+\.css)"[^>]*>/g,
                    (tag, fileName: string) => {
                        const file = ctx.bundle?.[fileName];
                        if (file?.type !== "asset") return tag;
                        delete ctx.bundle![fileName];
                        return `<style>${String(file.source)}</style>`;
                    },
                );
            },
        },
    };
}

// A screen that asks for a file the build doesn't hold: on an iPhone it reads as "this screen is gone"
// and restarts the app (task 160, the inlined stylesheet).
function onlyRealFiles(): Plugin {
    return {
        name: "tea-pos:only-real-files",
        apply: "build",
        writeBundle(_options, bundle) {
            for (const file of Object.values(bundle)) {
                if (file.type !== "chunk") continue;
                for (const [, name] of file.code.matchAll(
                    /["'`]\/?(assets\/[\w.$-]+\.(?:js|css))["'`]/g,
                ))
                    if (!(name! in bundle))
                        this.error(`${file.fileName} asks for ${name}, not in the build`);
            }
        },
    };
}

// The splash: plain HTML with its styles inline, on screen before any CSS file or
// JavaScript arrives. React never touches it; the app fades it out once (shell/splash.ts).
const BOOT_CSS = readFileSync(new URL("../ui/styles/boot.css", import.meta.url), "utf8")
    .replace(/\/\*[\s\S]*?\*\//g, "")
    .replace(/\s+/g, " ");
// The logo is inlined (about 3 KB) so it paints with the page, not one request later.
const splash = (logo: string) =>
    `<div id="splash" class="boot"><img class="boot-logo" src="${logo}" alt="" width="70" height="70" />` +
    '<div class="boot-track"><div class="boot-bar"></div></div></div>';

// Fills index.html from the app's config: its name, its brand colour before any paint, and the splash.
function appHtml(app: AppConfig): Plugin {
    let logo = "";
    return {
        name: "tea-pos:app-html",
        configResolved(config) {
            const png = readFileSync(join(config.root, "public/icons/icon-192x192.png"));
            logo = `data:image/png;base64,${png.toString("base64")}`;
        },
        transformIndexHtml: (html) => ({
            html: html
                .replaceAll("%APP_NAME%", app.name)
                .replaceAll("%APP_SHORT_NAME%", app.shortName)
                .replaceAll("%APP_DESCRIPTION%", app.description)
                .replace('<div id="root"></div>', `<div id="root"></div>${splash(logo)}`),
            tags: [
                {
                    tag: "script",
                    // /me starts with the page, not after the JavaScript: one round trip less (useMe takes it).
                    children:
                        `${EARLY_EVENTS};${WATCHDOG};if(location.pathname!=="/login")window.__me=fetch("/api/me",` +
                        `{headers:{"X-App-Version":${JSON.stringify(appTag(app))}},` +
                        `signal:AbortSignal.timeout?AbortSignal.timeout(15000):undefined}).catch(function(){return null})`,
                    injectTo: "head-prepend",
                },
                {
                    tag: "meta",
                    attrs: { name: "theme-color", content: SHELL_COLOR },
                    injectTo: "head",
                },
                {
                    tag: "style",
                    // :root:root outranks the theme's default, wherever the stylesheet lands.
                    children: `:root:root{--accent-primary:${app.brand}}${BOOT_CSS}`,
                    injectTo: "head",
                },
            ],
        }),
    };
}

// Chat's emoji (task 110): Twemoji's pictures at /emoji/<version>/<code>.svg, skin tones left out
// (RFC item 8). Never precached: a phone fetches only what it shows, and the worker keeps it (sw.ts).
const TWEMOJI_PKG = createRequire(import.meta.url).resolve("@twemoji/svg/package.json");
const TWEMOJI = dirname(TWEMOJI_PKG);
const EMOJI_VERSION = (JSON.parse(readFileSync(TWEMOJI_PKG, "utf8")) as { version: string })
    .version;
const SKIN = /-?1f3f[b-f]/;
function emojiFiles(): Plugin {
    return {
        name: "tea-pos:emoji",
        configureServer(server) {
            server.middlewares.use(`/emoji/${EMOJI_VERSION}`, (req, res, next) => {
                const file = (req.url ?? "").slice(1).split("?")[0] ?? "";
                if (!/^[0-9a-f-]+\.svg$/.test(file) || SKIN.test(file)) return next();
                try {
                    res.setHeader("Content-Type", "image/svg+xml");
                    res.end(readFileSync(join(TWEMOJI, file)));
                } catch {
                    next();
                }
            });
        },
        generateBundle() {
            for (const file of readdirSync(TWEMOJI)) {
                if (!file.endsWith(".svg") || SKIN.test(file)) continue;
                this.emitFile({
                    type: "asset",
                    fileName: `emoji/${EMOJI_VERSION}/${file}`,
                    source: readFileSync(join(TWEMOJI, file)),
                });
            }
            // An emoji the set lacks answers 404, not the app's page (Pages' fallback), so the phone's own shows.
            this.emitFile({ type: "asset", fileName: "emoji/404.html", source: "" });
            // Nor a code file of another version: the app's page saved as code breaks the app (task 160).
            this.emitFile({ type: "asset", fileName: "assets/404.html", source: "" });
        },
    };
}

// pnpm backoffice:prod: the only writes that reach production's database from a laptop are signing in and out.
const READ_ONLY_ALLOWED = [
    "/api/auth/google",
    "/api/auth/callback",
    "/api/auth/logout",
    "/api/events",
];
function readOnly(): Plugin {
    return {
        name: "read-only",
        apply: "serve",
        configureServer(server) {
            server.middlewares.use((req, res, next) => {
                const path = req.url?.split("?")[0] ?? "";
                const write = !["GET", "HEAD", "OPTIONS"].includes(req.method ?? "");
                if (!write || !path.startsWith("/api/") || READ_ONLY_ALLOWED.includes(path))
                    return next();
                res.statusCode = 403;
                res.setHeader("Content-Type", "application/json");
                res.end(
                    JSON.stringify({
                        status: 403,
                        code: "read_only",
                        message: "Read only: connected to production",
                    }),
                );
            });
        },
    };
}

// Locally, version.json answers this build, so More reads Latest; UPDATE_PREVIEW=1 answers a newer
// one, to see Update now (its download never finishes: there is no worker in dev).
function devVersionFile(app: AppConfig): Plugin {
    return {
        name: "dev-version-file",
        apply: "serve",
        configureServer(server) {
            server.middlewares.use("/version.json", (_req, res) => {
                const tag = appTag(app);
                res.setHeader("Content-Type", "application/json");
                res.setHeader("Cache-Control", "no-store");
                res.end(
                    JSON.stringify({
                        version: process.env.UPDATE_PREVIEW ? tag.replace(/\+.*/, "+preview") : tag,
                    }),
                );
            });
        },
    };
}

// What this build is, asked before anything downloads (shell AppUpdate): left out of the worker's
// files and never cached, or a phone could not notice a new one.
function versionFile(app: AppConfig): Plugin {
    return {
        name: "version-file",
        apply: "build",
        generateBundle() {
            this.emitFile({
                type: "asset",
                fileName: "version.json",
                source: JSON.stringify({ version: appTag(app) }),
            });
            // noindex keeps the sign-in pages out of search results; lykostech.app is the page Google lists.
            this.emitFile({
                type: "asset",
                fileName: "_headers",
                source: "/*\n  X-Robots-Tag: noindex\n/version.json\n  Cache-Control: no-store\n/sw.js\n  Cache-Control: no-cache\n/emoji/*\n  Cache-Control: public, max-age=31536000, immutable\n",
            });
        },
    };
}

// Which database a laptop's Go reads, by its port (scripts/dev.sh, scripts/local-db.sh); staging's has none.
const DATABASE: Record<string, string> = { "8081": "_prod", "8090": "_localdb" };

/**
 * Both apps on localhost share cookies across ports, so signing in to one signed the other out;
 * so did staging's, production's and the local copy's database (task 125). Locally only, the
 * browser keeps `session_<app>[_prod|_localdb]`; Go still reads and writes `session`.
 */
function ownCookie(app: AppConfig) {
    const port = process.env.API_ORIGIN ? new URL(process.env.API_ORIGIN).port : "";
    const name = `session_${app.id}${DATABASE[port] ?? ""}`;
    return {
        toGo: (cookie: string | undefined) => {
            const parts = (cookie ?? "").split(/;\s*/).filter(Boolean);
            const mine = parts.find((c) => c.startsWith(`${name}=`));
            const rest = parts.filter((c) => !/^session(_[a-z]+)*=/.test(c));
            if (mine) rest.push(`session=${mine.slice(name.length + 1)}`);
            return rest.join("; ");
        },
        toBrowser: (set: string[] | undefined) =>
            set?.map((c) => c.replace(/^session=/, `${name}=`)),
    };
}

// The hub's socket in local dev, sent as the forwarder sends it (set REALTIME_ORIGIN, e.g. a local realtime).
function realtimeProxy(app: AppConfig): Record<string, ProxyOptions> {
    if (!process.env.REALTIME_ORIGIN) return {};
    return {
        "/api/realtime": {
            target: process.env.REALTIME_ORIGIN,
            ws: true,
            changeOrigin: true,
            rewrite: (path) => path.replace(/^\/api/, ""),
            headers: { "X-Edge-Secret": process.env.EDGE_SECRET ?? "", "X-App": app.id },
            configure: (proxy) =>
                proxy.on("proxyReqWs", (req, incoming) => {
                    req.setHeader("X-App-Origin", `http://${incoming.headers.host}`);
                    req.setHeader("Cookie", ownCookie(app).toGo(incoming.headers.cookie));
                }),
        },
    };
}

// The one Vite setup every app shares; an app only passes its config.
export function appConfig(config: AppConfig) {
    // Staging, previews and a laptop install as "<name> Dev", so they never pass for production on a phone.
    const dev = ["staging", "preview", "dev"].includes(APP_VERSION);
    const app = dev
        ? { ...config, name: `${config.name} Dev`, shortName: `${config.shortName} Dev` }
        : config;
    return defineConfig({
        define: {
            __APP_VERSION__: JSON.stringify(APP_VERSION),
            __APP_TAG__: JSON.stringify(appTag(app)),
            __API_CONTRACT__: JSON.stringify(contract),
            __EMOJI_VERSION__: JSON.stringify(EMOJI_VERSION),
        },
        plugins: [
            ...(process.env.READ_ONLY ? [readOnly()] : []),
            // Routes from src/routes, each screen its own chunk.
            tanstackRouter({ target: "react", autoCodeSplitting: true }),
            react(),
            babel({ presets: [reactCompilerPreset()] }),
            tailwindcss(),
            preloadFirstScreen(),
            pickLanguage(app),
            inlineCss(),
            onlyRealFiles(),
            appHtml(app),
            versionFile(app),
            devVersionFile(app),
            emojiFiles(),
            VitePWA({
                // The update sheet asks first: reloading mid-order would drop the cart.
                registerType: "prompt",
                injectRegister: false,
                manifest: {
                    name: app.name,
                    short_name: app.shortName,
                    description: app.description,
                    id: "/",
                    start_url: "/",
                    display: "standalone",
                    orientation: "portrait",
                    background_color: "#ffffff",
                    theme_color: SHELL_COLOR,
                    icons: [
                        { src: "/icons/icon-192x192.png", sizes: "192x192", type: "image/png" },
                        { src: "/icons/icon-512x512.png", sizes: "512x512", type: "image/png" },
                        {
                            src: "/icons/icon-512x512.png",
                            sizes: "512x512",
                            type: "image/png",
                            purpose: "maskable",
                        },
                    ],
                },
                // Our own worker (sw.ts): Workbox's install saves an update one file at a time.
                strategies: "injectManifest",
                srcDir: SHARED,
                filename: "sw.ts",
                injectManifest: {
                    // The whole app is stored on the phone; heavy screens (charts, maps) are left out here when they arrive.
                    globPatterns: ["**/*.{js,css,html,svg,png,woff2}"],
                    globIgnores: ["emoji/**", "assets/404.html"],
                },
            }),
        ],
        // The bundle-size check reads which files the first screen loads.
        // Maps for PostHog to read app errors with (pages.yml uploads and deletes them); the files never point to them.
        // One stylesheet, and it goes inside index.html (inlineCss): split, some screens would still ask for its file.
        build: { manifest: true, sourcemap: "hidden", cssCodeSplit: false },
        // Local dev reaches the API the way the Pages forwarder does (API_ORIGIN=http://localhost:8080 for a local Go).
        server: {
            port: app.port,
            strictPort: true,
            proxy: {
                ...realtimeProxy(app),
                "/api": {
                    target: process.env.API_ORIGIN ?? "https://api-staging-c60d.up.railway.app",
                    changeOrigin: true,
                    rewrite: (path) => path.replace(/^\/api/, ""),
                    headers: { "X-Edge-Secret": process.env.EDGE_SECRET ?? "", "X-App": app.id },
                    configure: (proxy) => {
                        const cookie = ownCookie(app);
                        proxy.on("proxyReq", (req, incoming) => {
                            req.setHeader("X-App-Origin", `http://${incoming.headers.host}`);
                            req.setHeader("Cookie", cookie.toGo(incoming.headers.cookie));
                        });
                        proxy.on("proxyRes", (res) => {
                            const set = cookie.toBrowser(res.headers["set-cookie"]);
                            if (set) res.headers["set-cookie"] = set;
                        });
                    },
                },
            },
        },
    });
}

// The hosting as Cloudflare Pages behaves, with a switch: each phone (its own *.localhost name) can be
// given another version, a slow or lost signal, or a half-finished release in the middle of a visit.
import { createReadStream, existsSync, statSync } from "node:fs";
import http from "node:http";
import { dirname, extname, join } from "node:path";
import { Readable } from "node:stream";

const TYPES = {
    ".js": "text/javascript",
    ".css": "text/css",
    ".html": "text/html; charset=utf-8",
    ".json": "application/json",
    ".svg": "image/svg+xml",
    ".png": "image/png",
    ".woff2": "font/woff2",
    ".webmanifest": "application/manifest+json",
};
const wait = (ms) => new Promise((r) => setTimeout(r, ms));
const isFile = (path) => existsSync(path) && statSync(path).isFile();

/** The file Pages answers: itself, else the nearest 404.html above it, else the app's page with 200. */
function answer(root, pathname) {
    const file = join(root, pathname);
    if (!file.startsWith(root)) return { file: join(root, "index.html"), status: 200 };
    if (isFile(file)) return { file, status: 200 };
    for (let dir = dirname(file); dir.startsWith(root) && dir !== root; dir = dirname(dir))
        if (isFile(join(dir, "404.html"))) return { file: join(dir, "404.html"), status: 404 };
    return { file: join(root, "index.html"), status: 200 };
}

/**
 * `builds`: a version's name → its folder and its `version.json`. What a phone's state can say:
 * `build` (served now), `then` ({after, ...}: the rest of it after so many files), `delay` (ms per
 * file), `cut` (lose the signal after so many files), `off` (no signal at all), `says` (version.json of
 * another build), `front` (the next front page is another build's), `versionDelay`, `tooOld` (426 to a
 * build), `apiFail` (a path that answers 500).
 */
export function serve({ builds, api, headers, cookie, port }) {
    const states = new Map();
    const stateOf = (host) => {
        if (!states.has(host)) states.set(host, { build: "a", delay: 0, asked: [], events: [] });
        return states.get(host);
    };
    const server = http.createServer(async (req, res) => {
        const url = new URL(req.url, "http://localhost");
        const st = stateOf(req.headers.host.split(":")[0]);
        const json = (status, body) => {
            res.writeHead(status, {
                "Content-Type": "application/json",
                "Cache-Control": "no-store",
            });
            res.end(JSON.stringify(body));
        };
        // Sign in; and for a phone driven by hand, swap its version and see what it asked for.
        if (url.pathname === "/__login") {
            res.writeHead(302, {
                "Set-Cookie": `session=${cookie}; Path=/; HttpOnly; Max-Age=10000`,
                Location: url.searchParams.get("to") ?? "/",
            });
            return res.end();
        }
        if (url.pathname === "/__set") {
            Object.assign(
                stateOf(url.searchParams.get("host")),
                JSON.parse(url.searchParams.get("state")),
            );
            return json(200, {});
        }
        if (url.pathname === "/__asked")
            return json(200, stateOf(url.searchParams.get("host")).asked);
        if (st.off) return req.socket.destroy();
        if (url.pathname.startsWith("/api/")) {
            const chunks = [];
            for await (const c of req) chunks.push(c);
            const body = chunks.length ? Buffer.concat(chunks) : undefined;
            const app = req.headers["x-app-version"] ?? "";
            if (url.pathname === "/api/me") st.asked.push(`me ${app}`);
            if (url.pathname === "/api/events") {
                st.events.push(...JSON.parse(String(body)).events);
                return res.writeHead(204).end();
            }
            if (url.pathname === "/api/realtime") return res.writeHead(204).end();
            if (st.tooOld && app.includes(st.tooOld))
                return json(426, { status: 426, code: "app_too_old", message: "too old" });
            if (st.apiFail && url.pathname.includes(st.apiFail))
                return json(500, { status: 500, code: "internal", message: "failed" });
            const { host: _host, connection: _connection, ...rest } = req.headers;
            const r = await fetch(api + url.pathname.slice(4) + url.search, {
                method: req.method,
                headers: { ...rest, ...headers, "accept-encoding": "identity" },
                body,
                redirect: "manual",
            }).catch(() => null);
            if (!r) return json(502, { status: 502, code: "internal", message: "no API" });
            res.writeHead(r.status, {
                "Content-Type": r.headers.get("content-type") ?? "application/json",
            });
            return r.body ? Readable.fromWeb(r.body).pipe(res) : res.end();
        }
        if (url.pathname === "/version.json") {
            await wait(st.versionDelay ?? 0);
            return json(200, { version: builds[st.says || st.build].version });
        }
        if (url.pathname === "/index.html") return res.writeHead(308, { Location: "/" }).end();
        if (st.then && url.pathname.startsWith("/assets/") && st.then.after-- <= 0) {
            const { after: _after, ...next } = st.then;
            Object.assign(st, next, { then: null });
        }
        if (st.cut != null && st.cut-- <= 0) {
            st.cut = 0;
            return req.socket.destroy();
        }
        await wait(st.delay);
        const build = (url.pathname === "/" && st.front) || st.build;
        if (url.pathname === "/") st.front = null;
        const { file, status } = answer(builds[build].dir, decodeURIComponent(url.pathname));
        if (url.pathname.startsWith("/assets/") && file.endsWith(".html"))
            st.asked.push(`gone ${url.pathname}`);
        res.writeHead(status, {
            "Content-Type": TYPES[extname(file)] ?? "application/octet-stream",
            "Cache-Control": "no-store",
        });
        createReadStream(file).pipe(res);
    });
    return new Promise((resolve) => server.listen(port, () => resolve({ server, stateOf })));
}

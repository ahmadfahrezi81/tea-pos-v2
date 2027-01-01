// Updates, tried in every way they can go wrong: three builds of the Office, a server that swaps them
// in the middle of a visit, the API of this checkout on a throwaway Postgres, Chrome as the phone.
// Task: .claude/tasks/160_bulletproof-updates.md
//
//   TEST_DATABASE_URL=postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable pnpm update-test
//
// Options: --only <pattern> the cases whose name matches; --from <git ref> that version is on the
// phone first (the first step from a release to this one); --all-from <git ref> only that version, to
// see how it did; --android <url> the cases on the Android phone's own Chrome, one at a time
// (docs/phone-testing.md); --serve no tests, the server stays up for a phone by hand; --builds <dir> reuse a
// run's builds; -v every change on the screen.
import { spawn, execFileSync } from "node:child_process";
import { existsSync, mkdtempSync, readFileSync, rmSync } from "node:fs";
import { availableParallelism, tmpdir } from "node:os";
import { join, resolve } from "node:path";
import puppeteer from "puppeteer-core";

import { cases } from "./cases.mjs";
import { phone } from "./phone.mjs";
import { serve } from "./server.mjs";

const args = process.argv.slice(2);
const option = (name) => (args.includes(name) ? args[args.indexOf(name) + 1] : undefined);
const verbose = args.includes("-v");
const ROOT = resolve(import.meta.dirname, "../..");
const PORT = 5173;
/** Phones at once: more, and the computer's own speed starts to decide. */
const AT_ONCE = Math.min(6, availableParallelism());
const API = process.env.E2E_API_URL;
if (!API) throw new Error("Run it with pnpm update-test: it starts the API");
const headers = {
    "x-edge-secret": process.env.E2E_EDGE_SECRET,
    "x-app": "backoffice",
    "x-app-origin": `http://localhost:${PORT}`,
};

const dir = option("--builds") ?? mkdtempSync(join(tmpdir(), "update-test-"));
const run = (cmd, argv, cwd, env = {}) =>
    new Promise((done, fail) => {
        const child = spawn(cmd, argv, { cwd, env: { ...process.env, ...env } });
        let out = "";
        child.stdout.on("data", (d) => (out += d));
        child.stderr.on("data", (d) => (out += d));
        child.on("close", (code) =>
            code ? fail(new Error(`${cmd} ${argv.join(" ")}\n${out.slice(-2000)}`)) : done(),
        );
    });

/** The Office at `name`'s commit; from another checkout for an older version. */
async function build(name, root) {
    const out = join(dir, name);
    if (!existsSync(join(out, "version.json")))
        await run(
            "npx",
            ["vite", "build", "--outDir", out, "--emptyOutDir"],
            join(root, "apps/backoffice"),
            { APP_VERSION: `2026.1.${name.charCodeAt(0) - 96}`, APP_COMMIT: name.repeat(7) },
        );
    return {
        dir: out,
        version: JSON.parse(readFileSync(join(out, "version.json"), "utf8")).version,
    };
}

async function older(ref) {
    const tree = join(dir, "older");
    if (!existsSync(tree)) {
        execFileSync("git", ["worktree", "add", "--detach", tree, ref], {
            cwd: ROOT,
            stdio: "ignore",
        });
        await run(
            "pnpm",
            ["install", "--prefer-offline", "--frozen-lockfile", "--ignore-scripts"],
            tree,
        );
    }
    return tree;
}

const allFrom = option("--all-from");
const from = option("--from") ?? allFrom;
const tree = from ? await older(from) : ROOT;
// Vite locks a checkout while it builds, so one at a time.
const builds = {};
for (const name of ["a", "b", "c"])
    builds[name] = await build(name, name === "a" || allFrom ? tree : ROOT);

const signedIn = await fetch(`${API}/auth/test`, {
    method: "POST",
    headers: {
        ...headers,
        "Content-Type": "application/json",
        "X-Test-Key": process.env.TEST_LOGIN_KEY,
    },
    body: JSON.stringify({ email: "admin@test-a.test" }),
});
const cookie = /session=([^;]+)/.exec(signedIn.headers.get("set-cookie") ?? "")?.[1];
if (!cookie) throw new Error(`the test sign-in answered ${signedIn.status}`);
const { server, stateOf } = await serve({ builds, api: API, headers, cookie, port: PORT });

if (args.includes("--serve")) {
    console.log(`up on http://localhost:${PORT}, builds in ${dir}`);
    await new Promise((stop) => process.once("SIGINT", stop).once("SIGTERM", stop));
    process.exit(0);
}

const android = option("--android");
const browser = android
    ? await puppeteer.connect({ browserURL: android, defaultViewport: null })
    : await puppeteer.launch({
          executablePath:
              process.env.CHROME_PATH ??
              "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
          headless: true,
          args: process.platform === "darwin" ? [] : ["--no-sandbox"],
      });
const wanted = new RegExp(option("--only") ?? "", "i");
const names = Object.keys(cases).filter((n) => wanted.test(n));
const queue = names.entries();
let failed = 0;
const next = async () => {
    for (const [i, name] of queue) {
        const host = `phone${i}${android ? `x${process.pid}` : ""}.localhost`;
        const lines = [];
        const p = await phone(browser, {
            host,
            port: PORT,
            state: stateOf(host),
            android,
            log: (l) => lines.push(l),
        });
        const wrong = [];
        await cases[name](p).catch((e) => wrong.push(e.message));
        wrong.push(...(await p.end()));
        if (wrong.length) failed++;
        console.log(`${wrong.length ? "✗" : "✓"} ${name}`);
        for (const w of wrong) console.log(`    ${w}`);
        if (verbose) for (const l of lines) console.log(`      ${l}`);
    }
};
await Promise.all(Array.from({ length: android ? 1 : AT_ONCE }, next));
await (android ? browser.disconnect() : browser.close());
server.close();
if (from) execFileSync("git", ["worktree", "remove", "--force", join(dir, "older")], { cwd: ROOT });
if (!option("--builds")) rmSync(dir, { recursive: true, force: true });
console.log(`\n${names.length - failed} of ${names.length} passed`);
process.exit(failed ? 1 : 0);

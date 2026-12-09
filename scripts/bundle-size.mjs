// Gzipped JavaScript each app's first screen loads, against its budget: the entry,
// everything index.html preloads (the first screen's routes, set in
// packages/config/vite.ts), and the largest language it can pick. Run after `pnpm build`. Writes a Markdown table to
// $BUNDLE_REPORT when set (the PR comment) and fails over budget. Each app's size goes into its
// dist as first-screen.json, which staging then serves; with BUNDLE_COMPARE=1 (a PR) the size
// shows its change against staging's. `node scripts/bundle-size.mjs seller` measures one app.
import { readFileSync, writeFileSync } from "node:fs";
import { gzipSync } from "node:zlib";

// KB gzip. 500 for both while v1 runs, so no step stops to trim; brought back down after the
// migration (backoffice refinement Step 51b, and the seller's).
const BUDGET_KB = { seller: 500, backoffice: 500, center: 500 };
const APPS = process.argv.length > 2 ? process.argv.slice(2) : ["seller", "backoffice", "center"];
const STAGING = {
    seller: "https://tea-pos-staging.lykostech.app",
    backoffice: "https://tea-office-staging.lykostech.app",
    center: "https://tea-center-staging.lykostech.app",
};

/** Staging's size for an app, or null when it cannot be read (not deployed yet, offline). */
async function stagingKb(app) {
    try {
        const res = await fetch(`${STAGING[app]}/first-screen.json`, {
            signal: AbortSignal.timeout(5000),
        });
        const { kb } = await res.json();
        return typeof kb === "number" ? kb : null;
    } catch {
        return null;
    }
}

const rows = [];
let failed = false;

// Started together, read per app below.
const bases = Object.fromEntries(
    APPS.map((app) => [app, process.env.BUNDLE_COMPARE ? stagingKb(app) : null]),
);

for (const app of APPS) {
    const dist = `apps/${app}/dist`;
    const html = readFileSync(`${dist}/index.html`, "utf8");
    const size = (file) => gzipSync(readFileSync(`${dist}/${file}`)).length;
    const scripts = [
        ...html.matchAll(
            /<(?:script[^>]*src|link[^>]*rel="modulepreload"[^>]*href)="\/([^"]+\.js)"/g,
        ),
    ];
    let bytes = [...new Set(scripts.map((match) => match[1]))].reduce(
        (sum, file) => sum + size(file),
        0,
    );
    // index.html preloads one language, picked on the phone: count the largest it can pick.
    const languages = [...html.matchAll(/"\/(assets\/(?:en|id)-[^"]+\.js)"/g)].map(
        (match) => match[1],
    );
    bytes += Math.max(0, ...languages.map(size));

    const kb = Math.round(bytes / 102.4) / 10;
    writeFileSync(`${dist}/first-screen.json`, JSON.stringify({ kb }));
    const over = kb > BUDGET_KB[app];
    failed ||= over;
    const base = await bases[app];
    const diff = base === null ? null : kb - base;
    const change = diff === null ? "" : ` (${diff >= 0 ? "+" : ""}${diff.toFixed(1)})`;
    rows.push(
        `| ${app} | ${kb.toFixed(1)} KB${change} | ${BUDGET_KB[app]} KB | ${over ? "❌ over" : "✅"} |`,
    );
}

// The heading comes from the PR comment's template (.github/actions/report).
const report = [
    "JavaScript the first screen loads, gzip.",
    "",
    "| App | Size | Budget | |",
    "| --- | --- | --- | --- |",
    ...rows,
].join("\n");
console.log(report);
if (process.env.BUNDLE_REPORT) writeFileSync(process.env.BUNDLE_REPORT, report);
if (failed) process.exit(1);

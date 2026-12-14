// Writes packages/chat/emoji/short.json, the picker's list (task 110): the smileys, the hearts, and a few more, with
// Slack's names. Run by hand (`pnpm emoji`) and commit the result.
import { existsSync, writeFileSync } from "node:fs";
import { createRequire } from "node:module";
import { dirname, join } from "node:path";

import { twemojiCode } from "../packages/chat/emoji/code.ts";

const EMOJIBASE = "https://cdn.jsdelivr.net/npm/emojibase-data@16.0.3";
// The set we draw (@twemoji/svg 15.0.0) knows emoji up to version 15.
const NEWEST = 15;
const MORE = ["👍", "✅", "🙏", "👏", "🔥", "🎉", "🍵", "🧋"];

const get = async (path) => {
    const res = await fetch(`${EMOJIBASE}/${path}`);
    if (!res.ok) throw new Error(`${path}: ${res.status}`);
    return res.json();
};
const [data, meta, slack] = await Promise.all([
    get("en/data.json"),
    get("meta/groups.json"),
    get("en/shortcodes/iamcal.json"),
]);

const require = createRequire(new URL("../packages/config/package.json", import.meta.url));
const svg = dirname(require.resolve("@twemoji/svg/package.json"));

const names = (e) => {
    const n = slack[e.hexcode];
    if (!n) throw new Error(`no name for ${e.emoji}`);
    return Array.isArray(n) ? n : [n];
};
const entry = (e, g) => {
    if (!existsSync(join(svg, `${twemojiCode(e.emoji)}.svg`)))
        throw new Error(`no picture for ${e.emoji}`);
    return { e: e.emoji, n: names(e), g };
};

const subgroup = (e) => meta.subgroups[e.subgroup];
// As a keyboard sends it: no U+FE0F after a character that is already an emoji by itself (👍, not 👍️).
const known = data
    .filter((e) => e.version <= NEWEST)
    .map((e) => ({ ...e, emoji: e.emoji.replace(/(\p{Emoji_Presentation})\uFE0F/gu, "$1") }));
const smileys = known.filter(
    (e) => e.group === 0 && subgroup(e) !== "heart" && subgroup(e) !== "emotion",
);
const hearts = known.filter((e) => e.group === 0 && subgroup(e) === "heart");
const more = MORE.map((m) => {
    const e = known.find((k) => k.emoji === m);
    if (!e) throw new Error(`unknown ${m}`);
    return e;
});

const list = [
    ...smileys.map((e) => entry(e, "smileys")),
    ...hearts.map((e) => entry(e, "hearts")),
    ...more.map((e) => entry(e, "more")),
];
writeFileSync(
    new URL("../packages/chat/emoji/short.json", import.meta.url),
    `${JSON.stringify(list)}\n`,
);
console.log(`short.json: ${list.length} emoji`);

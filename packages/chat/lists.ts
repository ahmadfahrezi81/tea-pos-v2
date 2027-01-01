import { plainText } from "./marks";

/** One line of a list as typed: "-", "*" or "•" becomes a dot, a number stays the number typed. */
type ListItem = { marker: string; depth: number; text: string; gap: boolean };
/** A message in pieces; `gap` is an empty line before one. */
export type Block =
    | { kind: "text"; text: string; gap: boolean }
    | { kind: "list"; items: ListItem[]; gap: boolean }
    | { kind: "quote"; text: string; gap: boolean };

const ITEM = /^([ \t]*)(?:([-*•◦▪])|(\d{1,3}[.)]))[ \t]+(\S.*)$/;
const DOTS = ["•", "◦", "▪"];
const QUOTE = /^>(?: (.*))?$/;

/** Splits a message into text, lists and quotes ("> "), as Slack and WhatsApp do. Deeper spaces make a sub-list. */
export function splitLists(text: string): Block[] {
    const blocks: Block[] = [];
    // The spaces before each level of the list being read.
    let levels: number[] = [];
    let gap = false;
    for (const line of text.split("\n")) {
        if (!line.trim()) {
            gap = blocks.length > 0;
            continue;
        }
        const last = blocks.at(-1);
        const quote = QUOTE.exec(line);
        if (quote) {
            const quoted = quote[1] ?? "";
            if (last?.kind === "quote" && !gap) last.text += "\n" + quoted;
            else blocks.push({ kind: "quote", text: quoted, gap });
            gap = false;
            continue;
        }
        const hit = ITEM.exec(line);
        if (hit) {
            const spaces = hit[1]!.replaceAll("\t", "    ").length;
            const list = last?.kind === "list" ? last : undefined;
            if (!list) levels = [];
            while (levels.length > 1 && spaces < levels.at(-1)!) levels.pop();
            if (!levels.length || (spaces > levels.at(-1)! && levels.length < DOTS.length))
                levels.push(spaces);
            const depth = levels.length - 1;
            const marker = hit[3] ?? DOTS[depth]!;
            const item = { marker, depth, text: hit[4]!, gap: !!list && gap };
            if (list) list.items.push(item);
            else blocks.push({ kind: "list", items: [item], gap });
        } else if (last?.kind === "text") last.text += (gap ? "\n\n" : "\n") + line;
        else blocks.push({ kind: "text", text: line, gap });
        gap = false;
    }
    return blocks;
}

const odd = (text: string, mark: string) => text.split(mark).length % 2 === 0;

/** A paragraph's sentences and lines, each with the space after it; bold and code are never cut in two. */
export function sentencesIn(text: string): string[] {
    const out: string[] = [];
    let now = "";
    for (const [i, s] of text.split(/([.!?…]\s+|\n+)/).entries()) {
        now += s;
        // Every second piece is what ends a sentence.
        if (i % 2 === 0 || odd(now, "*") || odd(now, "`")) continue;
        out.push(now);
        now = "";
    }
    if (now) out.push(now);
    return out;
}

// "Rent: Rp 3.500.000", "Kedai A: 62 cups, not closed": a name, an amount, what is said about it.
const AMOUNT =
    /^([^:]{1,40}): ([-−+]?Rp\s?\d[\d.]*|[-−+]?\d[\d.,]*%?(?: \p{L}+)?)(?:(?:, | (?=[(—–]))(.+))?$/u;

/** A list where every line is a name and its amount, to line the amounts up; undefined for any other. */
export function amountsIn(items: ListItem[]) {
    if (items.length < 2) return undefined;
    const rows = items.map((i) => {
        const hit = DOTS.includes(i.marker) ? AMOUNT.exec(plainText(i.text)) : null;
        return hit && { depth: i.depth, name: hit[1]!, amount: hit[2]!, note: hit[3] };
    });
    return rows.every((r) => r !== null) ? rows : undefined;
}

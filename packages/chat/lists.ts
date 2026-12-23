/** One line of a list as typed: "-", "*" or "•" becomes a dot, a number stays the number typed. */
type ListItem = { marker: string; depth: number; text: string; gap: boolean };
/** A message in pieces; `gap` is an empty line before one. */
export type Block =
    | { kind: "text"; text: string; gap: boolean }
    | { kind: "list"; items: ListItem[]; gap: boolean };

const ITEM = /^([ \t]*)(?:([-*•◦▪])|(\d{1,3}[.)]))[ \t]+(\S.*)$/;
const DOTS = ["•", "◦", "▪"];

/** Splits a message into text and lists, as Slack and WhatsApp do. Deeper spaces make a sub-list. */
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
        const hit = ITEM.exec(line);
        const last = blocks.at(-1);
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

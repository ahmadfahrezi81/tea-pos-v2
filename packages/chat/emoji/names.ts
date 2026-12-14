import SHORT from "./short.json";

export { SHORT };

/** The picker's emoji whose names hold `text`, those starting with it first (RFC item 8: the short list). */
export function matching(text: string, n = Infinity): (typeof SHORT)[number][] {
    const q = text.toLowerCase().replaceAll(" ", "_");
    const starts: typeof SHORT = [];
    const inside: typeof SHORT = [];
    for (const x of SHORT) {
        if (x.n.some((name) => name.startsWith(q))) starts.push(x);
        else if (x.n.some((name) => name.includes(q))) inside.push(x);
    }
    return [...starts, ...inside].slice(0, n);
}

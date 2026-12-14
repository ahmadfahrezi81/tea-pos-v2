import SHORT from "./short.json";

export { SHORT };

/** The picker's emoji whose names match, those starting with it first (RFC item 8: the short list). */
export function matching(text: string, n = Infinity): string[] {
    const q = text.toLowerCase().replaceAll(" ", "_");
    const starts = SHORT.filter((x) => x.n.some((name) => name.startsWith(q)));
    const inside = SHORT.filter((x) => !starts.includes(x) && x.n.some((name) => name.includes(q)));
    return [...starts, ...inside].slice(0, n).map((x) => x.e);
}

/** The emoji with exactly this name (`:tea:` typed in full), if any. */
export const named = (name: string) => SHORT.find((x) => x.n.includes(name.toLowerCase()))?.e;

const KEY = "tea-pos:emoji-used";
/** Until a phone has counted six of its own: the reactions chat had before (task 068d). */
const FIRST = ["👍", "❤️", "😂", "😮", "😢", "✅"];

function counts(): Record<string, number> {
    try {
        return JSON.parse(localStorage.getItem(KEY) ?? "{}") as Record<string, number>;
    } catch {
        return {};
    }
}

/** Counts a pick, on this phone only (RFC item 2: no migration, no request). */
export function noteUsed(emoji: string) {
    const c = counts();
    c[emoji] = (c[emoji] ?? 0) + 1;
    try {
        localStorage.setItem(KEY, JSON.stringify(c));
    } catch {
        // Full or blocked storage: the row keeps its order.
    }
}

/** The most used first, topped up with the first six; `n` of them. */
export function mostUsed(n: number): string[] {
    const c = counts();
    const mine = Object.keys(c).sort((a, b) => c[b]! - c[a]!);
    return [...new Set([...mine, ...FIRST])].slice(0, n);
}

/**
 * What the words before the caret ask for: a name after an @, or an emoji after a :.
 */

/** The piece just before the caret that could be asking for a name or an emoji; "" when none. */
export const askingAt = (text: string, caret: number) =>
    /(?:^|\s)[@:][^@\n]{0,30}$/.exec(text.slice(0, caret))?.[0] ?? "";

/** The name being typed after an @, up to the caret; undefined once a full name and a space follow it. */
export function askedName(before: string, names: string[]): string | undefined {
    const asked = /(?:^|\s)@([^@\n]{0,30})$/.exec(before)?.[1];
    if (asked === undefined) return undefined;
    const lower = asked.toLowerCase();
    const all = names.map((n) => n.toLowerCase());
    // A picked mention ("@Budi Santoso ") and words after it: no longer asking, unless a longer
    // name could still be typed ("@Budi S" for Budi Santoso when there is also a Budi).
    if (all.some((n) => lower.startsWith(`${n} `)) && !all.some((n) => n.startsWith(lower)))
        return undefined;
    return asked;
}

/** What tags the Assistant in VIP, as Go reads it (domain.TagsAssistant); the first is what a pick writes. */
export const ASSISTANT_TAGS = ["Assistant", "assistant", "Asisten", "asisten"];

const escape = (s: string) => s.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");

/** Every @ and one of the names after it, the longest that fits. */
export function mentionsOf(names: string[]) {
    const all = [...new Set(names)].filter(Boolean).sort((a, b) => b.length - a.length);
    return all.length ? new RegExp(`@(${all.map(escape).join("|")})`, "g") : null;
}

/** The names, wherever a text says them, the longest that fits. */
export function namedIn(names: string[]) {
    const all = [...new Set(names)].filter(Boolean).sort((a, b) => b.length - a.length);
    return all.length ? new RegExp(all.map(escape).join("|"), "g") : null;
}

/** The picked stores a text still names, each once. */
export function storesIn<P extends Person>(text: string, picked: P[]): P[] {
    const said = new Set(text.match(namedIn(picked.map((p) => p.name)) ?? /$^/));
    return picked.filter(
        (p, i) => said.has(p.name) && picked.findIndex((x) => x.id === p.id) === i,
    );
}

interface Person {
    id: string;
    name: string;
}

/**
 * Whom a text tags. A name only one person has needs no picking; of people with one name, those
 * picked last from the list, as many as the text names.
 */
export function taggedIn<P extends Person>(text: string, people: P[], picked: P[]): P[] {
    const known = [...people, ...picked.filter((p) => !people.some((x) => x.id === p.id))];
    const re = mentionsOf(known.map((p) => p.name));
    const times = new Map<string, number>();
    for (const [, name] of re ? text.matchAll(re) : [])
        times.set(name!, (times.get(name!) ?? 0) + 1);
    return [...times].flatMap(([name, n]) => {
        const all = known.filter((p) => p.name === name);
        if (all.length === 1) return all;
        const ids = picked.filter((p) => p.name === name).slice(-n);
        return all.filter((p) => ids.some((x) => x.id === p.id));
    });
}

/** The emoji name being typed after a :, two letters or more, as Slack. */
export const askedEmoji = (before: string): string | undefined =>
    /(?:^|\s):([a-z0-9_+-]{2,30})$/i.exec(before)?.[1];

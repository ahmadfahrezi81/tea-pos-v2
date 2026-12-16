/**
 * What the words before the caret ask for: a name after an @, or an emoji after a :.
 */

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

/** The emoji name being typed after a :, two letters or more, as Slack. */
export const askedEmoji = (before: string): string | undefined =>
    /(?:^|\s):([a-z0-9_+-]{2,30})$/i.exec(before)?.[1];

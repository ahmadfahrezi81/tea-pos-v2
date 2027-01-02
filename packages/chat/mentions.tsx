import type { ReactNode } from "react";

import { mentionsOf, namedIn } from "./asking";
import { withEmoji } from "./emoji/Twemoji";

/** A name in the box: a tint behind the phone's own letters, so none moves away from the caret. */
export const LIT_IN_BOX = "rounded bg-brand/20";

function withStores(text: string, stores: string[], inBox: boolean, from: number): ReactNode {
    const words = (s: string, at: number) => (inBox ? s : withEmoji(s, `t${from + at}`));
    const re = namedIn(stores);
    if (!re) return words(text, 0);
    const out: ReactNode[] = [];
    let last = 0;
    for (const hit of text.matchAll(re)) {
        if (hit.index > last) out.push(words(text.slice(last, hit.index), last));
        out.push(
            <span
                key={`s${from + hit.index}`}
                className={inBox ? LIT_IN_BOX : "font-semibold text-brand"}
            >
                {hit[0]}
            </span>,
        );
        last = hit.index + hit[0].length;
    }
    if (!last) return words(text, 0);
    if (last < text.length) out.push(words(text.slice(last), last));
    return out;
}

/**
 * A message's text with its @mentions lit (RFC: mentions are highlighted on the phone only):
 * `@` and a member's full name, or `@everyone`, as it looked typed in the box. Outside the box,
 * emoji are drawn from our set; in it they stay the phone's own, so the caret lines up. Plain text
 * when the box has nothing to light.
 */
export function withMentions(
    text: string,
    names: string[],
    inBox = false,
    me = "",
    /** Stores picked from the Assistant's list, lit where the text names them (no @). */
    stores: string[] = [],
): ReactNode {
    const re = mentionsOf([...names, "everyone"]);
    const plain = (s: string, key: number) => withStores(s, stores, inBox, key);
    if (!re || !text.includes("@")) return plain(text, 0);
    const out: ReactNode[] = [];
    let last = 0;
    for (const hit of text.matchAll(re)) {
        const at = hit.index ?? 0;
        if (at > last) out.push(plain(text.slice(last, at), last));
        const who = hit[1]!;
        out.push(
            <span
                key={at}
                className={
                    inBox
                        ? LIT_IN_BOX
                        : // Me (or everyone): yellow behind it, as Slack (task 079).
                          who === me || who === "everyone"
                          ? "rounded bg-amber-200 px-0.5 font-semibold text-gray-900"
                          : "font-semibold text-brand"
                }
            >
                @{who}
            </span>,
        );
        last = at + hit[0].length;
    }
    if (!last) return plain(text, 0);
    if (last < text.length) out.push(plain(text.slice(last), last));
    return out;
}

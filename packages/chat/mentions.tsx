import { Fragment, type ReactNode } from "react";

import { withEmoji } from "./emoji/Emoji";

/**
 * A message's text with its @mentions lit (RFC: mentions are highlighted on the phone only):
 * `@` and a member's full name, or `@everyone`, as it looked typed in the box. Outside the box,
 * emoji are drawn from our set; in it they stay the phone's own, so the caret lines up.
 */
export function withMentions(text: string, names: string[], inBox = false, me = ""): ReactNode {
    const all = [...new Set([...names, "everyone"])]
        .filter(Boolean)
        .sort((a, b) => b.length - a.length);
    const plain = (s: string, key: number) =>
        inBox ? s : <Fragment key={`t${key}`}>{withEmoji(s)}</Fragment>;
    if (!text.includes("@") || all.length === 0) return plain(text, 0);
    const escape = (s: string) => s.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
    const re = new RegExp(`@(${all.map(escape).join("|")})`, "g");
    const out: ReactNode[] = [];
    let last = 0;
    for (const hit of text.matchAll(re)) {
        const at = hit.index ?? 0;
        if (at > last) out.push(plain(text.slice(last, at), last));
        const who = hit[1]!;
        out.push(
            <span
                key={at}
                // The name in the brand green, bold. In the box a stroke instead of weight, so
                // no letter moves away from the caret.
                className={
                    inBox
                        ? "text-brand [-webkit-text-stroke:0.7px_currentColor]"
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
    if (last < text.length) out.push(plain(text.slice(last), last));
    return out;
}

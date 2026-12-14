import { Fragment, useState, type ReactNode } from "react";

import { drawn, emojiUrl, mayHaveEmoji } from "./code";

/**
 * One emoji from our set (Twemoji, task 110), the same on every phone; the phone's own if the
 * picture fails. Not `@tea-pos/ui/Emoji`, the Fluent pictures the screens use for a mood.
 */
export function Twemoji({
    e,
    className = "size-[1.2em]",
    lazy,
}: {
    e: string;
    className?: string;
    /** Fetched only once scrolled near (the picker's long grid). */
    lazy?: boolean;
}) {
    const [failed, setFailed] = useState(false);
    if (failed) return e;
    return (
        <img
            src={emojiUrl(e)}
            alt={e}
            draggable={false}
            decoding="async"
            loading={lazy ? "lazy" : undefined}
            onError={() => setFailed(true)}
            // Its size kept while it loads, so the text never jumps.
            className={`inline-block align-[-0.2em] ${className}`}
        />
    );
}

let graphemes: Intl.Segmenter | undefined;

/** Text with each emoji drawn from our set; text without one comes back as it was. `key` for a list. */
export function withEmoji(text: string, key?: string | number): ReactNode {
    if (!mayHaveEmoji(text) || typeof Intl.Segmenter !== "function") return text;
    graphemes ??= new Intl.Segmenter(undefined, { granularity: "grapheme" });
    const out: ReactNode[] = [];
    let plain = "";
    for (const { segment, index } of graphemes.segment(text)) {
        if (!drawn(segment)) {
            plain += segment;
            continue;
        }
        if (plain) out.push(plain);
        plain = "";
        out.push(<Twemoji key={index} e={segment} />);
    }
    if (plain) out.push(plain);
    return key === undefined ? out : <Fragment key={key}>{out}</Fragment>;
}

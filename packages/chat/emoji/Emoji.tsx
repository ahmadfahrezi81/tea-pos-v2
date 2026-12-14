import { useState, type ReactNode } from "react";

import { drawn, mayHaveEmoji, twemojiCode } from "./code";

/** One emoji from our set (Twemoji), the same on every phone; the phone's own if the picture fails. */
export function Emoji({ e, className = "size-[1.2em]" }: { e: string; className?: string }) {
    const [failed, setFailed] = useState(false);
    if (failed) return e;
    return (
        <img
            src={`/emoji/${twemojiCode(e)}.svg`}
            alt={e}
            draggable={false}
            decoding="async"
            onError={() => setFailed(true)}
            // Its size kept while it loads, so the text never jumps.
            className={`inline-block align-[-0.2em] ${className}`}
        />
    );
}

let graphemes: Intl.Segmenter | undefined;

/** Text with each emoji drawn from our set; text without one comes back as it was. */
export function withEmoji(text: string): ReactNode {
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
        out.push(<Emoji key={index} e={segment} />);
    }
    if (plain) out.push(plain);
    return out;
}

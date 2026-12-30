/** A line in pieces, as WhatsApp's marks: *bold* (or **bold**), `code`, a web link. */
export type Mark = { kind: "text" | "bold" | "code" | "link"; text: string };

// A star counts only around whole words: "2*3*4", "promo*" and "* a *" stay as typed. The character
// before is taken along instead of looked back at, which older phones can't read.
const MARKS =
    /(^|[^\p{L}\p{N}*`])(?:(\*\*?)([^\s*](?:[^*\n]*[^\s*])?)\2(?![\p{L}\p{N}*])|`([^`\n]+)`(?!`))|(https?:\/\/[^\s<>"]+)/gu;
const QUOTED = /^>(?: |$)/gm;

export function marksIn(text: string): Mark[] {
    const out: Mark[] = [];
    let last = 0;
    const add = (kind: Mark["kind"], s: string) => {
        if (s) out.push({ kind, text: s });
    };
    for (const hit of text.matchAll(MARKS)) {
        const [all, before = "", , bold, code, url] = hit;
        add("text", text.slice(last, hit.index) + before);
        last = hit.index + all.length;
        if (url) {
            const link = url.replace(/[.,!?;:)'*]+$/, "");
            add("link", link);
            last -= url.length - link.length;
        } else add(bold ? "bold" : "code", bold ?? code ?? "");
    }
    add("text", text.slice(last));
    return out;
}

/** The words without their marks: a list's one line, a quote, a search hit. */
export const plainText = (text: string) =>
    marksIn(text.replace(QUOTED, ""))
        .map((m) => m.text)
        .join("");

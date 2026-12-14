const SKIN = /[\u{1F3FB}-\u{1F3FF}]/u;
const PICTURE = /\p{Extended_Pictographic}|\p{Regional_Indicator}|⃣/u;
const AS_EMOJI = /\p{Emoji_Presentation}|️/u;

declare const __EMOJI_VERSION__: string;

/** Twemoji's file name for an emoji: its code points, without U+FE0F unless joined by U+200D. */
export function twemojiCode(emoji: string): string {
    const s = emoji.includes("‍") ? emoji : emoji.replaceAll("️", "");
    return [...s].map((c) => c.codePointAt(0)!.toString(16)).join("-");
}

/** Where an emoji's picture is: under the set's version, so a newer set never shows an old picture. */
export const emojiUrl = (emoji: string) => `/emoji/${__EMOJI_VERSION__}/${twemojiCode(emoji)}.svg`;

/**
 * Whether one character, as the reader sees it, is an emoji we draw: a picture shown as an emoji
 * (not © or ↔ as plain text). Skin tones are left to the phone (RFC item 8).
 */
export function drawn(grapheme: string): boolean {
    return PICTURE.test(grapheme) && AS_EMOJI.test(grapheme) && !SKIN.test(grapheme);
}

/** A cheap first look: text with no emoji at all is left alone. */
export const mayHaveEmoji = (text: string) => AS_EMOJI.test(text);

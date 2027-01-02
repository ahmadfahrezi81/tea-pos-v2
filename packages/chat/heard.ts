/** One answer from Soniox. */
export interface Answer {
    tokens?: { text: string; is_final: boolean }[];
    finished?: boolean;
    error_code?: number;
    error_type?: string;
}

/** What Soniox has heard: final words come once and stay, the rest is replaced by each answer. */
export function createHeard() {
    let sure = "";
    let maybe = "";
    return {
        add({ tokens = [] }: Answer) {
            maybe = "";
            for (const { text, is_final } of tokens) {
                // Its own marks, such as <end>, are not words.
                if (/^<\w+>$/.test(text)) continue;
                if (is_final) sure += text;
                else maybe += text;
            }
        },
        text: () => (sure + maybe).trim(),
    };
}

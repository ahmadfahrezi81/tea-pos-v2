import type { Locale } from "@tea-pos/i18n";

/** One release's "For users" lines (the release skill writes whats-new.json). */
export interface WhatsNewEntry {
    /** The release's version, e.g. 2026.11.1: newest first in the file. */
    version: string;
    date: string;
    apps: string[];
    lines: Record<Locale, string[]>;
}

/** The entries themselves, loaded only when the screen opens. */
export async function loadWhatsNew(app: string): Promise<WhatsNewEntry[]> {
    const { default: all } = await import("../whats-new.json");
    return (all as WhatsNewEntry[]).filter((e) => e.apps.includes(app));
}

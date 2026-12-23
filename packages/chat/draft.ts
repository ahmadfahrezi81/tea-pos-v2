import { isLeaving } from "@tea-pos/api-client/leave";

/** What was typed in a chat or a thread and not sent, kept on the phone (task 108), as Slack and WhatsApp do. */
export const draftKey = (me: string, channel: string, thread?: string) =>
    `tea-pos:chat-draft:${me}:${channel}:${thread ?? ""}`;

export function readDraft(key: string): string {
    try {
        return localStorage.getItem(key) ?? "";
    } catch {
        return "";
    }
}

export function saveDraft(key: string, text: string) {
    if (isLeaving()) return;
    try {
        if (text.trim()) localStorage.setItem(key, text);
        else localStorage.removeItem(key);
    } catch {
        // Storage full or off: the draft just isn't kept.
    }
}

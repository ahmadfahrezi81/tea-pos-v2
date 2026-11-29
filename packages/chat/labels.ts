import type { ChatChannel } from "@tea-pos/api-client/chat";
import { formatDate, formatTime, localDate } from "@tea-pos/format";
import type { Locale, MessageKey } from "@tea-pos/i18n";
import { Bell, Crown, Globe, Store, Users, type LucideIcon } from "lucide-react";

type Kind = ChatChannel["kind"];

/** A channel's name: a store's or a group's own, else the kind's, in the reader's language. */
export function channelName(c: { kind: Kind; name?: string }, t: (key: MessageKey) => string) {
    if (c.name) return c.name;
    const key: Partial<Record<Kind, MessageKey>> = {
        general: "chat.general",
        admin: "chat.admin",
        personal: "chat.personal",
    };
    return key[c.kind] ? t(key[c.kind]!) : "";
}

export const KIND_ICON: Record<Kind, LucideIcon> = {
    general: Globe,
    // The Store tab's shop: stores have no picture of their own (task 079).
    store: Store,
    group: Users,
    admin: Crown,
    personal: Bell,
};

/** A message's time on a list: the time today, else the day. */
export function listTime(at: string, locale: Locale): string {
    return localDate(at) === localDate() ? formatTime(at, locale) : formatDate(at, locale);
}

/** The six reactions (RFC: Chat (v2)); Go refuses any other. */
export const EMOJI = ["👍", "❤️", "😂", "😮", "😢", "✅"] as const;

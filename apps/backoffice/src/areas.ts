import type { MessageKey } from "@tea-pos/i18n";
import { CalendarCheck, DollarSign, UsersRound, Zap, type LucideIcon } from "lucide-react";

interface Area {
    path: "automations" | "pay" | "uac" | "tasks";
    labelKey: MessageKey;
    icon: LucideIcon;
}

/** What the app sends by itself: first on Home for admins, the last of More's first card for everyone. */
export const AUTOMATIONS: Area = { path: "automations", labelKey: "nav.automations", icon: Zap };

/** The daily areas outside the footer: chips on Home, rows on top of More; each opens full screen, with back. */
export const AREAS: Area[] = [
    { path: "pay", labelKey: "nav.pay", icon: DollarSign },
    { path: "uac", labelKey: "nav.uac", icon: UsersRound },
    { path: "tasks", labelKey: "nav.tasks", icon: CalendarCheck },
];

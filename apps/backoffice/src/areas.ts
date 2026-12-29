import type { MessageKey } from "@tea-pos/i18n";
import { CalendarCheck, DollarSign, UsersRound, type LucideIcon } from "lucide-react";

/** The daily areas outside the footer: chips on Home, rows on top of More; each opens full screen, with back. */
export const AREAS: {
    path: "tasks" | "pay" | "uac";
    labelKey: MessageKey;
    icon: LucideIcon;
}[] = [
    { path: "tasks", labelKey: "nav.tasks", icon: CalendarCheck },
    { path: "pay", labelKey: "nav.pay", icon: DollarSign },
    { path: "uac", labelKey: "nav.uac", icon: UsersRound },
];

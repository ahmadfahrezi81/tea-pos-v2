import type { MessageKey } from "@tea-pos/i18n";
import { CalendarCheck, DollarSign, Store, UsersRound, type LucideIcon } from "lucide-react";

/** The areas outside the footer: tiles on Home, rows on top of More; each opens full screen, with back. */
export const AREAS: {
    path: "tasks" | "stores" | "pay" | "uac";
    labelKey: MessageKey;
    icon: LucideIcon;
}[] = [
    { path: "tasks", labelKey: "nav.tasks", icon: CalendarCheck },
    { path: "stores", labelKey: "store.title", icon: Store },
    { path: "pay", labelKey: "nav.pay", icon: DollarSign },
    { path: "uac", labelKey: "nav.uac", icon: UsersRound },
];

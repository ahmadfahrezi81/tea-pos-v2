import type { MessageKey } from "@tea-pos/i18n";
import { DollarSign, Package, Store, UsersRound, type LucideIcon } from "lucide-react";

/** The areas outside the footer: tiles on Home, rows on top of More; each opens full screen, with back. */
export const AREAS: {
    path: "stores" | "pay" | "uac" | "supply";
    labelKey: MessageKey;
    icon: LucideIcon;
}[] = [
    { path: "stores", labelKey: "store.title", icon: Store },
    { path: "pay", labelKey: "nav.pay", icon: DollarSign },
    { path: "uac", labelKey: "nav.uac", icon: UsersRound },
    { path: "supply", labelKey: "nav.supply", icon: Package },
];

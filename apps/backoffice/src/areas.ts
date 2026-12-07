import type { MessageKey } from "@tea-pos/i18n";
import { DollarSign, Package, UsersRound, type LucideIcon } from "lucide-react";

/** The areas outside the footer: tiles on Home, rows on top of More; each opens full screen, with back. */
export const AREAS: { path: "pay" | "uac" | "supply"; labelKey: MessageKey; icon: LucideIcon }[] = [
    { path: "pay", labelKey: "nav.pay", icon: DollarSign },
    { path: "uac", labelKey: "nav.uac", icon: UsersRound },
    { path: "supply", labelKey: "nav.supply", icon: Package },
];

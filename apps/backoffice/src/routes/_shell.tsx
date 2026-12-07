import { createFileRoute } from "@tanstack/react-router";
import { shellRoute } from "@tea-pos/shell/ShellLayout";
import {
    DollarSign,
    House,
    Landmark,
    MessagesSquare,
    Package,
    Store,
    UsersRound,
} from "lucide-react";

// Home, Stores, Finance, Chats in the footer; Pay, People and Supply in More's sheet.
export const Route = createFileRoute("/_shell")(
    shellRoute([
        { path: "home", labelKey: "nav.home", icon: House },
        { path: "store", labelKey: "store.title", icon: Store },
        { path: "finance", labelKey: "nav.finance", icon: Landmark },
        { path: "supply", labelKey: "nav.supply", icon: Package },
        { path: "chats", labelKey: "nav.chats", icon: MessagesSquare, chat: true },
        { path: "pay", labelKey: "nav.pay", icon: DollarSign, sheet: true },
        { path: "uac", labelKey: "nav.uac", icon: UsersRound, sheet: true },
    ]),
);

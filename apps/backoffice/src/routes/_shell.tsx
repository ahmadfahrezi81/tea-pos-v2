import { createFileRoute } from "@tanstack/react-router";
import { shellRoute } from "@tea-pos/shell/ShellLayout";
import { Landmark, LayoutDashboard, MessagesSquare, Package } from "lucide-react";

// Home, Supply, Finance, Chats; Tasks (with its calendar), Stores, Pay and People open from Home's tiles and More's rows.
export const Route = createFileRoute("/_shell")(
    shellRoute([
        { path: "home", labelKey: "nav.home", icon: LayoutDashboard },
        { path: "supply", labelKey: "nav.supply", icon: Package },
        { path: "finance", labelKey: "nav.finance", icon: Landmark },
        { path: "chats", labelKey: "nav.chats", icon: MessagesSquare, chat: true },
    ]),
);

import { createFileRoute } from "@tanstack/react-router";
import { shellRoute } from "@tea-pos/shell/ShellLayout";
import { LayoutDashboard, Landmark, MessagesSquare, Store } from "lucide-react";

// Home, Stores, Finance, Chats; Pay, People and Supply open from Home's tiles and More's rows.
export const Route = createFileRoute("/_shell")(
    shellRoute([
        { path: "home", labelKey: "nav.home", icon: LayoutDashboard },
        { path: "store", labelKey: "store.title", icon: Store },
        { path: "finance", labelKey: "nav.finance", icon: Landmark },
        { path: "chats", labelKey: "nav.chats", icon: MessagesSquare, chat: true },
    ]),
);

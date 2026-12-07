import { createFileRoute } from "@tanstack/react-router";
import { shellRoute } from "@tea-pos/shell/ShellLayout";
import { CalendarCheck, Landmark, LayoutDashboard, MessagesSquare } from "lucide-react";

// Home, Tasks (with its calendar), Finance, Chats; Stores, Pay, People and Supply open from Home's tiles and More's rows.
export const Route = createFileRoute("/_shell")(
    shellRoute([
        { path: "home", labelKey: "nav.home", icon: LayoutDashboard },
        { path: "tasks", labelKey: "nav.tasks", icon: CalendarCheck },
        { path: "finance", labelKey: "nav.finance", icon: Landmark },
        { path: "chats", labelKey: "nav.chats", icon: MessagesSquare, chat: true },
    ]),
);

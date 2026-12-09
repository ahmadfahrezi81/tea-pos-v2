import { createFileRoute } from "@tanstack/react-router";
import { shellRoute } from "@tea-pos/shell/ShellLayout";
import { Banknote, ChefHat, MessagesSquare, Package } from "lucide-react";

// The RFC's footer; Supply and Cash show Under development until their steps. More is added by the shell.
export const Route = createFileRoute("/_shell")(
    shellRoute([
        { path: "cook", labelKey: "nav.cook", icon: ChefHat },
        { path: "supply", labelKey: "nav.supply", icon: Package },
        { path: "cash", labelKey: "nav.cash", icon: Banknote },
        { path: "chats", labelKey: "nav.chats", icon: MessagesSquare, chat: true },
    ]),
);

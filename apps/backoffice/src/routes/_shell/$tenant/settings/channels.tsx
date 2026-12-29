import { loadArea } from "@tea-pos/i18n";
import ManageScreen from "@tea-pos/chat/ManageScreen";
import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/_shell/$tenant/settings/channels")({
    // "more" and "supply" hold words a last message may use.
    loader: () =>
        Promise.all([loadArea("chat"), loadArea("pay"), loadArea("more"), loadArea("supply")]),
    staticData: { shell: { titleKey: "pay.chatChannels", parent: ".." } },
    component: ManageScreen,
});

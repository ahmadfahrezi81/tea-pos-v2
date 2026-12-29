import { loadArea } from "@tea-pos/i18n";
import AssistantScreen from "@tea-pos/chat/AssistantScreen";
import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/_shell/$tenant/chats/assistant")({
    staticData: {
        shell: { titleKey: "nav.chats", parent: "..", scrollPaddingBottom: "pb-2", white: true },
    },
    loader: () => Promise.all([loadArea("chat"), loadArea("supply")]),
    component: AssistantScreen,
});

import { loadArea } from "@tea-pos/i18n";
import AssistantCardScreen from "@tea-pos/chat/AssistantCardScreen";
import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/_shell/$tenant/chats/assistant_/card/$cardId")({
    staticData: { shell: { titleKey: "chat.linkWaiting", parent: "../.." } },
    loader: () => loadArea("chat"),
    component: function Screen() {
        return <AssistantCardScreen id={Route.useParams().cardId} />;
    },
});

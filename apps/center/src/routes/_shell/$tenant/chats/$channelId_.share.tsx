import { loadArea } from "@tea-pos/i18n";
import { ShareScreen, shareSearch } from "@tea-pos/chat/ShareScreen";
import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/_shell/$tenant/chats/$channelId_/share")({
    validateSearch: shareSearch,
    staticData: { shell: { titleKey: "chat.shareTo", parent: ".." } },
    loader: () => loadArea("chat"),
    component: function Screen() {
        return <ShareScreen channelId={Route.useParams().channelId} search={Route.useSearch()} />;
    },
});

import { loadArea } from "@tea-pos/i18n";
import ChannelSearch from "@tea-pos/chat/ChannelSearchScreen";
import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/_shell/$tenant/chats/$channelId_/search")({
    staticData: { shell: { titleKey: "shell.search", parent: ".." } },
    loader: () => loadArea("chat"),
    component: function Screen() {
        return <ChannelSearch channelId={Route.useParams().channelId} />;
    },
});

import { loadArea } from "@tea-pos/i18n";
import { ChannelName } from "@tea-pos/chat/ChannelInfoScreen";
import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/_shell/$tenant/chats/$channelId_/name")({
    staticData: { shell: { titleKey: "chat.rename", parent: "../info" } },
    loader: () => loadArea("chat"),
    component: function Screen() {
        return <ChannelName channelId={Route.useParams().channelId} />;
    },
});

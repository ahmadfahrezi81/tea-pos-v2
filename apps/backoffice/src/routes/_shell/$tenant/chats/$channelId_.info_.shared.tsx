import { loadArea } from "@tea-pos/i18n";
import { ChannelShared } from "@tea-pos/chat/ChannelInfoScreen";
import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/_shell/$tenant/chats/$channelId_/info_/shared")({
    staticData: { shell: { titleKey: "chat.shared", parent: ".." } },
    loader: () => loadArea("chat"),
    component: function Screen() {
        return <ChannelShared channelId={Route.useParams().channelId} />;
    },
});

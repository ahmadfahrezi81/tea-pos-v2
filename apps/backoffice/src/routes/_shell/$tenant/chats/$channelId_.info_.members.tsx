import { loadArea } from "@tea-pos/i18n";
import { ChannelMembers } from "@tea-pos/chat/ChannelInfoScreen";
import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/_shell/$tenant/chats/$channelId_/info_/members")({
    staticData: { shell: { titleKey: "chat.members", parent: ".." } },
    loader: () => loadArea("chat"),
    component: function Screen() {
        return <ChannelMembers channelId={Route.useParams().channelId} />;
    },
});

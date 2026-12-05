import { loadArea } from "@tea-pos/i18n";
import { ChannelPhotos } from "@tea-pos/chat/ChannelInfoScreen";
import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/_shell/$tenant/chats/$channelId_/info_/photos")({
    staticData: { shell: { titleKey: "chat.photos", parent: ".." } },
    loader: () => loadArea("chat"),
    component: function Screen() {
        return <ChannelPhotos channelId={Route.useParams().channelId} />;
    },
});

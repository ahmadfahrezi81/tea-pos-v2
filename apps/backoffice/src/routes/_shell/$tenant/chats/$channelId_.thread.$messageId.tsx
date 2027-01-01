import { loadArea } from "@tea-pos/i18n";
import ChannelScreen from "@tea-pos/chat/ChannelScreen";
import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/_shell/$tenant/chats/$channelId_/thread/$messageId")({
    staticData: {
        shell: {
            titleKey: "chat.thread",
            parent: "../..",
            scrollPaddingBottom: "pb-2",
            white: true,
        },
    },
    // "more" holds the weather words a rain message draws.
    loader: () => Promise.all([loadArea("chat"), loadArea("more"), loadArea("supply")]),
    component: function Screen() {
        const { channelId, messageId } = Route.useParams();
        return <ChannelScreen channelId={channelId} root={messageId} />;
    },
});

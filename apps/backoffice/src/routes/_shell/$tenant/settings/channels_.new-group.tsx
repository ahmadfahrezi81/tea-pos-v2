import { loadArea } from "@tea-pos/i18n";
import { NewGroupScreen } from "@tea-pos/chat/groups";
import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/_shell/$tenant/settings/channels_/new-group")({
    staticData: { shell: { titleKey: "chat.newGroup", parent: ".." } },
    loader: () => loadArea("chat"),
    component: NewGroupScreen,
});

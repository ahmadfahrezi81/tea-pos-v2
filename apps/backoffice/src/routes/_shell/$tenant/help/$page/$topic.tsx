import { loadArea } from "@tea-pos/i18n";
import { HelpTopicScreen } from "@tea-pos/shell/Help";
import { createFileRoute } from "@tanstack/react-router";

import { HELP } from "../../../../../help";

export const Route = createFileRoute("/_shell/$tenant/help/$page/$topic")({
    loader: ({ params }) => {
        const page = HELP.find((p) => p.id === params.page);
        return page ? loadArea(page.area) : undefined;
    },
    staticData: { shell: { titleKey: "help.title", parent: "../.." } },
    component: function Screen() {
        const { page, topic } = Route.useParams();
        return <HelpTopicScreen page={HELP.find((p) => p.id === page)} topic={topic} />;
    },
});

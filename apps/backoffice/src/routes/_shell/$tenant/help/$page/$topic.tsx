import { loadBackofficeHelp } from "@tea-pos/i18n/help";
import { HelpTopicScreen } from "@tea-pos/shell/Help";
import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/_shell/$tenant/help/$page/$topic")({
    loader: async ({ params }) =>
        (await loadBackofficeHelp())
            .find((g) => g.id === params.page)
            ?.topics.find((x) => x.id === params.topic),
    staticData: { shell: { titleKey: "help.title", parent: "../.." } },
    component: function Screen() {
        return <HelpTopicScreen topic={Route.useLoaderData()} />;
    },
});

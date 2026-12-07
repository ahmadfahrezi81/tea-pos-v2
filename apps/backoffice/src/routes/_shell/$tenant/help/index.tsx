import { loadBackofficeHelp } from "@tea-pos/i18n/help";
import { HelpCentre } from "@tea-pos/shell/Help";
import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/_shell/$tenant/help/")({
    loader: () => loadBackofficeHelp(),
    staticData: { shell: { titleKey: "help.title", parent: ".." } },
    component: function Screen() {
        return <HelpCentre groups={Route.useLoaderData()} />;
    },
});

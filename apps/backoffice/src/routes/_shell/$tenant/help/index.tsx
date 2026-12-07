import { HelpCentre } from "@tea-pos/shell/Help";
import { loadHelp } from "@tea-pos/shell/loadHelp";
import { createFileRoute } from "@tanstack/react-router";

import { HELP } from "../../../../help";

export const Route = createFileRoute("/_shell/$tenant/help/")({
    loader: () => loadHelp(HELP),
    staticData: { shell: { titleKey: "help.title", parent: ".." } },
    component: function Screen() {
        return <HelpCentre pages={HELP} />;
    },
});

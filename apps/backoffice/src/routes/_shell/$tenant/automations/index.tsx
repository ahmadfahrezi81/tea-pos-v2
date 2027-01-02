import { loadArea } from "@tea-pos/i18n";
import { createFileRoute } from "@tanstack/react-router";

import { AutomationList } from "../../../../automations/AutomationList";

export const Route = createFileRoute("/_shell/$tenant/automations/")({
    loader: () => loadArea("automations"),
    staticData: {
        shell: { titleKey: "nav.automations", parent: "lastRootTab", refreshable: true },
    },
    component: AutomationList,
});

import { loadArea } from "@tea-pos/i18n";
import { createFileRoute } from "@tanstack/react-router";

import { AutomationList } from "../../../../automations/AutomationList";

export const Route = createFileRoute("/_shell/$tenant/settings/automations")({
    loader: () => Promise.all([loadArea("pay"), loadArea("automations")]),
    staticData: { shell: { titleKey: "pay.automations", parent: "..", refreshable: true } },
    component: AutomationList,
});

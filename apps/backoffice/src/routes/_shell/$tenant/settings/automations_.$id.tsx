import { loadArea } from "@tea-pos/i18n";
import { createFileRoute } from "@tanstack/react-router";

import { isTrigger } from "../../../../automations/data";
import { ScheduleScreen } from "../../../../automations/ScheduleScreen";
import { TriggerScreen } from "../../../../automations/TriggerScreen";

export const Route = createFileRoute("/_shell/$tenant/settings/automations_/$id")({
    loader: () => Promise.all([loadArea("pay"), loadArea("automations")]),
    staticData: { shell: { titleKey: "pay.automations", parent: "..", refreshable: true } },
    component: function AutomationRoute() {
        const { id } = Route.useParams();
        return isTrigger(id) ? <TriggerScreen id={id} /> : <ScheduleScreen id={id} />;
    },
});

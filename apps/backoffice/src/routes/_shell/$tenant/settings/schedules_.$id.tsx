import { loadArea } from "@tea-pos/i18n";
import { createFileRoute } from "@tanstack/react-router";

import { ScheduleScreen } from "../../../../schedules/ScheduleScreen";

export const Route = createFileRoute("/_shell/$tenant/settings/schedules_/$id")({
    loader: () => Promise.all([loadArea("pay"), loadArea("schedules")]),
    staticData: { shell: { titleKey: "pay.schedules", parent: "..", refreshable: true } },
    component: function ScheduleRoute() {
        return <ScheduleScreen id={Route.useParams().id} />;
    },
});

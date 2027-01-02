import { loadArea } from "@tea-pos/i18n";
import { createFileRoute } from "@tanstack/react-router";

import { ScheduleList } from "../../../../schedules/ScheduleList";

export const Route = createFileRoute("/_shell/$tenant/settings/schedules")({
    loader: () => Promise.all([loadArea("pay"), loadArea("schedules")]),
    staticData: { shell: { titleKey: "pay.schedules", parent: "..", refreshable: true } },
    component: ScheduleList,
});

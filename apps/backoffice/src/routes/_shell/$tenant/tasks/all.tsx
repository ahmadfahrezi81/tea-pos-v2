import { loadArea } from "@tea-pos/i18n";
import { createFileRoute } from "@tanstack/react-router";

import { ManageTasks } from "../../../../tasks/Today";

export const Route = createFileRoute("/_shell/$tenant/tasks/all")({
    loader: () => loadArea("tasks"),
    staticData: { shell: { titleKey: "tasks.manage", parent: "..", refreshable: true } },
    component: ManageTasks,
});

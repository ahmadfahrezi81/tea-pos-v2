import { loadArea } from "@tea-pos/i18n";
import { createFileRoute } from "@tanstack/react-router";

import { TasksTab } from "../../../../tasks/Today";

export const Route = createFileRoute("/_shell/$tenant/tasks/")({
    loader: () => loadArea("tasks"),
    staticData: { shell: { titleKey: "nav.tasks", parent: "lastRootTab", refreshable: true } },
    component: TasksTab,
});

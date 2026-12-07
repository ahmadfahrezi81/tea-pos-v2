import { loadArea } from "@tea-pos/i18n";
import { createFileRoute } from "@tanstack/react-router";

import { TaskAdd } from "../../../../tasks/TaskForm";

export const Route = createFileRoute("/_shell/$tenant/tasks/add")({
    loader: () => loadArea("tasks"),
    staticData: { shell: { titleKey: "tasks.newTask", parent: ".." } },
    component: TaskAdd,
});

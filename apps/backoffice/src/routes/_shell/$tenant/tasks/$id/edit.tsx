import { loadArea } from "@tea-pos/i18n";
import { createFileRoute } from "@tanstack/react-router";

import { TaskEdit } from "../../../../../tasks/TaskForm";

export const Route = createFileRoute("/_shell/$tenant/tasks/$id/edit")({
    loader: () => loadArea("tasks"),
    staticData: { shell: { titleKey: "tasks.editTask", parent: "../.." } },
    component: function Screen() {
        return <TaskEdit id={Route.useParams().id} />;
    },
});

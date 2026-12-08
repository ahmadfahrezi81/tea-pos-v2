import { loadArea } from "@tea-pos/i18n";
import { createFileRoute } from "@tanstack/react-router";

import { EveryStoreRoutine } from "../../../../tasks/Today";

export const Route = createFileRoute("/_shell/$tenant/stores/routine")({
    loader: () => loadArea("tasks"),
    staticData: { shell: { titleKey: "tasks.everyRoutine", parent: ".." } },
    component: EveryStoreRoutine,
});
